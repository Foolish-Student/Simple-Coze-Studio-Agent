// Package models 定义会话相关的数据模型
// 会话是用户与 AI 助手交互的基本单位，包含配置、上下文和状态信息
package models

import (
	"time"

	"github.com/google/uuid"
)

// SessionStatus 定义会话状态的枚举
// 用于跟踪会话的生命周期状态
type SessionStatus string

const (
	SessionStatusActive   SessionStatus = "active"   // 会话活跃状态，正在进行对话
	SessionStatusInactive SessionStatus = "inactive" // 会话非活跃状态，暂时停止
	SessionStatusEnded    SessionStatus = "ended"    // 会话已结束，不再接受新消息
)

// Session 表示一个完整的对话会话
// 包含会话配置、上下文信息和元数据
type Session struct {
	ID          string        `json:"id"`                // 会话唯一标识符
	Title       string        `json:"title"`             // 会话标题（用户可见）
	Status      SessionStatus `json:"status"`            // 会话当前状态
	UserID      string        `json:"user_id,omitempty"` // 所属用户 ID（可选）
	AgentConfig *AgentConfig  `json:"agent_config"`      // Agent 配置信息
	Context     *Context      `json:"context"`           // 会话上下文信息
	CreatedAt   time.Time     `json:"created_at"`        // 会话创建时间
	UpdatedAt   time.Time     `json:"updated_at"`        // 会话最后更新时间
}

// AgentConfig 定义 AI Agent 的配置参数
// 控制 Agent 的行为、能力和响应特征
type AgentConfig struct {
	Name            string   `json:"name"`             // Agent 名称
	Description     string   `json:"description"`      // Agent 描述
	SystemPrompt    string   `json:"system_prompt"`    // 系统提示词，定义 Agent 的角色和行为
	Model           string   `json:"model"`            // 使用的 LLM 模型名称
	Temperature     float32  `json:"temperature"`      // 生成温度，控制回答的创造性（0-1）
	MaxTokens       int      `json:"max_tokens"`       // 单次回复的最大 token 数
	EnabledTools    []string `json:"enabled_tools"`    // 启用的工具列表
	MaxToolCalls    int      `json:"max_tool_calls"`   // 单轮对话最大工具调用次数
	ThinkingEnabled bool     `json:"thinking_enabled"` // 是否启用思考过程显示
}

// Context 表示会话的上下文信息
// 用于维护对话状态、记忆和用户信息
type Context struct {
	Variables    map[string]interface{} `json:"variables"`     // 上下文变量，存储临时状态
	Memory       []string               `json:"memory"`        // 长期记忆，存储重要的历史信息
	CurrentTopic string                 `json:"current_topic"` // 当前对话话题
	UserInfo     map[string]string      `json:"user_info"`     // 用户相关信息
}

// NewSession 创建一个新的会话实例
// 使用默认配置初始化 Agent 和上下文
func NewSession(title, model string) *Session {
	return &Session{
		ID:     uuid.New().String(), // 生成唯一的会话 ID
		Title:  title,               // 设置会话标题
		Status: SessionStatusActive, // 初始状态为活跃
		AgentConfig: &AgentConfig{
			Name:            "智能助手",                                              // 默认 Agent 名称
			Description:     "一个能够使用多种工具的智能助手",                                   // Agent 描述
			SystemPrompt:    "你是一个有用的AI助手，能够使用各种工具来帮助用户解决问题。",                    // 默认系统提示
			Model:           model,                                               // 使用传入的模型名称
			Temperature:     0.7,                                                 // 平衡创造性和准确性
			MaxTokens:       2000,                                                // 限制回复长度
			EnabledTools:    []string{"weather", "calculator", "search", "file"}, // 启用所有内置工具
			MaxToolCalls:    5,                                                   // 限制工具调用次数防止无限循环
			ThinkingEnabled: true,                                                // 默认启用思考过程
		},
		Context: &Context{
			Variables: make(map[string]interface{}), // 初始化空的变量映射
			Memory:    make([]string, 0),            // 初始化空的记忆切片
			UserInfo:  make(map[string]string),      // 初始化空的用户信息映射
		},
		CreatedAt: time.Now(), // 设置创建时间
		UpdatedAt: time.Now(), // 设置更新时间
	}
}

// UpdateContext 更新会话的上下文变量
// 用于在对话过程中存储和更新状态信息
func (s *Session) UpdateContext(key string, value interface{}) {
	s.Context.Variables[key] = value // 更新指定的上下文变量
	s.UpdatedAt = time.Now()         // 更新会话的最后修改时间
}

// AddMemory 向会话添加长期记忆
// 自动管理记忆数量，保持系统性能
func (s *Session) AddMemory(memory string) {
	s.Context.Memory = append(s.Context.Memory, memory) // 添加新记忆到列表末尾

	// 限制记忆数量，避免内存无限增长
	// 只保留最近的50条记忆，删除较老的记忆
	if len(s.Context.Memory) > 50 {
		s.Context.Memory = s.Context.Memory[len(s.Context.Memory)-50:]
	}

	s.UpdatedAt = time.Now() // 更新会话的最后修改时间
}
