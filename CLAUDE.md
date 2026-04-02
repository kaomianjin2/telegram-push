# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## 项目概述

这是一个基于 Go 语言的 Telegram Bot 消息推送服务，支持发送文本、图片、视频、音频以及它们的混合内容。采用 React + TypeScript 前端配合 Go 后端，实现了单二进制部署模式。

## 架构说明

### 核心模块

```
telegram.go - 核心推送功能实现
├── Bot 结构体：封装 Telegram Bot API 连接和聊天 ID
│   ├── botAPI: *tgbotapi.BotAPI
│   └── chatID: 目标聊天 ID
├── NewBot: 初始化机器人 API，返回 Bot 实例
├── SendText: 发送文本消息（支持 emoji）
├── SendImage: 发送图片
├── SendVideo: 发送视频
├── SendAudio: 发送音频
├── SendImageAndText: 发送图片和文本（媒体组）
├── SendVideoAndText: 发送视频和文本（媒体组）
├── SendAudioAndText: 发送音频和文本（媒体组）
└── send/sendMediaGroup: 内部发送方法
```

```
server.go - Go HTTP 服务器
├── main(): 启动 HTTP 服务并注册路由
├── serveStaticFile(): 提供前端静态资源
├── handlePush(): 处理推送请求的 API 接口
└── init(): 初始化 Bot 实例
```

### 项目结构

```
ui-feat/
├── server.go              # Go HTTP 服务器主入口
├── telegram.go            # Telegram Bot SDK 实现
├── frontend/              # React 前端源码目录
│   ├── src/               # React 组件源码
│   ├── package.json       # NPM 依赖
│   └── vite.config.ts     # Vite 构建配置
├── embed/                 # 嵌入的前端构建产物
├── dist/                  # 前端构建输出目录（开发时使用）
├── .env.example           # 环境变量模板
└── README.md              # 项目文档
```

## 技术栈

- **前端**: React 18 + TypeScript + Vite + Tailwind CSS + Lucide React
- **后端**: Go 1.21 + 标准库
- **推送 SDK**: go-telegram-bot-api/v5
- **部署**: 单二进制文件，前端资源嵌入 Go 服务

## 核心功能

### 1. 文件推送能力
- 支持图片、视频、音频文件单独推送
- 支持文件与文本混合推送（使用媒体组功能）
- 支持文本内容直接推送

### 2. 前端界面特点
- 纯黑白极简设计风格
- 支持拖拽上传和点击上传
- 文件上传后显示预览（图片/视频缩略图）
- 支持 Markdown 格式的标题输入

### 3. 后端架构
- 通过 Go embed 将前端构建产物嵌入二进制
- 单一服务同时提供静态文件和 API 接口
- 支持环境变量配置（TG_BOT_TOKEN、TG_CHAT_ID）

## 开发命令

### 运行测试
```bash
go test -v ./...
```

### 运行单文件测试
```bash
go test -v -run TestPush ./telegram_test.go
```

### 构建项目
```bash
# 构建前端
cd frontend && npm run build

# 构建后端（生成单二进制）
go build -o tg-push-server server.go telegram.go

# 运行服务
./tg-push-server
```

### 环境配置
```bash
# 复制环境变量模板
cp .env.example .env

# 编辑 .env 填入你的 Bot Token 和 Chat ID
# 获取方式：
# - Bot Token: @BotFather
# - Chat ID: @userinfobot
```

## API 接口

### POST `/api/push`

推送文件到 Telegram。

**请求体**: `multipart/form-data`

| 字段 | 类型 | 说明 |
|---|---|---|
| `files` | File[] | 要推送的文件（可选） |
| `caption` | string | 标题/说明文字（可选） |
| `type` | string | 媒体类型：`image`/`video`/`audio`/`text` |

**响应**: JSON

```json
{
  "success": true,
  "message": "Push successful"
}
```