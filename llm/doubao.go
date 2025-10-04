package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// DoubaoProvider 字节跳动豆包模型提供商
type DoubaoProvider struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

// NewDoubaoProvider 创建豆包提供商
func NewDoubaoProvider(apiKey, baseURL string) *DoubaoProvider {
	if baseURL == "" {
		baseURL = "https://ark.cn-beijing.volces.com/api/v3"
	}

	return &DoubaoProvider{
		apiKey:  apiKey,
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// GetProviderName 获取提供商名称
func (d *DoubaoProvider) GetProviderName() string {
	return "doubao"
}

// DoubaoRequest 豆包请求结构
type DoubaoRequest struct {
	Model       string          `json:"model"`
	Messages    []DoubaoMessage `json:"messages"`
	Temperature *float32        `json:"temperature,omitempty"`
	MaxTokens   *int            `json:"max_tokens,omitempty"`
	Tools       []Tool          `json:"tools,omitempty"`
	Thinking    *DoubaoThinking `json:"thinking,omitempty"`
}

// DoubaoMessage 豆包消息结构
type DoubaoMessage struct {
	Role       string      `json:"role"`
	Content    interface{} `json:"content"`
	ToolCalls  []ToolCall  `json:"tool_calls,omitempty"`
	ToolCallID string      `json:"tool_call_id,omitempty"`
}

// DoubaoThinking 豆包思考配置
type DoubaoThinking struct {
	Type string `json:"type"` // "disabled", "enabled", "auto"
}

// DoubaoResponse 豆包响应结构
type DoubaoResponse struct {
	ID      string         `json:"id"`
	Object  string         `json:"object"`
	Created int64          `json:"created"`
	Model   string         `json:"model"`
	Choices []DoubaoChoice `json:"choices"`
	Usage   Usage          `json:"usage"`
}

// DoubaoChoice 豆包选择
type DoubaoChoice struct {
	Index        int           `json:"index"`
	Message      DoubaoMessage `json:"message"`
	FinishReason string        `json:"finish_reason"`
}

// CreateChatCompletion 创建聊天完成
func (d *DoubaoProvider) CreateChatCompletion(ctx context.Context, req ChatCompletionRequest) (*ChatCompletionResponse, error) {
	// 转换请求格式
	doubaoReq := DoubaoRequest{
		Model:    req.Model,
		Messages: make([]DoubaoMessage, len(req.Messages)),
		Tools:    req.Tools,
		Thinking: &DoubaoThinking{
			Type: "disabled", // 默认不开启深度思考
		},
	}

	// 设置可选参数
	if req.Temperature > 0 {
		doubaoReq.Temperature = &req.Temperature
	}
	if req.MaxTokens > 0 {
		doubaoReq.MaxTokens = &req.MaxTokens
	}

	// 转换消息格式
	for i, msg := range req.Messages {
		doubaoReq.Messages[i] = DoubaoMessage{
			Role:       msg.Role,
			Content:    msg.Content,
			ToolCalls:  msg.ToolCalls,
			ToolCallID: msg.ToolCallID,
		}
	}

	// 序列化请求
	reqBody, err := json.Marshal(doubaoReq)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %w", err)
	}

	// 创建 HTTP 请求
	httpReq, err := http.NewRequestWithContext(ctx, "POST", d.baseURL+"/chat/completions", bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	// 设置请求头
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+d.apiKey)

	// 发送请求
	resp, err := d.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	// 检查 HTTP 状态码
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API 请求失败 (状态码: %d): %s", resp.StatusCode, string(respBody))
	}

	// 解析响应
	var doubaoResp DoubaoResponse
	if err := json.Unmarshal(respBody, &doubaoResp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	// 转换响应格式
	result := &ChatCompletionResponse{
		ID:      doubaoResp.ID,
		Object:  doubaoResp.Object,
		Created: doubaoResp.Created,
		Model:   doubaoResp.Model,
		Choices: make([]Choice, len(doubaoResp.Choices)),
		Usage:   doubaoResp.Usage,
	}

	// 转换选择
	for i, choice := range doubaoResp.Choices {
		result.Choices[i] = Choice{
			Index: choice.Index,
			Message: Message{
				Role:       choice.Message.Role,
				Content:    choice.Message.Content,
				ToolCalls:  choice.Message.ToolCalls,
				ToolCallID: choice.Message.ToolCallID,
			},
			FinishReason: choice.FinishReason,
		}
	}

	return result, nil
}
