# 字节跳动豆包模型集成指南

本文档介绍如何在 Simple Coze Studio 中使用字节跳动的豆包模型。

## 🤖 关于豆包模型

豆包是字节跳动推出的大语言模型，具有以下特点：
- 强大的中文理解和生成能力
- 支持工具调用（Function Calling）
- 支持深度思考模式
- 高性价比的 API 服务

## 🚀 快速开始

### 1. 获取 API Key

1. 访问 [火山引擎控制台](https://console.volcengine.com/)
2. 开通"豆包大模型"服务
3. 创建 API Key
4. 记录你的 API Key（格式类似：`522ed79c-fd91-49ef-814f`）

### 2. 配置环境变量

```bash
export ARK_API_KEY="your-ark-api-key"
```

可选配置：
```bash
export ARK_BASE_URL="https://ark.cn-beijing.volces.com/api/v3"  # 默认值
export ARK_MODEL="doubao-seed-1-6-250615"                       # 默认值
```

### 3. 启动服务

```bash
./start.sh
```

系统会自动检测到豆包配置并使用豆包模型。

## 📊 支持的模型

| 模型名称 | 模型ID | 特点 |
|---------|--------|------|
| 豆包种子模型 | doubao-seed-1-6-250615 | 通用对话模型，支持工具调用 |
| 豆包 Pro | doubao-pro-32k | 更强的推理能力，32K 上下文 |
| 豆包 Lite | doubao-lite-4k | 轻量级模型，响应更快 |

## 🛠️ 工具调用支持

豆包模型完全支持工具调用功能，包括：

- ✅ 天气查询工具
- ✅ 数学计算工具
- ✅ 搜索工具
- ✅ 文件操作工具

### 工具调用示例

**用户**: "帮我查询北京的天气"

**豆包处理流程**:
1. 分析用户需求
2. 识别需要使用天气工具
3. 调用天气工具获取数据
4. 整合结果返回用户

## 🧠 深度思考模式

豆包支持深度思考模式，但在当前实现中默认关闭以提高响应速度。

### 配置深度思考

如果你想启用深度思考功能，可以修改 `llm/doubao.go` 文件：

```go
// 在 CreateChatCompletion 方法中修改
Thinking: &DoubaoThinking{
    Type: "enabled", // 启用深度思考
    // Type: "auto",    // 自动判断
    // Type: "disabled", // 禁用（默认）
},
```

**注意**: 启用深度思考会显著增加响应时间，建议根据实际需求选择。

## 🔧 高级配置

### 自定义 API 端点

如果你使用的是私有化部署或其他区域的服务：

```bash
export ARK_BASE_URL="https://your-custom-endpoint.com/api/v3"
```

### 调整模型参数

你可以在会话配置中调整模型参数：

```json
{
  "agent_config": {
    "model": "doubao-seed-1-6-250615",
    "temperature": 0.7,
    "max_tokens": 2000
  }
}
```

## 🔍 调试和问题排查

### 常见问题

1. **API Key 无效**
   ```
   错误: API 请求失败 (状态码: 401)
   ```
   解决: 检查 ARK_API_KEY 是否正确设置

2. **模型不存在**
   ```
   错误: 模型 'model-name' 不存在
   ```
   解决: 确认模型名称是否正确，检查你的账户是否有权限使用该模型

3. **请求超时**
   ```
   错误: 请求超时
   ```
   解决: 检查网络连接，或增加超时时间

### 启用详细日志

在启动时设置环境变量：
```bash
export LOG_LEVEL=debug
./start.sh
```

### 测试 API 连接

你可以使用 curl 测试 API 连接：

```bash
curl https://ark.cn-beijing.volces.com/api/v3/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer your-ark-api-key" \
  -d '{
    "model": "doubao-seed-1-6-250615",
    "messages": [
      {
        "role": "user",
        "content": "你好"
      }
    ]
  }'
```

## 💡 最佳实践

### 1. 模型选择

- **日常对话**: 使用 `doubao-seed-1-6-250615`
- **复杂推理**: 使用 `doubao-pro-32k`
- **快速响应**: 使用 `doubao-lite-4k`

### 2. 参数调优

- **创意性任务**: 设置较高的 temperature (0.8-1.0)
- **事实性任务**: 设置较低的 temperature (0.1-0.3)
- **平衡性任务**: 使用默认值 (0.7)

### 3. 工具调用优化

- 为工具提供清晰的描述和参数定义
- 合理设置最大工具调用次数
- 处理工具调用失败的情况

## 🆚 与 OpenAI 的对比

| 特性 | 豆包 | OpenAI |
|------|------|--------|
| 中文支持 | ⭐⭐⭐⭐⭐ | ⭐⭐⭐⭐ |
| 工具调用 | ✅ | ✅ |
| 深度思考 | ✅ | ❌ |
| 价格 | 💰💰 | 💰💰💰 |
| 响应速度 | 快 | 快 |

## 📈 性能监控

### 请求统计

系统会自动记录：
- 请求次数
- 响应时间
- Token 使用量
- 错误率

### 成本控制

监控 Token 使用情况：
- 输入 Token 数
- 输出 Token 数
- 总成本估算

## 🔄 迁移指南

### 从 OpenAI 迁移到豆包

1. **更新环境变量**:
   ```bash
   unset OPENAI_API_KEY
   export ARK_API_KEY="your-ark-api-key"
   ```

2. **重启服务**:
   ```bash
   ./start.sh
   ```

3. **验证功能**:
   - 测试基本对话
   - 验证工具调用
   - 检查中文处理

### 双模型支持

你也可以保留两个配置，通过环境变量切换：

```bash
# 使用豆包
export ARK_API_KEY="your-ark-key"
unset OPENAI_API_KEY

# 使用 OpenAI
export OPENAI_API_KEY="your-openai-key"
unset ARK_API_KEY
```

## 📞 技术支持

如果遇到问题，可以：

1. 查看 [火山引擎文档](https://www.volcengine.com/docs/82379)
2. 检查项目的 GitHub Issues
3. 联系技术支持

---

通过集成豆包模型，Simple Coze Studio 现在支持更强的中文处理能力和更经济的使用成本。享受你的 AI Agent 开发之旅！ 🚀
