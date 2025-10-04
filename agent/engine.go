// Package agent 实现了 AI Agent 的核心推理引擎
// 负责处理用户消息、工具调用、上下文管理和推理循环
package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"simple-coze-studio/llm"
	"simple-coze-studio/models"
	"simple-coze-studio/storage"
	"simple-coze-studio/tools"
	"strings"
)

// Engine 是 AI Agent 的核心推理引擎
// 实现了 Think-Act-Observe 循环，支持多轮推理和工具调用
type Engine struct {
	llmProvider llm.LLMProvider // LLM 提供商接口，支持多种模型
	toolBox     *tools.ToolBox  // 工具箱，包含所有可用工具
	storage     storage.Storage // 存储接口，用于访问历史消息
	maxRounds   int             // 最大推理轮次，防止无限循环
}

// NewEngine 创建一个新的 Agent 引擎实例
// 使用提供的 LLM 提供商、存储和默认工具箱
func NewEngine(provider llm.LLMProvider, storage storage.Storage) *Engine {
	toolBox := tools.NewToolBox() // 初始化工具箱，自动注册所有内置工具

	return &Engine{
		llmProvider: provider, // 设置 LLM 提供商
		toolBox:     toolBox,  // 设置工具箱
		storage:     storage,  // 设置存储接口
		maxRounds:   10,       // 设置最大推理轮次为10轮，平衡性能和功能
	}
}

// NewEngineWithOpenAI 使用 OpenAI 提供商创建引擎
// 这是一个便利函数，用于向后兼容
func NewEngineWithOpenAI(apiKey, baseURL string, storage storage.Storage) *Engine {
	provider := llm.NewOpenAIProvider(apiKey, baseURL) // 创建 OpenAI 提供商
	return NewEngine(provider, storage)                // 使用该提供商创建引擎
}

// NewEngineWithDoubao 使用豆包提供商创建引擎
// 这是一个便利函数，支持字节跳动的豆包模型
func NewEngineWithDoubao(apiKey, baseURL string, storage storage.Storage) *Engine {
	provider := llm.NewDoubaoProvider(apiKey, baseURL) // 创建豆包提供商
	return NewEngine(provider, storage)                // 使用该提供商创建引擎
}

// ProcessMessage 处理用户消息并生成 AI 响应
// 这是 Agent 引擎的核心方法，实现了完整的 Think-Act-Observe 推理循环
// 参数:
//   - ctx: 上下文，用于控制请求超时和取消
//   - session: 当前会话，包含配置和上下文信息
//   - userMsg: 用户发送的消息
//
// 返回: 生成的响应消息列表和可能的错误
func (e *Engine) ProcessMessage(ctx context.Context, session *models.Session, userMsg *models.Message) ([]*models.Message, error) {
	var responses []*models.Message // 存储所有生成的响应消息

	// 第一步：构建对话历史
	// 将用户消息和会话上下文组合成 LLM 可理解的格式
	messages := e.buildChatMessages(session, userMsg)

	// 第二步：开始推理循环 (Think-Act-Observe)
	// 这是 Agent 的核心工作模式，允许多轮推理和工具调用
	for round := 0; round < e.maxRounds; round++ {
		log.Printf("推理轮次 %d/%d", round+1, e.maxRounds)

		// Think 阶段：如果启用了思考模式，先生成思考过程
		// 这让用户可以看到 AI 的推理过程，增强透明度
		if session.AgentConfig.ThinkingEnabled && round == 0 {
			thinkingMsg, err := e.generateThinking(ctx, session, messages)
			if err != nil {
				log.Printf("生成思考过程失败: %v", err) // 思考失败不影响主流程
			} else {
				responses = append(responses, thinkingMsg) // 将思考过程加入响应
			}
		}

		// Act 阶段：调用 LLM 生成响应
		// 使用会话配置的参数调用 LLM，并提供可用工具列表
		resp, err := e.llmProvider.CreateChatCompletion(ctx, llm.ChatCompletionRequest{
			Model:       session.AgentConfig.Model,                                // 使用配置的模型
			Messages:    messages,                                                 // 对话历史
			Temperature: session.AgentConfig.Temperature,                          // 创造性参数
			MaxTokens:   session.AgentConfig.MaxTokens,                            // 最大输出长度
			Tools:       e.buildToolDefinitions(session.AgentConfig.EnabledTools), // 可用工具定义
		})

		if err != nil {
			return responses, fmt.Errorf("LLM 调用失败: %w", err)
		}

		choice := resp.Choices[0] // 获取 LLM 的第一个选择（通常只有一个）

		// Observe 阶段：检查 LLM 是否要调用工具
		if len(choice.Message.ToolCalls) > 0 {
			// LLM 决定调用工具，执行工具调用
			toolMessages, shouldContinue, err := e.handleToolCalls(ctx, session, choice.Message.ToolCalls)
			if err != nil {
				return responses, fmt.Errorf("工具调用失败: %w", err)
			}

			responses = append(responses, toolMessages...) // 将工具调用消息加入响应

			// 将工具调用和结果添加到对话历史，供下一轮推理使用
			content := ""
			if contentStr, ok := choice.Message.Content.(string); ok {
				content = contentStr
			}

			// 添加助手的工具调用消息到历史
			messages = append(messages, llm.Message{
				Role:      "assistant",
				Content:   content,
				ToolCalls: choice.Message.ToolCalls,
			})

			// 添加每个工具的执行结果到历史
			for _, toolMsg := range toolMessages {
				if toolMsg.ToolResult != nil {
					messages = append(messages, llm.Message{
						Role:       "tool",
						Content:    toolMsg.ToolResult.Result,
						ToolCallID: toolMsg.ToolResult.ToolCallID,
					})
				}
			}

			// 如果工具执行失败或不需要继续，结束循环
			if !shouldContinue {
				break
			}
		} else {
			// LLM 没有调用工具，直接生成最终响应
			content := ""
			if contentStr, ok := choice.Message.Content.(string); ok {
				content = contentStr
			}
			finalMsg := models.NewMessage(session.ID, models.MessageTypeAssistant, content)
			responses = append(responses, finalMsg)
			break // 结束推理循环x
		}
	}

	// 更新会话上下文
	e.updateSessionContext(session, userMsg, responses)

	return responses, nil
}

