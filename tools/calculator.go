package tools

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"strconv"
	"strings"
)

// CalculatorTool 计算器工具
type CalculatorTool struct{}

// Name 工具名称
func (c *CalculatorTool) Name() string {
	return "calculator"
}

// Description 工具描述
func (c *CalculatorTool) Description() string {
	return "执行数学计算，支持基本的算术运算、数学函数等"
}

// Parameters 工具参数定义
func (c *CalculatorTool) Parameters() interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"expression": map[string]interface{}{
				"type":        "string",
				"description": "要计算的数学表达式，如：2+3*4, sqrt(16), sin(30)",
			},
		},
		"required": []string{"expression"},
	}
}

// Execute 执行工具
func (c *CalculatorTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	expression, ok := args["expression"].(string)
	if !ok || expression == "" {
		return "", fmt.Errorf("缺少必需参数: expression")
	}

	// 清理表达式
	expression = strings.TrimSpace(expression)

	// 计算结果
	result, err := c.calculate(expression)
	if err != nil {
		return "", fmt.Errorf("计算错误: %v", err)
	}

	return fmt.Sprintf("🧮 计算结果:\n%s = %v", expression, result), nil
}

// calculate 执行计算
func (c *CalculatorTool) calculate(expression string) (interface{}, error) {
	// 预处理数学函数
	expression = c.preprocessMathFunctions(expression)

	// 尝试解析为简单表达式
	if result, err := c.evaluateSimpleExpression(expression); err == nil {
		return result, nil
	}

	// 如果包含数学函数，使用特殊处理
	if strings.Contains(expression, "math.") {
		return c.evaluateWithMathFunctions(expression)
	}

	return nil, fmt.Errorf("不支持的表达式: %s", expression)
}

// preprocessMathFunctions 预处理数学函数
func (c *CalculatorTool) preprocessMathFunctions(expr string) string {
	// 替换常见数学函数
	replacements := map[string]string{
		"sqrt":  "math.Sqrt",
		"sin":   "math.Sin",
		"cos":   "math.Cos",
		"tan":   "math.Tan",
		"log":   "math.Log",
		"log10": "math.Log10",
		"exp":   "math.Exp",
		"abs":   "math.Abs",
		"pow":   "math.Pow",
		"pi":    "math.Pi",
		"e":     "math.E",
	}

	for old, new := range replacements {
		expr = strings.ReplaceAll(expr, old+"(", new+"(")
		expr = strings.ReplaceAll(expr, old, new)
	}

	return expr
}

// evaluateSimpleExpression 计算简单表达式
func (c *CalculatorTool) evaluateSimpleExpression(expr string) (float64, error) {
	// 移除空格
	expr = strings.ReplaceAll(expr, " ", "")

	// 尝试解析为 AST
	node, err := parser.ParseExpr(expr)
	if err != nil {
		return 0, err
	}

	return c.evalNode(node)
}

// evalNode 递归计算 AST 节点
func (c *CalculatorTool) evalNode(node ast.Node) (float64, error) {
	switch n := node.(type) {
	case *ast.BasicLit:
		if n.Kind == token.INT || n.Kind == token.FLOAT {
			return strconv.ParseFloat(n.Value, 64)
		}
		return 0, fmt.Errorf("不支持的字面量类型: %s", n.Value)

	case *ast.BinaryExpr:
		left, err := c.evalNode(n.X)
		if err != nil {
			return 0, err
		}
		right, err := c.evalNode(n.Y)
		if err != nil {
			return 0, err
		}

		switch n.Op {
		case token.ADD:
			return left + right, nil
		case token.SUB:
			return left - right, nil
		case token.MUL:
			return left * right, nil
		case token.QUO:
			if right == 0 {
				return 0, fmt.Errorf("除零错误")
			}
			return left / right, nil
		default:
			return 0, fmt.Errorf("不支持的运算符: %s", n.Op)
		}

	case *ast.UnaryExpr:
		operand, err := c.evalNode(n.X)
		if err != nil {
			return 0, err
		}

		switch n.Op {
		case token.SUB:
			return -operand, nil
		case token.ADD:
			return operand, nil
		default:
			return 0, fmt.Errorf("不支持的一元运算符: %s", n.Op)
		}

	case *ast.ParenExpr:
		return c.evalNode(n.X)

	default:
		return 0, fmt.Errorf("不支持的表达式类型")
	}
}

// evaluateWithMathFunctions 计算包含数学函数的表达式
func (c *CalculatorTool) evaluateWithMathFunctions(expr string) (float64, error) {
	// 这里简化处理，实际应用中可以使用更复杂的表达式解析器

	// 处理常见的数学函数调用
	if strings.HasPrefix(expr, "math.Sqrt(") && strings.HasSuffix(expr, ")") {
		inner := expr[10 : len(expr)-1]
		val, err := c.evaluateSimpleExpression(inner)
		if err != nil {
			return 0, err
		}
		return math.Sqrt(val), nil
	}

	if strings.HasPrefix(expr, "math.Sin(") && strings.HasSuffix(expr, ")") {
		inner := expr[9 : len(expr)-1]
		val, err := c.evaluateSimpleExpression(inner)
		if err != nil {
			return 0, err
		}
		// 转换为弧度
		return math.Sin(val * math.Pi / 180), nil
	}

	if strings.HasPrefix(expr, "math.Cos(") && strings.HasSuffix(expr, ")") {
		inner := expr[9 : len(expr)-1]
		val, err := c.evaluateSimpleExpression(inner)
		if err != nil {
			return 0, err
		}
		// 转换为弧度
		return math.Cos(val * math.Pi / 180), nil
	}

	if expr == "math.Pi" {
		return math.Pi, nil
	}

	if expr == "math.E" {
		return math.E, nil
	}

	return 0, fmt.Errorf("不支持的数学函数: %s", expr)
}
