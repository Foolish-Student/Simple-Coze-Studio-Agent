# Simple Coze Studio - 简易版 Agent 工作台

这是一个简化版的 Coze Studio 实现，用于学习 AI Agent 的工作原理。

## 核心功能

### 🤖 Agent 引擎
- **上下文管理**: 维护对话历史和状态
- **工具调用**: 支持多种工具的动态调用
- **推理链**: 实现思考-行动-观察的循环
- **记忆系统**: 短期和长期记忆管理

### 🛠️ 工具系统
- **天气查询**: 获取城市天气信息
- **计算器**: 执行数学计算
- **搜索工具**: 模拟网络搜索
- **文件操作**: 读写文件
- **可扩展**: 易于添加新工具

### 💬 对话管理
- **多轮对话**: 维护完整的对话上下文
- **消息类型**: 支持文本、工具调用、系统消息等
- **会话管理**: 独立的会话隔离

## 项目结构

```
simple-coze-studio/
├── main.go              # 程序入口
├── config/              # 配置管理
├── agent/               # Agent 核心引擎
├── tools/               # 工具实现
├── models/              # 数据模型
├── handlers/            # HTTP 处理器
├── services/            # 业务服务
├── storage/             # 存储层
└── web/                 # 前端文件
```

## 快速开始

### 方法一：前后端分离开发（推荐）

**后端 (GoLand):**
1. 在 GoLand 中打开项目
2. 设置环境变量（Run Configuration）
3. 运行 `main.go`，后端将启动在 http://localhost:8080

**前端:**
1. 运行前端服务：
```bash
./start.sh
```
2. 访问 http://localhost:3000

详细设置请参考：[GoLand 开发环境设置指南](docs/GOLAND_SETUP.md)

### 方法二：手动启动

1. 安装依赖
```bash
go mod tidy
```

2. 配置环境变量（选择其一）

**使用 OpenAI:**
```bash
export OPENAI_API_KEY="your-openai-api-key"
export OPENAI_BASE_URL="https://api.openai.com/v1"  # 可选
export OPENAI_MODEL="gpt-3.5-turbo"                 # 可选
```

**使用字节豆包:**
```bash
export ARK_API_KEY="your-ark-api-key"
export ARK_BASE_URL="https://ark.cn-beijing.volces.com/api/v3"  # 可选
export ARK_MODEL="doubao-seed-1-6-250615"                       # 可选
```

3. 运行服务
```bash
go run main.go
```

4. 访问 http://localhost:8080

## API 接口

### 创建会话
```bash
POST /api/sessions
```

### 发送消息
```bash
POST /api/sessions/{session_id}/messages
{
  "content": "帮我查询北京的天气"
}
```

### 获取会话历史
```bash
GET /api/sessions/{session_id}/messages
```

## 学习要点

### 1. Agent 工作流程
- 接收用户输入
- 分析需要使用的工具
- 执行工具调用
- 整合结果并响应

### 2. 上下文管理
- 对话历史保存
- 状态维护
- 记忆检索

### 3. 工具系统设计
- 统一的工具接口
- 参数验证
- 错误处理

### 4. 推理链实现
- Think-Act-Observe 循环
- 决策逻辑
- 结果整合
