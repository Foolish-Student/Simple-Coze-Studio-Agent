// Package tools 实现了 AI Agent 的工具系统
// 提供了一个可扩展的工具框架，支持动态注册和调用各种工具
package tools

import (
	"context"
	"fmt"
)

// ToolDefinition 工具定义结构
// 描述了工具的基本信息，用于 LLM 理解工具的功能和参数
type ToolDefinition struct {
	Name        string      `json:"name"`        // 工具名称，必须唯一
	Description string      `json:"description"` // 工具功能描述，帮助 LLM 理解何时使用
	Parameters  interface{} `json:"parameters"`  // 工具参数定义（JSON Schema 格式）
}

// Tool 工具接口定义
// 所有工具都必须实现这个接口，确保一致的调用方式
type Tool interface {
	Name() string                                                             // 返回工具名称
	Description() string                                                      // 返回工具描述
	Parameters() interface{}                                                  // 返回参数定义（JSON Schema）
	Execute(ctx context.Context, args map[string]interface{}) (string, error) // 执行工具逻辑
}

// ToolBox 工具箱结构
// 管理所有注册的工具，提供统一的访问和执行接口
type ToolBox struct {
	tools map[string]Tool // 工具注册表，以工具名称为键
}

// NewToolBox 创建一个新的工具箱实例
// 自动注册所有内置工具，返回可用的工具箱
func NewToolBox() *ToolBox {
	toolBox := &ToolBox{
		tools: make(map[string]Tool), // 初始化工具注册表
	}

	// 注册所有内置工具
	// 这些是系统预定义的工具，涵盖了常见的使用场景
	toolBox.RegisterTool(&WeatherTool{})    // 天气查询工具
	toolBox.RegisterTool(&CalculatorTool{}) // 数学计算工具
	toolBox.RegisterTool(&SearchTool{})     // 信息搜索工具
	toolBox.RegisterTool(&FileTool{})       // 文件操作工具

	return toolBox
}

// RegisterTool 注册一个新工具到工具箱
// 如果工具名称已存在，会覆盖原有工具
func (tb *ToolBox) RegisterTool(tool Tool) {
	tb.tools[tool.Name()] = tool // 以工具名称为键存储工具实例
}

// GetTool 根据名称获取工具实例
// 如果工具不存在，返回 nil
func (tb *ToolBox) GetTool(name string) Tool {
	return tb.tools[name] // 从注册表中查找工具
}

// GetToolDefinition 获取工具的定义信息
// 返回工具的元数据，用于向 LLM 描述工具功能
func (tb *ToolBox) GetToolDefinition(name string) *ToolDefinition {
	tool := tb.GetTool(name) // 先获取工具实例
	if tool == nil {
		return nil // 工具不存在
	}

	// 构建工具定义
	return &ToolDefinition{
		Name:        tool.Name(),        // 工具名称
		Description: tool.Description(), // 工具描述
		Parameters:  tool.Parameters(),  // 参数定义
	}
}

// ExecuteTool 执行指定的工具
// 参数:
//   - ctx: 上下文，用于控制超时和取消
//   - name: 工具名称
//   - args: 工具参数（键值对形式）
//
// 返回: 工具执行结果和可能的错误
func (tb *ToolBox) ExecuteTool(ctx context.Context, name string, args map[string]interface{}) (string, error) {
	tool := tb.GetTool(name) // 获取工具实例
	if tool == nil {
		return "", fmt.Errorf("工具 '%s' 不存在", name)
	}

	// 调用工具的执行方法
	return tool.Execute(ctx, args)
}

// ListTools 列出所有已注册工具的名称
// 返回工具名称列表，用于展示可用工具
func (tb *ToolBox) ListTools() []string {
	var names []string
	for name := range tb.tools {
		names = append(names, name) // 收集所有工具名称
	}
	return names
}
