# GoLand 开发环境设置指南

本文档介绍如何在 GoLand 中设置和运行 Simple Coze Studio 后端服务。

## 🚀 快速设置

### 1. 打开项目

1. 启动 GoLand
2. 选择 `File` → `Open`
3. 选择项目根目录（包含 `go.mod` 的文件夹）
4. 点击 `Open`

### 2. 配置环境变量

在 GoLand 中设置环境变量有两种方式：

#### 方式一：通过 Run Configuration

1. 点击右上角的 `Add Configuration...`
2. 点击 `+` 添加新配置
3. 选择 `Go Build`
4. 设置以下参数：
   - **Name**: `Simple Coze Studio`
   - **Run kind**: `File`
   - **Files**: `main.go`
   - **Working directory**: 项目根目录
   - **Environment**: 添加环境变量

**环境变量设置（选择其一）:**

**使用 OpenAI:**
```
OPENAI_API_KEY=your-openai-api-key
OPENAI_BASE_URL=https://api.openai.com/v1
OPENAI_MODEL=gpt-3.5-turbo
```

**使用字节豆包:**
```
ARK_API_KEY=your-ark-api-key
ARK_BASE_URL=https://ark.cn-beijing.volces.com/api/v3
ARK_MODEL=doubao-seed-1-6-250615
```

**服务器配置:**
```
PORT=8080
HOST=0.0.0.0
```

#### 方式二：通过 .env 文件

1. 复制环境变量模板：
   ```bash
   cp env.example .env
   ```

2. 编辑 `.env` 文件，设置你的 API Key

3. 安装 EnvFile 插件（可选）：
   - `File` → `Settings` → `Plugins`
   - 搜索并安装 `EnvFile`
   - 在 Run Configuration 中启用 EnvFile 并指向 `.env` 文件

### 3. 运行项目

1. 点击右上角的绿色运行按钮 ▶️
2. 或者使用快捷键 `Shift + F10`
3. 查看控制台输出，确认服务启动成功

预期输出：
```
🚀 启动 Simple Coze Studio...
🤖 LLM 提供商: doubao
📊 使用模型: doubao-seed-1-6-250615
🌐 API 基础URL: https://ark.cn-beijing.volces.com/api/v3
🎯 使用字节跳动豆包模型
🌟 服务启动成功!
🔗 访问地址: http://localhost:8080
📚 API 文档: http://localhost:8080/api/health
```

### 4. 启动前端

在终端中运行：
```bash
./start.sh
```

前端将运行在 http://localhost:3000

## 🔧 开发技巧

### 1. 调试模式

1. 在代码中设置断点
2. 点击右上角的调试按钮 🐛
3. 或者使用快捷键 `Shift + F9`

### 2. 热重载

GoLand 支持代码修改后自动重新编译运行：

1. 安装 Air 工具：
   ```bash
   go install github.com/cosmtrek/air@latest
   ```

2. 在项目根目录创建 `.air.toml` 配置文件：
   ```toml
   root = "."
   testdata_dir = "testdata"
   tmp_dir = "tmp"

   [build]
   args_bin = []
   bin = "./tmp/main"
   cmd = "go build -o ./tmp/main ."
   delay = 1000
   exclude_dir = ["assets", "tmp", "vendor", "testdata", "web"]
   exclude_file = []
   exclude_regex = ["_test.go"]
   exclude_unchanged = false
   follow_symlink = false
   full_bin = ""
   include_dir = []
   include_ext = ["go", "tpl", "tmpl", "html"]
   kill_delay = "0s"
   log = "build-errors.log"
   send_interrupt = false
   stop_on_root = false

   [color]
   app = ""
   build = "yellow"
   main = "magenta"
   runner = "green"
   watcher = "cyan"

   [log]
   time = false

   [misc]
   clean_on_exit = false
   ```

3. 在终端中运行：
   ```bash
   air
   ```

### 3. 测试运行

运行所有测试：
```bash
go test ./...
```

运行特定包的测试：
```bash
go test ./tools
```

### 4. 代码格式化

GoLand 会自动格式化代码，你也可以手动格式化：
- `Ctrl + Alt + L` (Windows/Linux)
- `Cmd + Alt + L` (macOS)

## 🐛 常见问题

### 1. 端口被占用

如果 8080 端口被占用，可以修改环境变量：
```
PORT=8081
```

或者在代码中临时修改：
```go
// main.go
addr := "localhost:8081"
```

### 2. 依赖问题

如果遇到依赖问题，在终端运行：
```bash
go mod tidy
go mod download
```

### 3. CORS 错误

如果前端无法访问后端 API，检查：
1. 后端是否正确启动在 8080 端口
2. 前端是否正确配置了后端地址
3. 浏览器控制台是否有 CORS 错误

### 4. API Key 错误

确认环境变量设置正确：
- OpenAI: `OPENAI_API_KEY`
- 豆包: `ARK_API_KEY`

## 📝 开发工作流

### 推荐的开发流程：

1. **启动后端**: 在 GoLand 中运行后端服务
2. **启动前端**: 运行 `./start.sh` 启动前端服务
3. **开发调试**: 
   - 后端：在 GoLand 中设置断点调试
   - 前端：使用浏览器开发者工具
4. **测试功能**: 在前端界面测试各项功能
5. **查看日志**: 在 GoLand 控制台查看后端日志

### 文件监控：

GoLand 会自动监控文件变化，当你修改代码时：
- Go 文件修改后需要重新运行
- 前端文件修改后刷新浏览器即可

## 🔗 相关链接

- [GoLand 官方文档](https://www.jetbrains.com/help/go/)
- [Go 开发指南](https://golang.org/doc/)
- [项目 API 文档](./API.md)
- [架构设计文档](./ARCHITECTURE.md)

---

现在你可以在 GoLand 中愉快地开发 Simple Coze Studio 了！🚀
