#!/bin/bash

echo "Building Telegram Push Server..."

# 构建前端
echo "Building frontend..."
cd frontend
npm run build
cd ..

# 构建后端
echo "Building backend..."
go build -o tg-push-server server.go telegram.go db.go models.go music.go video.go picture.go

echo "Build complete! Binary: tg-push-server"
echo ""
echo "Usage:"
echo "  Production mode: ./tg-push-server"
echo "  Development mode: DEV_MODE=true ./tg-push-server"