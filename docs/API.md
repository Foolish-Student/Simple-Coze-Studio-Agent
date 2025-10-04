# API 文档

Simple Coze Studio 提供了完整的 RESTful API，支持会话管理、消息处理和工具调用。

## 基础信息

- **Base URL**: `http://localhost:8080/api`
- **Content-Type**: `application/json`
- **响应格式**: JSON

## 通用响应格式

### 成功响应
```json
{
  "success": true,
  "data": {...},
  "count": 10,
  "message": "操作成功"
}
```

### 错误响应
```json
{
  "error": "错误描述"
}
```

## 会话管理 API

### 1. 创建会话

**POST** `/sessions`

**请求体:**
```json
{
  "title": "我的会话"
}
```

**响应:**
```json
{
  "success": true,
  "data": {
    "id": "session-uuid",
    "title": "我的会话",
    "status": "active",
    "agent_config": {...},
    "context": {...},
    "created_at": "2023-10-01T12:00:00Z",
    "updated_at": "2023-10-01T12:00:00Z"
  }
}
```

### 2. 获取会话列表

**GET** `/sessions`

**响应:**
```json
{
  "success": true,
  "data": [...],
  "count": 5
}
```

### 3. 获取会话详情

**GET** `/sessions/{session_id}`

### 4. 删除会话

**DELETE** `/sessions/{session_id}`

### 5. 更新会话配置

**PUT** `/sessions/{session_id}/config`

**请求体:**
```json
{
  "agent_config": {
    "name": "智能助手",
    "model": "gpt-3.5-turbo",
    "temperature": 0.7,
    "max_tokens": 2000,
    "enabled_tools": ["weather", "calculator"],
    "thinking_enabled": true
  }
}
```

## 消息管理 API

### 1. 发送消息

**POST** `/sessions/{session_id}/messages`

**请求体:**
```json
{
  "content": "帮我查询北京的天气"
}
```

**响应:**
```json
{
  "success": true,
  "data": [
    {
      "id": "msg-uuid",
      "session_id": "session-uuid",
      "type": "user",
      "content": "帮我查询北京的天气",
      "created_at": "2023-10-01T12:00:00Z"
    },
    {
      "id": "msg-uuid-2",
      "type": "thinking",
      "content": "用户想查询北京天气，我需要使用天气工具...",
      "created_at": "2023-10-01T12:00:01Z"
    },
    {
      "id": "msg-uuid-3",
      "type": "tool",
      "tool_call": {
        "id": "call-uuid",
        "name": "weather",
        "arguments": {"city": "北京"}
      },
      "tool_result": {
        "success": true,
        "result": "北京今天晴，温度25°C..."
      },
      "created_at": "2023-10-01T12:00:02Z"
    },
    {
      "id": "msg-uuid-4",
      "type": "assistant",
      "content": "根据查询结果，北京今天天气晴朗...",
      "created_at": "2023-10-01T12:00:03Z"
    }
  ],
  "count": 4
}
```

### 2. 获取消息历史

**GET** `/sessions/{session_id}/messages`

**查询参数:**
- `limit`: 限制数量 (默认: 50)
- `offset`: 偏移量 (默认: 0)

### 3. 获取单条消息

**GET** `/sessions/{session_id}/messages/{message_id}`

### 4. 删除消息

**DELETE** `/sessions/{session_id}/messages/{message_id}`

### 5. 获取消息统计

**GET** `/sessions/{session_id}/messages/stats`

**响应:**
```json
{
  "success": true,
  "data": {
    "total_messages": 20,
    "user_messages": 10,
    "assistant_messages": 8,
    "tool_messages": 2,
    "thinking_messages": 10,
    "tool_calls": 5
  }
}
```

### 6. 搜索消息

**GET** `/sessions/{session_id}/messages/search?q=关键词`

## 工具管理 API

### 1. 获取工具列表

**GET** `/tools`

**响应:**
```json
{
  "success": true,
  "data": [
    {
      "name": "weather",
      "description": "查询城市天气信息",
      "parameters": {
        "type": "object",
        "properties": {
          "city": {
            "type": "string",
            "description": "城市名称"
          }
        },
        "required": ["city"]
      }
    }
  ],
  "count": 4
}
```

### 2. 获取工具详情

**GET** `/tools/{tool_name}`

### 3. 执行工具

**POST** `/tools/{tool_name}/execute`

**请求体:**
```json
{
  "arguments": {
    "city": "北京"
  }
}
```

**响应:**
```json
{
  "success": true,
  "data": {
    "tool": "weather",
    "result": "🌤️ 北京 天气信息..."
  }
}
```

## 健康检查

**GET** `/health`

**响应:**
```json
{
  "status": "healthy",
  "version": "1.0.0",
  "message": "Simple Coze Studio is running"
}
```

## 错误代码

| HTTP 状态码 | 描述 |
|------------|------|
| 200 | 成功 |
| 201 | 创建成功 |
| 400 | 请求参数错误 |
| 404 | 资源不存在 |
| 500 | 服务器内部错误 |

## 使用示例

### 完整的对话流程

1. **创建会话**
```bash
curl -X POST http://localhost:8080/api/sessions \
  -H "Content-Type: application/json" \
  -d '{"title": "天气查询会话"}'
```

2. **发送消息**
```bash
curl -X POST http://localhost:8080/api/sessions/{session_id}/messages \
  -H "Content-Type: application/json" \
  -d '{"content": "北京今天天气怎么样？"}'
```

3. **查看消息历史**
```bash
curl http://localhost:8080/api/sessions/{session_id}/messages
```

### JavaScript 示例

```javascript
// 创建会话
const session = await fetch('/api/sessions', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ title: '我的会话' })
}).then(r => r.json());

// 发送消息
const messages = await fetch(`/api/sessions/${session.data.id}/messages`, {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ content: '你好' })
}).then(r => r.json());

console.log(messages.data);
```
