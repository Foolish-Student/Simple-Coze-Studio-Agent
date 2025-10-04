package main

import (
	"log"
	"net/http"
	"simple-coze-studio/agent"
	"simple-coze-studio/config"
	"simple-coze-studio/handlers"
	"simple-coze-studio/services"
	"simple-coze-studio/storage"
	"simple-coze-studio/tools"

	"github.com/gin-gonic/gin"
)

// main 程序入口点
// 负责初始化所有组件并启动 HTTP 服务器
func main() {
	// 从环境变量加载应用配置
	cfg := config.Load()

	// 验证必需的 API Key 是否已设置
	// 根据不同的 LLM 提供商显示相应的错误信息
	if cfg.LLM.APIKey == "" {
		if cfg.LLM.Provider == "doubao" {
			log.Fatal("请设置 ARK_API_KEY 环境变量")
		} else {
			log.Fatal("请设置 OPENAI_API_KEY 环境变量")
		}
	}

	// 输出启动信息，显示当前配置
	log.Printf("🚀 启动 Simple Coze Studio...")
	log.Printf("🤖 LLM 提供商: %s", cfg.LLM.Provider)
	log.Printf("📊 使用模型: %s", cfg.LLM.Model)
	if cfg.LLM.BaseURL != "" {
		log.Printf("🌐 API 基础URL: %s", cfg.LLM.BaseURL)
	}

	// 初始化数据存储层
	// 这里使用内存存储，实际项目中可以替换为数据库存储
	storage := storage.NewMemoryStorage()

	// 根据配置的 LLM 提供商初始化相应的 Agent 引擎
	var agentEngine *agent.Engine
	switch cfg.LLM.Provider {
	case "doubao":
		// 使用字节跳动豆包模型
		agentEngine = agent.NewEngineWithDoubao(cfg.LLM.APIKey, cfg.LLM.BaseURL, storage)
		log.Printf("🎯 使用字节跳动豆包模型")
	default:
		// 默认使用 OpenAI 模型
		agentEngine = agent.NewEngineWithOpenAI(cfg.LLM.APIKey, cfg.LLM.BaseURL, storage)
		log.Printf("🎯 使用 OpenAI 模型")
	}

	// 初始化工具箱，注册所有可用的工具
	toolBox := tools.NewToolBox()

	// 初始化业务服务层
	// 会话服务：管理对话会话的生命周期
	sessionService := services.NewSessionService(storage, cfg)
	// 消息服务：处理消息的发送、接收和 Agent 推理
	messageService := services.NewMessageService(storage, sessionService, agentEngine)

	// 初始化 HTTP 处理器
	// 这些处理器将业务逻辑暴露为 REST API
	sessionHandler := handlers.NewSessionHandler(sessionService)
	messageHandler := handlers.NewMessageHandler(messageService)
	toolHandler := handlers.NewToolHandler(toolBox)

	// 设置 Gin 为发布模式，减少日志输出
	gin.SetMode(gin.ReleaseMode)

	// 创建 Gin 路由器实例
	r := gin.New()

	// 注册中间件
	r.Use(gin.Logger())     // 请求日志中间件
	r.Use(gin.Recovery())   // 恢复中间件，防止程序崩溃
	r.Use(corsMiddleware()) // 跨域资源共享中间件

	// 配置静态文件服务
	// 为前端资源提供 HTTP 访问
	r.Static("/static", "./web/static")             // 静态资源目录
	r.StaticFile("/", "./web/index.html")           // 根路径返回首页
	r.StaticFile("/index.html", "./web/index.html") // 显式首页路径

	// 配置 API 路由组
	api := r.Group("/api")
	{
		// 会话管理 API 路由组
		sessions := api.Group("/sessions")
		{
			sessions.POST("", sessionHandler.CreateSession)                 // 创建新会话
			sessions.GET("", sessionHandler.ListSessions)                   // 获取会话列表
			sessions.GET("/:id", sessionHandler.GetSession)                 // 获取特定会话详情
			sessions.DELETE("/:id", sessionHandler.DeleteSession)           // 删除会话
			sessions.PUT("/:id/config", sessionHandler.UpdateSessionConfig) // 更新会话配置

			// 消息管理 API（嵌套在会话路由下）
			sessions.POST("/:id/messages", messageHandler.SendMessage)                // 发送消息并获取 Agent 响应
			sessions.GET("/:id/messages", messageHandler.GetMessages)                 // 获取会话消息历史
			sessions.GET("/:id/messages/stats", messageHandler.GetMessageStats)       // 获取消息统计信息
			sessions.GET("/:id/messages/search", messageHandler.SearchMessages)       // 搜索消息内容
			sessions.GET("/:id/messages/:messageId", messageHandler.GetMessage)       // 获取特定消息详情
			sessions.DELETE("/:id/messages/:messageId", messageHandler.DeleteMessage) // 删除特定消息
		}

		// 工具管理 API 路由组
		tools := api.Group("/tools")
		{
			tools.GET("", toolHandler.ListTools)                  // 获取可用工具列表
			tools.GET("/:name", toolHandler.GetTool)              // 获取特定工具详情
			tools.POST("/:name/execute", toolHandler.ExecuteTool) // 直接执行工具（用于测试）
		}

		// 健康检查 API
		// 用于监控服务状态和版本信息
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status":  "healthy",
				"version": "1.0.0",
				"message": "Simple Coze Studio is running",
			})
		})
	}

	// 构建服务器监听地址
	addr := cfg.Server.Host + ":" + cfg.Server.Port

	// 输出服务启动成功信息
	log.Printf("🌟 服务启动成功!")
	log.Printf("🔗 访问地址: http://localhost:%s", cfg.Server.Port)
	log.Printf("📚 API 文档: http://localhost:%s/api/health", cfg.Server.Port)

	// 启动 HTTP 服务器
	// 这是一个阻塞调用，服务器将一直运行直到程序终止
	if err := r.Run(addr); err != nil {
		log.Fatal("启动服务器失败: ", err)
	}
}

// corsMiddleware 跨域资源共享中间件
// 允许前端从不同端口访问后端 API
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 允许所有来源的跨域请求（生产环境中应该限制具体域名）
		c.Header("Access-Control-Allow-Origin", "*")
		// 允许的 HTTP 方法
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		// 允许的请求头
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")

		// 处理预检请求（OPTIONS 方法）
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		// 继续处理请求
		c.Next()
	}
}
