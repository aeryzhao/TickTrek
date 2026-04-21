#!/bin/bash

# TickTrek 开发环境启动脚本
# 同时启动 Go 后端服务和 Vue 前端开发服务器

echo "🚀 启动 TickTrek 开发环境..."

# 检查是否安装了必要的工具
check_command() {
    if ! command -v $1 &> /dev/null; then
        echo "❌ 错误: 未找到 $1，请先安装 $1"
        exit 1
    fi
}

# 检查 Node.js 和 Go 是否安装
check_command "node"
check_command "npm"
check_command "go"

# 获取脚本所在目录
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" &> /dev/null && pwd )"
cd "$SCRIPT_DIR"

# 函数：启动后端服务
start_backend() {
    echo "🔧 启动 Go 后端服务..."
    cd server

    # 检查并安装 Go 依赖
    if [ ! -d "vendor" ] && [ -f "go.mod" ]; then
        echo "📦 安装 Go 依赖..."
        go mod tidy
    fi

    # 启动后端服务（端口 8080）
    go run main.go &
    BACKEND_PID=$!
    echo "✅ 后端服务已启动 (PID: $BACKEND_PID, 端口: 8080)"
    cd ..
}

# 函数：启动前端服务
start_frontend() {
    echo "🎨 启动 Vue 前端开发服务器..."

    cd web

    # 检查并安装 npm 依赖
    if [ ! -d "node_modules" ]; then
        echo "📦 安装 npm 依赖..."
        npm install
    fi

    # 启动前端开发服务器（端口 5173）
    npm run dev &
    FRONTEND_PID=$!
    echo "✅ 前端开发服务器已启动 (PID: $FRONTEND_PID, 端口: 5174)"
    cd ..
}

# 函数：清理进程
cleanup() {
    echo "🛑 停止所有服务..."
    
    if [ ! -z "$BACKEND_PID" ]; then
        kill $BACKEND_PID 2>/dev/null
        echo "✅ 后端服务已停止"
    fi
    
    if [ ! -z "$FRONTEND_PID" ]; then
        kill $FRONTEND_PID 2>/dev/null
        echo "✅ 前端服务已停止"
    fi
    
    exit 0
}

# 设置信号处理
trap cleanup SIGINT SIGTERM

# 启动服务
start_backend
sleep 2  # 给后端服务一点启动时间

start_frontend
sleep 3  # 给前端服务一点启动时间

echo ""
echo "🎉 TickTrek 开发环境启动完成！"
echo "📱 前端地址: http://localhost:5174"
echo "🔗 后端 API: http://localhost:8080/api"
echo ""
echo "按 Ctrl+C 停止所有服务"

# 等待用户中断
wait
