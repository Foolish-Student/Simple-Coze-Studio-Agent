package llm

import (
	"context"
	"fmt"

	"github.com/sashabaranov/go-openai"
)

// OpenAIProvider OpenAI 提供商
type OpenAIProvider struct {
	client *openai.Client
}

// NewOpenAIProvider 创建 OpenAI 提供商
func NewOpenAIProvider(apiKey, baseURL string) *OpenAIProvider {
	config := openai.DefaultConfig(apiKey)
	if baseURL != "" {
		config.BaseURL = baseURL
	}

	client := openai.NewClientWithConfig(config)

	return &OpenAIProvider{
		client: client,
	}
}

// GetProviderName 获取提供商名称
func (o *OpenAIProvider) GetProviderName() string {
	return "openai"
}

// CreateChatCompletion 创建聊天完成
func (o *OpenAIProvider) CreateChatCompletion(ctx context.Context, req ChatCompletionRequest) (*ChatCompletionResponse, error) {
	// 转换请求格式
	openaiReq := openai.ChatCompletionRequest{
		Model:       req.Model,
		Messages:    make([]openai.ChatCompletionMessage, len(req.Messages)),
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
		Tools:       make([]openai.Tool, len(req.Tools)),
	}

	// 转换消息
	for i, msg := range req.Messages {
		openaiMsg := openai.ChatCompletionMessage{
			Role:       msg.Role,
			ToolCallID: msg.ToolCallID,
		}

		// 处理内容
		if content, ok := msg.Content.(string); ok {
			openaiMsg.Content = content
		} else {
			// 如果是复杂内容，转换为 JSON 字符串
			openaiMsg.Content = fmt.Sprintf("%v", msg.Content)
		}

		// 转换工具调用
		if len(msg.ToolCalls) > 0 {
			openaiMsg.ToolCalls = make([]openai.ToolCall, len(msg.ToolCalls))
			for j, toolCall := range msg.ToolCalls {
				openaiMsg.ToolCalls[j] = openai.ToolCall{
					ID:   toolCall.ID,
					Type: openai.ToolType(toolCall.Type),
					Function: openai.FunctionCall{
						Name:      toolCall.Function.Name,
						Arguments: toolCall.Function.Arguments,
					},
				}
			}
		}

		openaiReq.Messages[i] = openaiMsg
	}

	// 转换工具定义
	for i, tool := range req.Tools {
		openaiReq.Tools[i] = openai.Tool{
			Type: openai.ToolType(tool.Type),
			Function: openai.FunctionDefinition{
				Name:        tool.Function.Name,
				Description: tool.Function.Description,
				Parameters:  tool.Function.Parameters,
			},
		}
	}

	// 调用 OpenAI API
	resp, err := o.client.CreateChatCompletion(ctx, openaiReq)
	if err != nil {
		return nil, fmt.Errorf("OpenAI API 调用失败: %w", err)
	}

	// 转换响应格式
	result := &ChatCompletionResponse{
		ID:      resp.ID,
		Object:  resp.Object,
		Created: resp.Created,
		Model:   resp.Model,
		Choices: make([]Choice, len(resp.Choices)),
		Usage: Usage{
			PromptTokens:     resp.Usage.PromptTokens,
			CompletionTokens: resp.Usage.CompletionTokens,
			TotalTokens:      resp.Usage.TotalTokens,
		},
	}

	// 转换选择
	for i, choice := range resp.Choices {
		resultChoice := Choice{
			Index:        choice.Index,
			FinishReason: string(choice.FinishReason),
			Message: Message{
				Role:    choice.Message.Role,
				Content: choice.Message.Content,
			},
		}

		// 转换工具调用
		if len(choice.Message.ToolCalls) > 0 {
			resultChoice.Message.ToolCalls = make([]ToolCall, len(choice.Message.ToolCalls))
			for j, toolCall := range choice.Message.ToolCalls {
				resultChoice.Message.ToolCalls[j] = ToolCall{
					ID:   toolCall.ID,
					Type: string(toolCall.Type),
					Function: Function{
						Name:      toolCall.Function.Name,
						Arguments: toolCall.Function.Arguments,
					},
				}
			}
		}

		result.Choices[i] = resultChoice
	}

	return result, nil
}
