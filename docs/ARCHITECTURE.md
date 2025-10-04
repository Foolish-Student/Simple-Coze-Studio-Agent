# 架构设计文档

本文档详细介绍 Simple Coze Studio 的架构设计和核心原理。

## 整体架构

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   前端 (Web)    │    │   后端 (Go)     │    │   LLM (OpenAI)  │
│                 │    │                 │    │                 │
│  - HTML/CSS/JS  │◄──►│  - Gin Router   │◄──►│  - GPT-3.5/4    │
│  - 实时交互     │    │  - Agent Engine │    │  - Tool Calling │
│  - 会话管理     │    │  - Tool System  │    │  - Chat API     │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                │
                                ▼
                       ┌─────────────────┐
                       │   存储层        │
                       │                 │
                       │  - Memory Store │
                       │  - Session Data │
                       │  - Message Data │
                       └─────────────────┘
```

## 核心组件

### 1. Agent Engine (Agent 引擎)

Agent 引擎是系统的核心，负责处理用户消息并协调各个组件。

**主要职责：**
- 消息处理和推理循环
- 工具调用决策
- 上下文管理
- 思考过程生成

**工作流程：**
```
用户输入 → 思考分析 → 工具调用 → 结果整合 → 响应生成
    ↑                                              ↓
    └─────────────── 多轮推理循环 ←─────────────────┘
```

**核心算法：Think-Act-Observe 循环**
```go
for round := 0; round < maxRounds; round++ {
    // Think: 分析用户需求，决定下一步行动
    thinking := generateThinking(userMessage)
    
    // Act: 调用 LLM，可能触发工具调用
    response := callLLM(messages, tools)
    
    if hasToolCalls(response) {
        // 执行工具调用
        results := executeTools(response.ToolCalls)
        
        // Observe: 观察工具执行结果，决定是否继续
        if shouldContinue(results) {
            continue // 继续下一轮推理
        }
    }
    
    // 生成最终响应
    break
}
```

### 2. Tool System (工具系统)

工具系统提供可扩展的工具调用能力。

**设计原则：**
- 统一接口：所有工具实现相同的 Tool 接口
- 参数验证：自动验证工具参数
- 错误处理：统一的错误处理机制
- 易于扩展：可以轻松添加新工具

**工具接口定义：**
```go
type Tool interface {
    Name() string                    // 工具名称
    Description() string             // 工具描述
    Parameters() interface{}         // 参数定义 (JSON Schema)
    Execute(ctx context.Context, args map[string]interface{}) (string, error)
}
```

**内置工具：**
1. **WeatherTool**: 天气查询
2. **CalculatorTool**: 数学计算
3. **SearchTool**: 信息搜索
4. **FileTool**: 文件操作

### 3. Context Management (上下文管理)

上下文管理负责维护对话状态和记忆。

**上下文结构：**
```go
type Context struct {
    Variables    map[string]interface{} // 上下文变量
    Memory       []string               // 长期记忆
    CurrentTopic string                 // 当前话题
    UserInfo     map[string]string      // 用户信息
}
```

**记忆策略：**
- **短期记忆**: 当前会话的消息历史
- **长期记忆**: 重要信息的持久化存储
- **话题跟踪**: 自动识别和跟踪对话话题
- **上下文变量**: 动态存储会话中的关键信息

### 4. Message Processing (消息处理)

消息处理系统管理不同类型的消息。

**消息类型：**
- `user`: 用户消息
- `assistant`: AI 助手响应
- `system`: 系统消息
- `tool`: 工具调用
- `thinking`: 思考过程

**消息流转：**
```
用户输入 → 创建 user 消息 → Agent 处理 → 生成响应消息链
                                    ↓
            thinking → tool_call → tool_result → assistant
