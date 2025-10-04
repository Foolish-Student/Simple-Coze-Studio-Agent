package handlers

import (
	"net/http"
	"simple-coze-studio/tools"

	"github.com/gin-gonic/gin"
)

// ToolHandler 工具处理器
type ToolHandler struct {
	toolBox *tools.ToolBox
}

// NewToolHandler 创建工具处理器
func NewToolHandler(toolBox *tools.ToolBox) *ToolHandler {
	return &ToolHandler{
		toolBox: toolBox,
	}
}

// ListTools 获取工具列表
func (h *ToolHandler) ListTools(c *gin.Context) {
	toolNames := h.toolBox.ListTools()

	var toolList []gin.H
	for _, name := range toolNames {
		toolDef := h.toolBox.GetToolDefinition(name)
		if toolDef != nil {
			toolList = append(toolList, gin.H{
				"name":        toolDef.Name,
				"description": toolDef.Description,
				"parameters":  toolDef.Parameters,
			})
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    toolList,
		"count":   len(toolList),
	})
}

// GetTool 获取工具详情
func (h *ToolHandler) GetTool(c *gin.Context) {
	toolName := c.Param("name")
	if toolName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "工具名称不能为空",
		})
		return
	}

	toolDef := h.toolBox.GetToolDefinition(toolName)
	if toolDef == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "工具不存在: " + toolName,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"name":        toolDef.Name,
			"description": toolDef.Description,
			"parameters":  toolDef.Parameters,
		},
	})
}

// ExecuteToolRequest 执行工具请求
type ExecuteToolRequest struct {
	Arguments map[string]interface{} `json:"arguments"`
}

// ExecuteTool 执行工具
func (h *ToolHandler) ExecuteTool(c *gin.Context) {
	toolName := c.Param("name")
	if toolName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "工具名称不能为空",
		})
		return
	}

	var req ExecuteToolRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数错误: " + err.Error(),
		})
		return
	}

	result, err := h.toolBox.ExecuteTool(c.Request.Context(), toolName, req.Arguments)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "工具执行失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"tool":   toolName,
			"result": result,
		},
	})
}
