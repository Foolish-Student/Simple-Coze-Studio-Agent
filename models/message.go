// Package models 定义了应用程序中使用的数据模型
// 包括消息、会话、工具调用等核心数据结构
package models

import (
	"time"

	"github.com/google/uuid"
)

// MessageType 定义消息类型的枚举
// 用于区分不同类型的消息，便于前端渲染和后端处理
type MessageType string

const (
	MessageTypeUser      MessageType = "user"      // 用户发送的消息
	MessageTypeAssistant MessageType = "assistant" // AI 助手的响应消息
	MessageTypeSystem    MessageType = "system"    // 系统消息（如错误提示）
	MessageTypeTool      MessageType = "tool"      // 工具调用相关消息
	MessageTypeThinking  MessageType = "thinking"  // AI 的思考过程消息
)

// Message 表示对话中的一条消息
// 这是系统中最核心的数据结构之一，承载了所有对话信息
type Message struct {
	ID         string            `json:"id"`                    // 消息唯一标识符
	SessionID  string            `json:"session_id"`            // 所属会话的 ID
	Type       MessageType       `json:"type"`                  // 消息类型
	Content    string            `json:"content"`               // 消息文本内容
	ToolCall   *ToolCall         `json:"tool_call,omitempty"`   // 工具调用信息（如果是工具调用消息）
	ToolResult *ToolResult       `json:"tool_result,omitempty"` // 工具执行结果（如果是工具结果消息）
	Metadata   map[string]string `json:"metadata,omitempty"`    // 额外的元数据信息
	CreatedAt  time.Time         `json:"created_at"`            // 消息创建时间
}

// ToolCall 表示对工具的调用请求
// 包含工具名称、调用 ID 和传递给工具的参数
type ToolCall struct {
	ID        string                 `json:"id"`        // 工具调用的唯一标识符
	Name      string                 `json:"name"`      // 要调用的工具名称
	Arguments map[string]interface{} `json:"arguments"` // 传递给工具的参数（键值对形式）
}

// ToolResult 表示工具调用的执行结果
// 包含执行状态、结果数据和可能的错误信息
type ToolResult struct {
	ToolCallID string `json:"tool_call_id"`    // 对应的工具调用 ID
	Success    bool   `json:"success"`         // 执行是否成功
	Result     string `json:"result"`          // 工具执行的结果数据
	Error      string `json:"error,omitempty"` // 错误信息（如果执行失败）
}

// NewMessage 创建一个新的普通消息
// 自动生成 UUID 和时间戳，初始化元数据映射
func NewMessage(sessionID string, msgType MessageType, content string) *Message {
	return &Message{
		ID:        uuid.New().String(),     // 生成唯一的消息 ID
		SessionID: sessionID,               // 设置所属会话
		Type:      msgType,                 // 设置消息类型
		Content:   content,                 // 设置消息内容
		CreatedAt: time.Now(),              // 设置创建时间为当前时间
		Metadata:  make(map[string]string), // 初始化空的元数据映射
	}
}

// NewToolCallMessage 创建一个工具调用类型的消息
// 用于记录 AI 助手发起的工具调用
func NewToolCallMessage(sessionID string, toolCall *ToolCall) *Message {
	return &Message{
		ID:        uuid.New().String(),     // 生成唯一的消息 ID
		SessionID: sessionID,               // 设置所属会话
		Type:      MessageTypeTool,         // 设置为工具调用类型
		ToolCall:  toolCall,                // 设置工具调用信息
		CreatedAt: time.Now(),              // 设置创建时间为当前时间
		Metadata:  make(map[string]string), // 初始化空的元数据映射
	}
}
