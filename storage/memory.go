package storage

import (
	"fmt"
	"simple-coze-studio/models"
	"sort"
	"sync"
)

// MemoryStorage 内存存储实现
type MemoryStorage struct {
	sessions map[string]*models.Session
	messages map[string]*models.Message
	mu       sync.RWMutex
}

// NewMemoryStorage 创建内存存储
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		sessions: make(map[string]*models.Session),
		messages: make(map[string]*models.Message),
	}
}

// SaveSession 保存会话
func (m *MemoryStorage) SaveSession(session *models.Session) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 深拷贝会话对象以避免并发修改
	sessionCopy := *session
	if session.AgentConfig != nil {
		configCopy := *session.AgentConfig
		sessionCopy.AgentConfig = &configCopy
	}
	if session.Context != nil {
		contextCopy := *session.Context
		// 深拷贝 map
		contextCopy.Variables = make(map[string]interface{})
		for k, v := range session.Context.Variables {
			contextCopy.Variables[k] = v
		}
		contextCopy.UserInfo = make(map[string]string)
		for k, v := range session.Context.UserInfo {
			contextCopy.UserInfo[k] = v
		}
		// 深拷贝 slice
		contextCopy.Memory = make([]string, len(session.Context.Memory))
		copy(contextCopy.Memory, session.Context.Memory)
		sessionCopy.Context = &contextCopy
	}

	m.sessions[session.ID] = &sessionCopy
	return nil
}

// GetSession 获取会话
func (m *MemoryStorage) GetSession(sessionID string) (*models.Session, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	session, exists := m.sessions[sessionID]
	if !exists {
		return nil, fmt.Errorf("会话不存在: %s", sessionID)
	}

	// 返回深拷贝以避免并发修改
	sessionCopy := *session
	if session.AgentConfig != nil {
		configCopy := *session.AgentConfig
		sessionCopy.AgentConfig = &configCopy
	}
	if session.Context != nil {
		contextCopy := *session.Context
		// 深拷贝 map
		contextCopy.Variables = make(map[string]interface{})
		for k, v := range session.Context.Variables {
			contextCopy.Variables[k] = v
		}
		contextCopy.UserInfo = make(map[string]string)
		for k, v := range session.Context.UserInfo {
			contextCopy.UserInfo[k] = v
		}
		// 深拷贝 slice
		contextCopy.Memory = make([]string, len(session.Context.Memory))
		copy(contextCopy.Memory, session.Context.Memory)
		sessionCopy.Context = &contextCopy
	}

	return &sessionCopy, nil
}

// ListSessions 列出所有会话
func (m *MemoryStorage) ListSessions() ([]*models.Session, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var sessions []*models.Session
	for _, session := range m.sessions {
		// 返回深拷贝
		sessionCopy := *session
		sessions = append(sessions, &sessionCopy)
	}

	// 按创建时间倒序排列
	sort.Slice(sessions, func(i, j int) bool {
		return sessions[i].CreatedAt.After(sessions[j].CreatedAt)
	})

	return sessions, nil
}

// DeleteSession 删除会话
func (m *MemoryStorage) DeleteSession(sessionID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.sessions[sessionID]; !exists {
		return fmt.Errorf("会话不存在: %s", sessionID)
	}

	delete(m.sessions, sessionID)
	return nil
}

// SaveMessage 保存消息
func (m *MemoryStorage) SaveMessage(message *models.Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 深拷贝消息对象
	messageCopy := *message
	if message.ToolCall != nil {
		toolCallCopy := *message.ToolCall
		// 深拷贝 Arguments map
		toolCallCopy.Arguments = make(map[string]interface{})
		for k, v := range message.ToolCall.Arguments {
			toolCallCopy.Arguments[k] = v
		}
		messageCopy.ToolCall = &toolCallCopy
	}
	if message.ToolResult != nil {
		toolResultCopy := *message.ToolResult
		messageCopy.ToolResult = &toolResultCopy
	}
	if message.Metadata != nil {
		metadataCopy := make(map[string]string)
		for k, v := range message.Metadata {
			metadataCopy[k] = v
		}
		messageCopy.Metadata = metadataCopy
	}

	m.messages[message.ID] = &messageCopy
	return nil
}