// generateThinking 生成思考过程
func (e *Engine) generateThinking(ctx context.Context, session *models.Session, messages []llm.Message) (*models.Message, error) {
	thinkingPrompt := "请先思考一下如何回答用户的问题。分析用户的需求，考虑需要使用哪些工具，以及如何组织回答。用中文回答，格式如下：\n\n思考过程：\n1. 用户需求分析：...\n2. 需要的工具：...\n3. 执行计划：..."

	thinkingMessages := append(messages, llm.Message{
		Role:    "system",
		Content: thinkingPrompt,
	})

	resp, err := e.llmProvider.CreateChatCompletion(ctx, llm.ChatCompletionRequest{
		Model:       session.AgentConfig.Model,
		Messages:    thinkingMessages,
		Temperature: 0.3, // 思考过程使用较低的温度
		MaxTokens:   500,
	})

	if err != nil {
		return nil, err
	}

	thinking := ""
	if contentStr, ok := resp.Choices[0].Message.Content.(string); ok {
		thinking = contentStr
	}
	return models.NewMessage(session.ID, models.MessageTypeThinking, thinking), nil
}

// handleToolCalls 处理工具调用
func (e *Engine) handleToolCalls(ctx context.Context, session *models.Session, toolCalls []llm.ToolCall) ([]*models.Message, bool, error) {
	var messages []*models.Message
	shouldContinue := false

	for _, toolCall := range toolCalls {
		// 创建工具调用消息
		toolCallMsg := models.NewToolCallMessage(session.ID, &models.ToolCall{
			ID:        toolCall.ID,
			Name:      toolCall.Function.Name,
			Arguments: make(map[string]interface{}),
		})

		// 解析参数
		if toolCall.Function.Arguments != "" {
			if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &toolCallMsg.ToolCall.Arguments); err != nil {
				log.Printf("解析工具参数失败: %v", err)
			}
		}

		messages = append(messages, toolCallMsg)

		// 执行工具
		result, err := e.toolBox.ExecuteTool(ctx, toolCall.Function.Name, toolCallMsg.ToolCall.Arguments)

		// 创建工具结果消息
		resultMsg := models.NewMessage(session.ID, models.MessageTypeTool, "")
		resultMsg.ToolCall = &models.ToolCall{
			ID:        toolCall.ID,
			Name:      toolCall.Function.Name,
			Arguments: toolCallMsg.ToolCall.Arguments,
		}
		resultMsg.ToolResult = &models.ToolResult{
			ToolCallID: toolCall.ID,
			Success:    err == nil,
		}

		if err != nil {
			resultMsg.ToolResult.Error = err.Error()
			resultMsg.ToolResult.Result = fmt.Sprintf("工具执行失败: %v", err)
		} else {
			resultMsg.ToolResult.Result = result
			shouldContinue = true // 工具执行成功，可能需要继续处理
		}

		messages = append(messages, resultMsg)
	}

	return messages, shouldContinue, nil
}