```

### 5. Storage Layer (存储层)

存储层提供数据持久化能力。

**存储接口：**
```go
type Storage interface {
    // Session 操作
    SaveSession(session *Session) error
    GetSession(sessionID string) (*Session, error)
    ListSessions() ([]*Session, error)
    DeleteSession(sessionID string) error
    
    // Message 操作
    SaveMessage(message *Message) error
    GetMessage(messageID string) (*Message, error)
    GetMessages(sessionID string, limit, offset int) ([]*Message, error)
    DeleteMessage(messageID string) error
}
```

**实现：**
- **MemoryStorage**: 内存存储（当前实现）
- **可扩展**: 可以实现数据库存储（MySQL、PostgreSQL 等）

## 关键设计决策

### 1. 推理循环设计

**问题**: 如何实现智能的工具调用和多轮推理？

**解决方案**: 采用 Think-Act-Observe 循环
- **Think**: 生成思考过程，分析用户需求
- **Act**: 调用 LLM，可能触发工具调用
- **Observe**: 观察结果，决定是否继续推理

**优势**:
- 支持复杂的多步骤任务
- 提供透明的推理过程
- 避免无限循环

### 2. 工具系统设计

**问题**: 如何设计可扩展的工具系统？

**解决方案**: 基于接口的插件化架构
- 统一的 Tool 接口
- JSON Schema 参数定义
- 自动参数验证和错误处理

**优势**:
- 易于添加新工具
- 类型安全的参数传递
- 统一的错误处理

### 3. 上下文管理

**问题**: 如何管理长对话的上下文？

**解决方案**: 分层上下文管理
- 短期记忆：消息历史
- 长期记忆：重要信息提取
- 话题跟踪：自动话题识别

**优势**:
- 支持长对话
- 自动记忆管理
- 话题连续性

### 4. 消息类型设计

**问题**: 如何表示复杂的对话流程？

**解决方案**: 多类型消息系统
- 不同类型消息表示不同的对话阶段
- 支持工具调用的完整生命周期
- 透明的思考过程

**优势**:
- 完整的对话追踪
- 调试友好
- 用户体验透明

## 性能考虑

### 1. 并发处理

- 使用 Go 的 goroutine 处理并发请求
- 读写锁保护共享数据
- 无状态的 HTTP 处理器

### 2. 内存管理

- 消息历史限制（避免内存泄漏）
- 长期记忆数量限制
- 定期清理过期会话

### 3. API 限流

- OpenAI API 调用频率控制
- 请求队列管理
- 错误重试机制

## 扩展性设计

### 1. 新工具添加

```go
// 1. 实现 Tool 接口
type MyTool struct{}

func (t *MyTool) Name() string { return "my_tool" }
func (t *MyTool) Description() string { return "我的工具" }
func (t *MyTool) Parameters() interface{} { /* 参数定义 */ }
func (t *MyTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
    // 工具逻辑
}

// 2. 注册工具
toolBox.RegisterTool(&MyTool{})
```

### 2. 存储后端切换

```go
// 实现 Storage 接口
type DatabaseStorage struct {
    db *sql.DB
}

func (s *DatabaseStorage) SaveSession(session *Session) error {
    // 数据库存储逻辑
}

// 使用新存储
storage := &DatabaseStorage{db: db}
```

### 3. 新 LLM 支持

```go
// 扩展 Agent 引擎支持不同的 LLM
type LLMProvider interface {
    CreateCompletion(ctx context.Context, req CompletionRequest) (*CompletionResponse, error)
}

// 实现新的 LLM 提供商
type ClaudeProvider struct{}
```

## 安全考虑

### 1. 工具安全

- 文件访问路径限制
- 危险操作白名单
- 参数输入验证

### 2. API 安全

- CORS 配置
- 请求大小限制
- 错误信息脱敏

### 3. 数据安全

- 敏感信息过滤
- 会话隔离
- 数据加密（如需要）

## 监控和日志

### 1. 结构化日志

- 请求追踪
- 性能指标
- 错误记录

### 2. 健康检查

- API 可用性监控
- 依赖服务状态
- 资源使用情况

这个架构设计确保了系统的可扩展性、可维护性和性能，为学习 AI Agent 原理提供了清晰的参考。
