# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## 项目概述

这是一个基于 Go 语言的 Telegram Bot 消息推送服务，支持发送文本、图片、视频、音频以及它们的混合内容。

## 架构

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

### 依赖

- `github.com/go-telegram-bot-api/telegram-bot-api/v5 v5.5.1` - Telegram Bot API 客户端

## 命令

### 运行测试

```bash
go test -v ./...
```

### 运行单文件测试

```bash
go test -v -run TestPush ./telegram_test.go
```

### 运行指定测试

```bash
go test -v -run Test.你的名字的方法. ./...
```

## 代码结构

- `telegram.go` - 主实现文件，包含 Bot 结构和所有发送方法
- `telegram_test.go` - 单元测试文件
- `.golangci.yml` - Go 代码检查配置
- `.gitlab-ci.yml` - GitLab CI/CD 配置

## 关键实现细节

### Bot 结构体初始化
```go
bot, err := NewBot(token string, chatID int64)
```
- `token`: Telegram Bot Token
- `chatID`: 接收消息的目标聊天 ID

### 发送方法
所有发送方法都返回 `error`，调用方需要处理错误。

消息类型：
- 纯文本：使用 `tgbotapi.NewMessage`
- 图片/视频/音频：使用对应的 `NewPhoto/NewVideo/NewAudio`（FileBytes）
- 混合内容：使用 `NewInputMediaPhoto/NewInputMediaVideo/NewInputMediaAudio` 构建媒体组

## 用户偏好

- **语言**：使用简体中文交流
- **代码风格**：2 个空格缩进，单引号字符串
- **输出**：直接给结论，避免套话
- **规划流程**：先规划后执行，待确认后再动手
