package tools

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"time"
)

// SearchTool 搜索工具
type SearchTool struct{}

// Name 工具名称
func (s *SearchTool) Name() string {
	return "search"
}

// Description 工具描述
func (s *SearchTool) Description() string {
	return "在互联网上搜索信息，返回相关的搜索结果"
}

// Parameters 工具参数定义
func (s *SearchTool) Parameters() interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"query": map[string]interface{}{
				"type":        "string",
				"description": "搜索关键词或问题",
			},
			"limit": map[string]interface{}{
				"type":        "integer",
				"description": "返回结果数量限制，默认为5",
				"minimum":     1,
				"maximum":     10,
			},
		},
		"required": []string{"query"},
	}
}

// Execute 执行工具
func (s *SearchTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	query, ok := args["query"].(string)
	if !ok || query == "" {
		return "", fmt.Errorf("缺少必需参数: query")
	}

	limit := 5
	if l, ok := args["limit"].(float64); ok {
		limit = int(l)
	}

	// 模拟搜索结果（实际应用中应该调用真实的搜索 API）
	results := s.generateMockSearchResults(query, limit)

	var output strings.Builder
	output.WriteString(fmt.Sprintf("🔍 搜索结果 (关键词: %s)\n\n", query))

	for i, result := range results {
		output.WriteString(fmt.Sprintf("%d. **%s**\n", i+1, result.Title))
		output.WriteString(fmt.Sprintf("   %s\n", result.URL))
		output.WriteString(fmt.Sprintf("   %s\n\n", result.Summary))
	}

	output.WriteString(fmt.Sprintf("共找到 %d 个相关结果", len(results)))

	return output.String(), nil
}

// SearchResult 搜索结果结构
type SearchResult struct {
	Title   string
	URL     string
	Summary string
}

// generateMockSearchResults 生成模拟搜索结果
func (s *SearchTool) generateMockSearchResults(query string, limit int) []SearchResult {
	rand.Seed(time.Now().UnixNano())

	// 根据查询关键词生成相关的模拟结果
	var results []SearchResult

	if strings.Contains(strings.ToLower(query), "天气") {
		results = []SearchResult{
			{
				Title:   "中国天气网 - 权威天气预报",
				URL:     "https://www.weather.com.cn",
				Summary: "提供全国各地详细的天气预报信息，包括实时天气、未来7天预报等",
			},
			{
				Title:   "天气预报查询方法大全",
				URL:     "https://example.com/weather-guide",
				Summary: "介绍各种查询天气预报的方法和技巧，帮助用户获取准确的天气信息",
			},
		}
	} else if strings.Contains(strings.ToLower(query), "编程") || strings.Contains(strings.ToLower(query), "代码") {
		results = []SearchResult{
			{
				Title:   "GitHub - 全球最大的代码托管平台",
				URL:     "https://github.com",
				Summary: "GitHub是全球最大的代码托管平台，提供Git版本控制和协作功能",
			},
			{
				Title:   "编程语言学习指南",
				URL:     "https://example.com/programming-guide",
				Summary: "全面的编程语言学习资源，包括Python、Java、JavaScript等主流语言",
			},
			{
				Title:   "Stack Overflow - 程序员问答社区",
				URL:     "https://stackoverflow.com",
				Summary: "全球最大的程序员问答社区，解决各种编程问题",
			},
		}
	} else {
		// 通用搜索结果
		results = []SearchResult{
			{
				Title:   fmt.Sprintf("关于 '%s' 的详细介绍", query),
				URL:     "https://example.com/article1",
				Summary: fmt.Sprintf("这是一篇关于 %s 的详细介绍文章，涵盖了基本概念和实际应用", query),
			},
			{
				Title:   fmt.Sprintf("%s 最佳实践指南", query),
				URL:     "https://example.com/best-practices",
				Summary: fmt.Sprintf("分享 %s 领域的最佳实践和经验总结", query),
			},
			{
				Title:   fmt.Sprintf("%s 相关工具推荐", query),
				URL:     "https://example.com/tools",
				Summary: fmt.Sprintf("推荐一些与 %s 相关的实用工具和资源", query),
			},
			{
				Title:   fmt.Sprintf("%s 常见问题解答", query),
				URL:     "https://example.com/faq",
				Summary: fmt.Sprintf("整理了 %s 相关的常见问题和解答", query),
			},
			{
				Title:   fmt.Sprintf("%s 学习资源汇总", query),
				URL:     "https://example.com/resources",
				Summary: fmt.Sprintf("汇总了学习 %s 的各种资源，包括教程、文档等", query),
			},
		}
	}

	// 随机打乱结果顺序
	for i := range results {
		j := rand.Intn(i + 1)
		results[i], results[j] = results[j], results[i]
	}

	// 限制结果数量
	if len(results) > limit {
		results = results[:limit]
	}

	return results
}
