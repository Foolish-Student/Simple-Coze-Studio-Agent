# 学习教程：理解 AI Agent 工作原理

本教程将带你深入理解 AI Agent 的工作原理，通过 Simple Coze Studio 的代码来学习核心概念。

## 目录

1. [什么是 AI Agent](#什么是-ai-agent)
2. [Agent 的核心组件](#agent-的核心组件)
3. [工具调用机制](#工具调用机制)
4. [上下文管理](#上下文管理)
5. [推理循环](#推理循环)
6. [实战演练](#实战演练)

## 什么是 AI Agent

AI Agent 是一个能够感知环境、做出决策并执行行动的智能系统。与简单的聊天机器人不同，Agent 具有：

- **自主性**: 能够独立做决策
- **工具使用能力**: 可以调用外部工具和 API
- **推理能力**: 能够进行多步骤的复杂推理
- **记忆能力**: 维护对话历史和上下文

### Agent vs 传统聊天机器人

| 特性 | 传统聊天机器人 | AI Agent |
|------|----------------|----------|
| 交互方式 | 问答对话 | 主动推理和行动 |
| 能力范围 | 文本生成 | 工具调用、任务执行 |
| 推理能力 | 单轮推理 | 多轮复杂推理 |
| 记忆管理 | 简单历史 | 结构化上下文 |

## Agent 的核心组件

### 1. 感知层 (Perception)

负责接收和理解用户输入。

```go
// 消息接收和解析
func (m *MessageService) SendMessage(ctx context.Context, sessionID, content string) ([]*models.Message, error) {
    // 创建用户消息
    userMsg := models.NewMessage(sessionID, models.MessageTypeUser, content)
    
    // 获取会话上下文
    session, err := m.sessionService.GetSession(sessionID)
    if err != nil {
        return nil, fmt.Errorf("获取会话失败: %w", err)
    }
    
    // 交给 Agent 引擎处理
    responses, err := m.agentEngine.ProcessMessage(ctx, session, userMsg)
    return responses, err
}
```

**学习要点：**
- 用户输入的结构化处理
- 会话上下文的获取
- 消息类型的定义和使用

### 2. 决策层 (Decision Making)

Agent 的"大脑"，负责分析、推理和决策。

```go
func (e *Engine) ProcessMessage(ctx context.Context, session *models.Session, userMsg *models.Message) ([]*models.Message, error) {
    // 构建对话历史
    messages := e.buildChatMessages(session, userMsg)
    
    // 开始推理循环
    for round := 0; round < e.maxRounds; round++ {
        // 思考阶段
        if session.AgentConfig.ThinkingEnabled && round == 0 {
            thinkingMsg, _ := e.generateThinking(ctx, session, messages)
            responses = append(responses, thinkingMsg)
        }
        
        // 调用 LLM 进行推理
        resp, err := e.client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
            Model:    session.AgentConfig.Model,
            Messages: messages,
            Tools:    e.buildToolDefinitions(session.AgentConfig.EnabledTools),
        })
        
        // 处理工具调用
        if len(resp.Choices[0].Message.ToolCalls) > 0 {
            toolMessages, shouldContinue, err := e.handleToolCalls(ctx, session, resp.Choices[0].Message.ToolCalls)
            // ... 处理工具调用结果
        }
    }
}
```

**学习要点：**
- 推理循环的实现
- LLM 调用的参数配置
- 工具调用的触发条件

### 3. 执行层 (Action)

负责执行具体的工具调用和任务。

```go
func (e *Engine) handleToolCalls(ctx context.Context, session *models.Session, toolCalls []openai.ToolCall) ([]*models.Message, bool, error) {
    for _, toolCall := range toolCalls {
        // 解析工具参数
        var args map[string]interface{}
        json.Unmarshal([]byte(toolCall.Function.Arguments), &args)
        
        // 执行工具
        result, err := e.toolBox.ExecuteTool(ctx, toolCall.Function.Name, args)
        
        // 创建结果消息
        resultMsg := models.NewMessage(session.ID, models.MessageTypeTool, "")
        resultMsg.ToolResult = &models.ToolResult{
            ToolCallID: toolCall.ID,
            Success:    err == nil,
            Result:     result,
        }
    }
}
```

**学习要点：**
- 工具调用的参数解析
- 异步执行和错误处理
- 结果的结构化返回

## 工具调用机制

工具调用是 Agent 能力的核心扩展机制。

### 工具定义

每个工具都需要实现统一的接口：

```go
type Tool interface {
    Name() string                    // 工具名称
    Description() string             // 工具描述  
    Parameters() interface{}         // 参数定义 (JSON Schema)
    Execute(ctx context.Context, args map[string]interface{}) (string, error) // 执行逻辑
}
```

### 示例：天气查询工具

```go
type WeatherTool struct{}

func (w *WeatherTool) Name() string {
    return "weather"
}

func (w *WeatherTool) Description() string {
    return "查询指定城市的天气信息，包括温度、湿度、风速等"
}

func (w *WeatherTool) Parameters() interface{} {
    return map[string]interface{}{
        "type": "object",
        "properties": map[string]interface{}{
            "city": map[string]interface{}{
                "type":        "string",
                "description": "要查询天气的城市名称，如：北京、上海、广州",
            },
        },
        "required": []string{"city"},
    }
}

func (w *WeatherTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
    city, ok := args["city"].(string)
    if !ok || city == "" {
        return "", fmt.Errorf("缺少必需参数: city")
    }
    
    // 模拟天气查询
    weather := generateMockWeather(city)
    return formatWeatherResult(weather), nil
}
```

**学习要点：**
- JSON Schema 参数定义
- 参数验证和类型转换
- 错误处理和返回格式

### 工具注册和调用

```go
// 工具箱管理
type ToolBox struct {
    tools map[string]Tool
}

func (tb *ToolBox) RegisterTool(tool Tool) {
    tb.tools[tool.Name()] = tool
}

func (tb *ToolBox) ExecuteTool(ctx context.Context, name string, args map[string]interface{}) (string, error) {
    tool := tb.GetTool(name)
    if tool == nil {
        return "", fmt.Errorf("工具 '%s' 不存在", name)
    }
    return tool.Execute(ctx, args)
}
```

**学习要点：**
- 插件化架构设计
- 动态工具发现
- 统一的调用接口

## 上下文管理

上下文管理是 Agent 记忆能力的核心。

### 上下文结构

```go
type Context struct {
    Variables    map[string]interface{} // 上下文变量
    Memory       []string               // 长期记忆
    CurrentTopic string                 // 当前话题
    UserInfo     map[string]string      // 用户信息
}
```

### 记忆管理策略

```go
func (s *Session) AddMemory(memory string) {
    s.Context.Memory = append(s.Context.Memory, memory)
    // 限制记忆数量，保留最近的50条
    if len(s.Context.Memory) > 50 {
        s.Context.Memory = s.Context.Memory[len(s.Context.Memory)-50:]
    }
    s.UpdatedAt = time.Now()
}
```

**学习要点：**
- 记忆的分层管理
- 自动记忆淘汰策略
- 话题跟踪和上下文变量

### 上下文在推理中的应用

```go
func (e *Engine) buildChatMessages(session *models.Session, newMsg *models.Message) []openai.ChatCompletionMessage {
    var messages []openai.ChatCompletionMessage
    
    // 系统提示 + 上下文信息
    systemPrompt := session.AgentConfig.SystemPrompt
    if session.Context.CurrentTopic != "" {
        systemPrompt += fmt.Sprintf("\n当前话题: %s", session.Context.CurrentTopic)
    }
    
    messages = append(messages, openai.ChatCompletionMessage{
        Role:    openai.ChatMessageRoleSystem,
        Content: systemPrompt,
    })
    
    // 添加用户消息
    messages = append(messages, openai.ChatCompletionMessage{
        Role:    openai.ChatMessageRoleUser,
        Content: newMsg.Content,
    })
    
    return messages
}
```

**学习要点：**
- 上下文信息的注入方式
- 系统提示的动态构建
- 消息历史的管理

## 推理循环

推理循环是 Agent 智能行为的核心机制，实现了 Think-Act-Observe 模式。

### Think (思考)

```go
func (e *Engine) generateThinking(ctx context.Context, session *models.Session, messages []openai.ChatCompletionMessage) (*models.Message, error) {
    thinkingPrompt := `请先思考一下如何回答用户的问题。分析用户的需求，考虑需要使用哪些工具，以及如何组织回答。

思考过程：
1. 用户需求分析：...
2. 需要的工具：...
3. 执行计划：...`
    
    thinkingMessages := append(messages, openai.ChatCompletionMessage{
        Role:    openai.ChatMessageRoleSystem,
        Content: thinkingPrompt,
    })
    
    resp, err := e.client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
        Model:       session.AgentConfig.Model,
        Messages:    thinkingMessages,
        Temperature: 0.3, // 思考过程使用较低的温度
        MaxTokens:   500,
    })
    
    thinking := resp.Choices[0].Message.Content
    return models.NewMessage(session.ID, models.MessageTypeThinking, thinking), nil
}
```

**学习要点：**
- 思考提示的设计
- 温度参数的调整
- 思考过程的可视化

### Act (行动)

```go
// 主推理循环中的行动阶段
resp, err := e.client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
    Model:       session.AgentConfig.Model,
    Messages:    messages,
    Temperature: session.AgentConfig.Temperature,
    MaxTokens:   session.AgentConfig.MaxTokens,
    Tools:       e.buildToolDefinitions(session.AgentConfig.EnabledTools),
})

choice := resp.Choices[0]

// 检查是否有工具调用
if len(choice.Message.ToolCalls) > 0 {
    // 执行工具调用
    toolMessages, shouldContinue, err := e.handleToolCalls(ctx, session, choice.Message.ToolCalls)
    // ...
}
```

**学习要点：**
- LLM 参数的配置
- 工具定义的传递
- 工具调用的检测

### Observe (观察)

```go
func (e *Engine) handleToolCalls(ctx context.Context, session *models.Session, toolCalls []openai.ToolCall) ([]*models.Message, bool, error) {
    shouldContinue := false
    
    for _, toolCall := range toolCalls {
        result, err := e.toolBox.ExecuteTool(ctx, toolCall.Function.Name, args)
        
        if err == nil {
            shouldContinue = true // 工具执行成功，可能需要继续推理
        }
        
        // 记录工具执行结果
        resultMsg := models.NewMessage(session.ID, models.MessageTypeTool, "")
        resultMsg.ToolResult = &models.ToolResult{
            ToolCallID: toolCall.ID,
            Success:    err == nil,
            Result:     result,
        }
    }
    
    return messages, shouldContinue, nil
}
```

**学习要点：**
- 工具执行结果的评估
- 继续推理的决策逻辑
- 结果的结构化记录

### 循环控制

```go
// 推理循环的控制逻辑
for round := 0; round < e.maxRounds; round++ {
    log.Printf("推理轮次 %d/%d", round+1, e.maxRounds)
    
    // ... 执行推理步骤 ...
    
    if len(choice.Message.ToolCalls) > 0 {
        // 有工具调用，继续循环
        if !shouldContinue {
            break // 工具执行失败或完成，结束循环
        }
    } else {
        // 没有工具调用，生成最终响应
        finalMsg := models.NewMessage(session.ID, models.MessageTypeAssistant, choice.Message.Content)
        responses = append(responses, finalMsg)
        break
    }
}
```

**学习要点：**
- 循环终止条件
- 最大轮次限制
- 状态转移逻辑

## 实战演练

### 场景1：天气查询

**用户输入**: "北京今天天气怎么样？"

**Agent 处理流程**:

1. **Think**: 分析用户需求
   ```
   用户想查询北京的天气信息，我需要：
   1. 使用天气查询工具
   2. 参数：city = "北京"
   3. 格式化返回结果
   ```

2. **Act**: 调用天气工具
   ```json
   {
     "tool_calls": [{
       "function": {
         "name": "weather",
         "arguments": "{\"city\": \"北京\"}"
       }
     }]
   }
   ```

3. **Observe**: 获取天气结果
   ```
   🌤️ 北京 天气信息 (2023-10-01)
   🌡️ 温度: 25°C
   💧 湿度: 60%
   💨 风速: 12 km/h
   ☁️ 天气: 晴
   ```

4. **Response**: 生成用户友好的回答
   ```
   根据查询结果，北京今天天气晴朗，温度25°C，湿度60%，
   风速12 km/h。天气不错，适合外出活动！
   ```

### 场景2：复杂计算

**用户输入**: "计算一下 (25 + 15) * 3 的平方根"

**Agent 处理流程**:

1. **Think**: 分析数学表达式
   ```
   用户需要计算复合数学表达式：
   1. 先计算 (25 + 15) * 3 = 120
   2. 再计算 sqrt(120)
   3. 需要使用计算器工具
   ```

2. **Act**: 调用计算器工具
   ```json
   {
     "tool_calls": [{
       "function": {
         "name": "calculator", 
         "arguments": "{\"expression\": \"sqrt((25 + 15) * 3)\"}"
       }
     }]
   }
   ```

3. **Observe**: 获取计算结果
   ```
   🧮 计算结果:
   sqrt((25 + 15) * 3) = 10.954451150103322
   ```

4. **Response**: 格式化回答
   ```
   计算结果是：(25 + 15) * 3 的平方根 ≈ 10.95
   
   详细步骤：
   1. 25 + 15 = 40
   2. 40 * 3 = 120  
   3. √120 ≈ 10.95
   ```

### 场景3：多工具协作

**用户输入**: "帮我搜索一下北京的旅游景点，然后查查明天的天气"

**Agent 处理流程**:

1. **Think**: 分析复合需求
   ```
   用户有两个需求：
   1. 搜索北京旅游景点 - 使用搜索工具
   2. 查询明天天气 - 使用天气工具
   需要分步执行
   ```

2. **Act 1**: 搜索旅游景点
   ```json
   {
     "tool_calls": [{
       "function": {
         "name": "search",
         "arguments": "{\"query\": \"北京旅游景点推荐\"}"
       }
     }]
   }
   ```

3. **Observe 1**: 获取搜索结果

4. **Act 2**: 查询天气
   ```json
   {
     "tool_calls": [{
       "function": {
         "name": "weather", 
         "arguments": "{\"city\": \"北京\", \"date\": \"2023-10-02\"}"
       }
     }]
   }
   ```

5. **Observe 2**: 获取天气结果

6. **Response**: 综合回答
   ```
   为您找到了北京的热门旅游景点和明天的天气信息：
   
   🏛️ 推荐景点：
   1. 故宫博物院 - 中国古代宫殿建筑群
   2. 天安门广场 - 世界最大城市广场
   3. 长城 - 世界文化遗产
   
   🌤️ 明天天气：
   北京明天晴，温度22°C，适合外出游览！
   建议您选择户外景点，记得做好防晒。
   ```

## 总结

通过以上学习，你应该掌握了：

1. **Agent 的核心概念**: 感知-决策-执行的循环
2. **工具系统设计**: 插件化、可扩展的工具架构
3. **上下文管理**: 记忆和状态的维护机制
4. **推理循环**: Think-Act-Observe 的实现
5. **实际应用**: 复杂任务的分解和执行

这些概念构成了现代 AI Agent 的基础，理解了这些原理，你就能够：
- 设计和实现自己的 Agent 系统
- 添加新的工具和能力
- 优化 Agent 的性能和用户体验
- 处理更复杂的任务场景

继续探索和实践，你将能够构建出更强大的 AI Agent 应用！