// buildChatMessages 构建对话消息
func (e *Engine) buildChatMessages(session *models.Session, newMsg *models.Message) []llm.Message {
	var messages []llm.Message

	// 添加系统提示
	systemPrompt := session.AgentConfig.SystemPrompt
	if session.Context.CurrentTopic != "" {
		systemPrompt += fmt.Sprintf("\n当前话题: %s", session.Context.CurrentTopic)
	}

	// 添加记忆信息到系统提示（长期记忆）
	if len(session.Context.Memory) > 0 {
		systemPrompt += "\n\n📝 相关记忆信息："
		// 只使用最近的几条记忆，避免token过多
		memoryCount := len(session.Context.Memory)
		startIdx := 0
		if memoryCount > 10 {
			startIdx = memoryCount - 10 // 只使用最近10条记忆
		}

		for i := startIdx; i < memoryCount; i++ {
			systemPrompt += fmt.Sprintf("\n- %s", session.Context.Memory[i])
		}
	}

	messages = append(messages, llm.Message{
		Role:    "system",
		Content: systemPrompt,
	})

	// 添加历史对话消息（短期记忆/上下文）
	// 从存储中获取最近几轮对话历史
	if e.storage != nil {
		// 获取最近6条消息（约3轮对话），避免token过多
		historyMessages, err := e.storage.GetMessages(session.ID, 6, 0)
		if err == nil {
			// 按时间顺序添加历史消息
			for _, msg := range historyMessages {
				// 跳过当前正在处理的消息
				if msg.ID == newMsg.ID {
					continue
				}

				var role string
				switch msg.Type {
				case models.MessageTypeUser:
					role = "user"
				case models.MessageTypeAssistant:
					role = "assistant"
				case models.MessageTypeSystem:
					role = "system"
				default:
					continue // 跳过工具消息等
				}

				messages = append(messages, llm.Message{
					Role:    role,
					Content: msg.Content,
				})
			}
		}
	}

	// 添加新的用户消息
	messages = append(messages, llm.Message{
		Role:    "user",
		Content: newMsg.Content,
	})

	return messages
}

// buildToolDefinitions 构建工具定义
func (e *Engine) buildToolDefinitions(enabledTools []string) []llm.Tool {
	var tools []llm.Tool

	for _, toolName := range enabledTools {
		if toolDef := e.toolBox.GetToolDefinition(toolName); toolDef != nil {
			tools = append(tools, llm.Tool{
				Type: "function",
				Function: llm.FunctionDef{
					Name:        toolDef.Name,
					Description: toolDef.Description,
					Parameters:  toolDef.Parameters,
				},
			})
		}
	}

	return tools
}

// updateSessionContext 更新会话上下文
func (e *Engine) updateSessionContext(session *models.Session, userMsg *models.Message, responses []*models.Message) {
	// 提取关键词作为当前话题
	if strings.Contains(userMsg.Content, "天气") {
		session.Context.CurrentTopic = "天气查询"
	} else if strings.Contains(userMsg.Content, "计算") {
		session.Context.CurrentTopic = "数学计算"
	} else if strings.Contains(userMsg.Content, "搜索") {
		session.Context.CurrentTopic = "信息搜索"
	}

	// 添加到长期记忆
	memory := fmt.Sprintf("用户问: %s", userMsg.Content)
	session.AddMemory(memory)

	// 如果有工具调用结果，也添加到记忆
	for _, resp := range responses {
		if resp.ToolResult != nil && resp.ToolResult.Success && resp.ToolCall != nil {
			memory := fmt.Sprintf("工具 %s 执行成功", resp.ToolCall.Name)
			session.AddMemory(memory)
		}
	}
}
