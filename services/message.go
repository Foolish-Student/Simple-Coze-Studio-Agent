package services

import (
	"context"
	"fmt"
	"simple-coze-studio/agent"
	"simple-coze-studio/models"
	"simple-coze-studio/storage"
	"sync"
	"time"
)

// MessageService 消息服务
type MessageService struct {
	storage        storage.Storage
	sessionService *SessionService
	agentEngine    *agent.Engine
	mu             sync.RWMutex
}

// NewMessageService 创建消息服务
func NewMessageService(storage storage.Storage, sessionService *SessionService, agentEngine *agent.Engine) *MessageService {
	return &MessageService{
		storage:        storage,
		sessionService: sessionService,
		agentEngine:    agentEngine,
	}
}

// SendMessage 发送消息并获取 Agent 响应
func (m *MessageService) SendMessage(ctx context.Context, sessionID, content string) ([]*models.Message, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 获取会话
	session, err := m.sessionService.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("获取会话失败: %w", err)
	}

	// 创建用户消息
	userMsg := models.NewMessage(sessionID, models.MessageTypeUser, content)

	// 保存用户消息
	if err := m.storage.SaveMessage(userMsg); err != nil {
		return nil, fmt.Errorf("保存用户消息失败: %w", err)
	}

	// 使用 Agent 引擎处理消息
	responses, err := m.agentEngine.ProcessMessage(ctx, session, userMsg)
	if err != nil {
		// 即使处理失败，也创建一个错误响应
		errorMsg := models.NewMessage(sessionID, models.MessageTypeAssistant,
			fmt.Sprintf("抱歉，处理您的消息时出现错误: %v", err))
		responses = []*models.Message{errorMsg}
	}

	// 保存所有响应消息
	var savedResponses []*models.Message
	for _, response := range responses {
		if err := m.storage.SaveMessage(response); err != nil {
			return nil, fmt.Errorf("保存响应消息失败: %w", err)
		}
		savedResponses = append(savedResponses, response)
	}

	// 更新会话
	session.UpdatedAt = time.Now()
	if err := m.sessionService.UpdateSession(session); err != nil {
		return nil, fmt.Errorf("更新会话失败: %w", err)
	}

	// 返回用户消息和所有响应
	allMessages := []*models.Message{userMsg}
	allMessages = append(allMessages, savedResponses...)

	return allMessages, nil
}

// GetMessages 获取会话消息历史
func (m *MessageService) GetMessages(sessionID string, limit, offset int) ([]*models.Message, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	messages, err := m.storage.GetMessages(sessionID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("获取消息失败: %w", err)
	}

	return messages, nil
}

// GetMessage 获取单条消息
func (m *MessageService) GetMessage(messageID string) (*models.Message, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	message, err := m.storage.GetMessage(messageID)
	if err != nil {
		return nil, fmt.Errorf("获取消息失败: %w", err)
	}

	return message, nil
}

// DeleteMessage 删除消息
func (m *MessageService) DeleteMessage(messageID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if err := m.storage.DeleteMessage(messageID); err != nil {
		return fmt.Errorf("删除消息失败: %w", err)
	}

	return nil
}

// GetMessageStats 获取消息统计
func (m *MessageService) GetMessageStats(sessionID string) (*MessageStats, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	messages, err := m.storage.GetMessages(sessionID, -1, 0) // 获取所有消息
	if err != nil {
		return nil, fmt.Errorf("获取消息失败: %w", err)
	}

	stats := &MessageStats{
		TotalMessages: len(messages),
	}

	for _, msg := range messages {
		switch msg.Type {
		case models.MessageTypeUser:
			stats.UserMessages++
		case models.MessageTypeAssistant:
			stats.AssistantMessages++
		case models.MessageTypeTool:
			stats.ToolMessages++
		case models.MessageTypeThinking:
			stats.ThinkingMessages++
		}

		if msg.ToolCall != nil {
			stats.ToolCalls++
		}
	}

	return stats, nil
}

// MessageStats 消息统计
type MessageStats struct {
	TotalMessages     int `json:"total_messages"`
	UserMessages      int `json:"user_messages"`
	AssistantMessages int `json:"assistant_messages"`
	ToolMessages      int `json:"tool_messages"`
	ThinkingMessages  int `json:"thinking_messages"`
	ToolCalls         int `json:"tool_calls"`
}

// SearchMessages 搜索消息
func (m *MessageService) SearchMessages(sessionID, keyword string) ([]*models.Message, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	allMessages, err := m.storage.GetMessages(sessionID, -1, 0)
	if err != nil {
		return nil, fmt.Errorf("获取消息失败: %w", err)
	}

	var results []*models.Message
	for _, msg := range allMessages {
		if m.containsKeyword(msg, keyword) {
			results = append(results, msg)
		}
	}

	return results, nil
}

// containsKeyword 检查消息是否包含关键词
func (m *MessageService) containsKeyword(msg *models.Message, keyword string) bool {
	// 在消息内容中搜索
	if msg.Content != "" && m.contains(msg.Content, keyword) {
		return true
	}

	// 在工具调用中搜索
	if msg.ToolCall != nil && m.contains(msg.ToolCall.Name, keyword) {
		return true
	}

	// 在工具结果中搜索
	if msg.ToolResult != nil && m.contains(msg.ToolResult.Result, keyword) {
		return true
	}

	return false
}

// contains 不区分大小写的字符串包含检查
func (m *MessageService) contains(text, keyword string) bool {
	return len(text) >= len(keyword) &&
		len(keyword) > 0 &&
		m.toLower(text) != m.toLower(text[:len(text)-len(keyword)]) &&
		m.toLower(text[len(text)-len(keyword):]) == m.toLower(keyword) ||
		m.indexOfIgnoreCase(text, keyword) >= 0
}

// toLower 转换为小写
func (m *MessageService) toLower(s string) string {
	result := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] >= 'A' && s[i] <= 'Z' {
			result[i] = s[i] + 32
		} else {
			result[i] = s[i]
		}
	}
	return string(result)
}

// indexOfIgnoreCase 不区分大小写的字符串查找
func (m *MessageService) indexOfIgnoreCase(text, keyword string) int {
	textLower := m.toLower(text)
	keywordLower := m.toLower(keyword)

	for i := 0; i <= len(textLower)-len(keywordLower); i++ {
		if textLower[i:i+len(keywordLower)] == keywordLower {
			return i
		}
	}
	return -1
}
