#!/bin/bash

# Simple Coze Studio 前端启动脚本

echo "🚀 启动 Simple Coze Studio 前端..."

# 检查是否有可用的 HTTP 服务器
PYTHON_AVAILABLE=false
NODE_AVAILABLE=false
PHP_AVAILABLE=false

if command -v python3 &> /dev/null; then
    PYTHON_AVAILABLE=true
    echo "✅ 检测到 Python3"
elif command -v python &> /dev/null; then
    PYTHON_AVAILABLE=true
    echo "✅ 检测到 Python"
fi

if command -v node &> /dev/null; then
    NODE_AVAILABLE=true
    echo "✅ 检测到 Node.js"
fi

if command -v php &> /dev/null; then
    PHP_AVAILABLE=true
    echo "✅ 检测到 PHP"
fi

# 选择合适的服务器
PORT=${PORT:-3000}  # 前端使用不同的端口避免冲突

echo "📁 前端文件目录: web/"
echo "📍 前端地址: http://localhost:$PORT"
echo "🔗 后端地址: http://localhost:8080 (请在 GoLand 中启动)"
echo ""
echo "📚 API 文档: docs/API.md"
echo "🏗️ 架构文档: docs/ARCHITECTURE.md" 
echo "📖 学习教程: docs/TUTORIAL.md"
echo "🤖 豆包集成: docs/DOUBAO.md"
echo ""
echo "⚠️  注意: 请确保后端服务在 GoLand 中运行在 http://localhost:8080"
echo "按 Ctrl+C 停止前端服务"
echo "----------------------------------------"

# 启动前端服务器
if $PYTHON_AVAILABLE; then
    echo "🌐 使用 Python 启动前端服务器..."
    cd web
    if command -v python3 &> /dev/null; then
        python3 -m http.server $PORT
    else
        python -m SimpleHTTPServer $PORT
    fi
elif $NODE_AVAILABLE; then
    echo "🌐 使用 Node.js 启动前端服务器..."
    cd web
    npx http-server -p $PORT -c-1
elif $PHP_AVAILABLE; then
    echo "🌐 使用 PHP 启动前端服务器..."
    cd web
    php -S localhost:$PORT
else
    echo "❌ 错误: 未找到可用的 HTTP 服务器"
    echo "   请安装以下任一工具:"
    echo "   - Python 3: https://www.python.org/downloads/"
    echo "   - Node.js: https://nodejs.org/"
    echo "   - PHP: https://www.php.net/"
    echo ""
    echo "   或者直接用浏览器打开 web/index.html 文件"
    exit 1
fi
