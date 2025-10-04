package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// FileTool 文件操作工具
type FileTool struct{}

// Name 工具名称
func (f *FileTool) Name() string {
	return "file"
}

// Description 工具描述
func (f *FileTool) Description() string {
	return "文件操作工具，支持读取、写入、列出文件等操作"
}

// Parameters 工具参数定义
func (f *FileTool) Parameters() interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"action": map[string]interface{}{
				"type":        "string",
				"description": "操作类型：read(读取)、write(写入)、list(列出目录)",
				"enum":        []string{"read", "write", "list"},
			},
			"path": map[string]interface{}{
				"type":        "string",
				"description": "文件或目录路径",
			},
			"content": map[string]interface{}{
				"type":        "string",
				"description": "写入的内容（仅在 action=write 时需要）",
			},
		},
		"required": []string{"action", "path"},
	}
}

// Execute 执行工具
func (f *FileTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	action, ok := args["action"].(string)
	if !ok || action == "" {
		return "", fmt.Errorf("缺少必需参数: action")
	}

	path, ok := args["path"].(string)
	if !ok || path == "" {
		return "", fmt.Errorf("缺少必需参数: path")
	}

	// 安全检查：限制访问范围
	if !f.isPathSafe(path) {
		return "", fmt.Errorf("路径不安全，拒绝访问: %s", path)
	}

	switch action {
	case "read":
		return f.readFile(path)
	case "write":
		content, _ := args["content"].(string)
		return f.writeFile(path, content)
	case "list":
		return f.listDirectory(path)
	default:
		return "", fmt.Errorf("不支持的操作: %s", action)
	}
}

// isPathSafe 检查路径是否安全
func (f *FileTool) isPathSafe(path string) bool {
	// 禁止访问系统敏感目录
	forbiddenPaths := []string{
		"/etc",
		"/sys",
		"/proc",
		"/dev",
		"/root",
		"/boot",
		"C:\\Windows",
		"C:\\System32",
	}

	absPath, _ := filepath.Abs(path)

	for _, forbidden := range forbiddenPaths {
		if strings.HasPrefix(absPath, forbidden) {
			return false
		}
	}

	// 禁止包含 .. 的路径（防止目录遍历攻击）
	if strings.Contains(path, "..") {
		return false
	}

	return true
}

// readFile 读取文件
func (f *FileTool) readFile(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("读取文件失败: %v", err)
	}

	// 限制文件大小（最大 1MB）
	if len(content) > 1024*1024 {
		return "", fmt.Errorf("文件过大，超过 1MB 限制")
	}

	result := fmt.Sprintf("📄 文件内容 (%s):\n\n%s", path, string(content))
	return result, nil
}

// writeFile 写入文件
func (f *FileTool) writeFile(path, content string) (string, error) {
	// 确保目录存在
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("创建目录失败: %v", err)
	}

	// 写入文件
	err := os.WriteFile(path, []byte(content), 0644)
	if err != nil {
		return "", fmt.Errorf("写入文件失败: %v", err)
	}

	result := fmt.Sprintf("✅ 文件写入成功: %s\n写入内容长度: %d 字符", path, len(content))
	return result, nil
}

// listDirectory 列出目录内容
func (f *FileTool) listDirectory(path string) (string, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return "", fmt.Errorf("读取目录失败: %v", err)
	}

	var result strings.Builder
	result.WriteString(fmt.Sprintf("📁 目录内容 (%s):\n\n", path))

	if len(entries) == 0 {
		result.WriteString("目录为空")
		return result.String(), nil
	}

	// 分别列出目录和文件
	var dirs, files []os.DirEntry
	for _, entry := range entries {
		if entry.IsDir() {
			dirs = append(dirs, entry)
		} else {
			files = append(files, entry)
		}
	}

	// 列出目录
	if len(dirs) > 0 {
		result.WriteString("📂 目录:\n")
		for _, dir := range dirs {
			result.WriteString(fmt.Sprintf("  %s/\n", dir.Name()))
		}
		result.WriteString("\n")
	}

	// 列出文件
	if len(files) > 0 {
		result.WriteString("📄 文件:\n")
		for _, file := range files {
			info, err := file.Info()
			if err != nil {
				result.WriteString(fmt.Sprintf("  %s (获取信息失败)\n", file.Name()))
				continue
			}

			size := f.formatFileSize(info.Size())
			result.WriteString(fmt.Sprintf("  %s (%s)\n", file.Name(), size))
		}
	}

	result.WriteString(fmt.Sprintf("\n共 %d 个项目 (%d 个目录, %d 个文件)", len(entries), len(dirs), len(files)))

	return result.String(), nil
}

// formatFileSize 格式化文件大小
func (f *FileTool) formatFileSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}

	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}

	units := []string{"KB", "MB", "GB", "TB"}
	return fmt.Sprintf("%.1f %s", float64(size)/float64(div), units[exp])
}