// GetMessage 获取消息
func (m *MemoryStorage) GetMessage(messageID string) (*models.Message, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	message, exists := m.messages[messageID]
	if !exists {
		return nil, fmt.Errorf("消息不存在: %s", messageID)
	}

	// 返回深拷贝
	messageCopy := *message
	if message.ToolCall != nil {
		toolCallCopy := *message.ToolCall
		// 深拷贝 Arguments map
		toolCallCopy.Arguments = make(map[string]interface{})
		for k, v := range message.ToolCall.Arguments {
			toolCallCopy.Arguments[k] = v
		}
		messageCopy.ToolCall = &toolCallCopy
	}
	if message.ToolResult != nil {
		toolResultCopy := *message.ToolResult
		messageCopy.ToolResult = &toolResultCopy
	}
	if message.Metadata != nil {
		metadataCopy := make(map[string]string)
		for k, v := range message.Metadata {
			metadataCopy[k] = v
		}
		messageCopy.Metadata = metadataCopy
	}

	return &messageCopy, nil
}

// GetMessages 获取会话消息
func (m *MemoryStorage) GetMessages(sessionID string, limit, offset int) ([]*models.Message, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var sessionMessages []*models.Message
	for _, message := range m.messages {
		if message.SessionID == sessionID {
			sessionMessages = append(sessionMessages, message)
		}
	}

	// 按创建时间排序
	sort.Slice(sessionMessages, func(i, j int) bool {
		return sessionMessages[i].CreatedAt.Before(sessionMessages[j].CreatedAt)
	})

	// 应用分页
	if limit > 0 {
		start := offset
		if start > len(sessionMessages) {
			start = len(sessionMessages)
		}

		end := start + limit
		if end > len(sessionMessages) {
			end = len(sessionMessages)
		}

		sessionMessages = sessionMessages[start:end]
	} else if offset > 0 {
		if offset < len(sessionMessages) {
			sessionMessages = sessionMessages[offset:]
		} else {
			sessionMessages = []*models.Message{}
		}
	}

	// 返回深拷贝
	var result []*models.Message
	for _, message := range sessionMessages {
		messageCopy := *message
		if message.ToolCall != nil {
			toolCallCopy := *message.ToolCall
			// 深拷贝 Arguments map
			toolCallCopy.Arguments = make(map[string]interface{})
			for k, v := range message.ToolCall.Arguments {
				toolCallCopy.Arguments[k] = v
			}
			messageCopy.ToolCall = &toolCallCopy
		}
		if message.ToolResult != nil {
			toolResultCopy := *message.ToolResult
			messageCopy.ToolResult = &toolResultCopy
		}
		if message.Metadata != nil {
			metadataCopy := make(map[string]string)
			for k, v := range message.Metadata {
				metadataCopy[k] = v
			}
			messageCopy.Metadata = metadataCopy
		}
		result = append(result, &messageCopy)
	}

	return result, nil
}

// DeleteMessage 删除消息
func (m *MemoryStorage) DeleteMessage(messageID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.messages[messageID]; !exists {
		return fmt.Errorf("消息不存在: %s", messageID)
	}

	delete(m.messages, messageID)
	return nil
}

// DeleteMessages 删除会话的所有消息
func (m *MemoryStorage) DeleteMessages(sessionID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	var toDelete []string
	for messageID, message := range m.messages {
		if message.SessionID == sessionID {
			toDelete = append(toDelete, messageID)
		}
	}

	for _, messageID := range toDelete {
		delete(m.messages, messageID)
	}

	return nil
}
