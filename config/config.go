// Package config 提供应用程序配置管理功能
// 负责从环境变量读取配置信息，并提供默认值
package config

import (
	"os"
	"strconv"
)

// Config 应用程序主配置结构
// 包含服务器配置和 LLM 配置两个主要部分
type Config struct {
	Server ServerConfig `json:"server"` // HTTP 服务器相关配置
	LLM    LLMConfig    `json:"llm"`    // 大语言模型相关配置
}

// LLMConfig 大语言模型配置结构
// 支持多种 LLM 提供商（OpenAI、豆包等）
type LLMConfig struct {
	Provider string `json:"provider"` // LLM 提供商：openai 或 doubao
	APIKey   string `json:"api_key"`  // API 密钥
	BaseURL  string `json:"base_url"` // API 基础 URL
	Model    string `json:"model"`    // 使用的模型名称
}

// ServerConfig HTTP 服务器配置结构
type ServerConfig struct {
	Port string `json:"port"` // 服务器监听端口
	Host string `json:"host"` // 服务器监听地址
}

// Load 从环境变量加载应用配置
// 该函数会自动检测可用的 LLM 提供商并设置相应配置
func Load() *Config {
	// 默认使用 OpenAI 配置
	provider := "openai"
	apiKey := getEnv("OPENAI_API_KEY", "")
	baseURL := getEnv("OPENAI_BASE_URL", "")
	model := getEnv("OPENAI_MODEL", "gpt-3.5-turbo")

	// 如果检测到豆包 API Key，优先使用豆包配置
	// 这种设计让用户可以通过设置不同的环境变量来切换 LLM 提供商
	if doubaoKey := getEnv("ARK_API_KEY", ""); doubaoKey != "" {
		provider = "doubao"
		apiKey = doubaoKey
		baseURL = getEnv("ARK_BASE_URL", "https://ark.cn-beijing.volces.com/api/v3")
		model = getEnv("ARK_MODEL", "doubao-seed-1-6-250615")
	}

	// 构建完整的配置对象
	config := &Config{
		Server: ServerConfig{
			Port: getEnv("PORT", "8080"),    // 默认监听 8080 端口
			Host: getEnv("HOST", "0.0.0.0"), // 默认监听所有网络接口
		},
		LLM: LLMConfig{
			Provider: provider,
			APIKey:   apiKey,
			BaseURL:  baseURL,
			Model:    model,
		},
	}

	return config
}

// getEnv 获取字符串类型的环境变量
// 如果环境变量不存在或为空，返回提供的默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvInt 获取整数类型的环境变量
// 如果环境变量不存在、为空或无法解析为整数，返回默认值
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// getEnvBool 获取布尔类型的环境变量
// 支持的布尔值格式：true, false, 1, 0, t, f, T, F
// 如果环境变量不存在、为空或无法解析为布尔值，返回默认值
func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}
