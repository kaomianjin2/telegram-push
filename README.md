# TG PUSH - Web UI

基于 React + Go 的 Telegram 消息推送 Web 控制台。

## 功能特性

- **纯黑白极简设计** - Linear/Vercel 风格暗色主题
- **多类型推送** - 图片 / 视频 / 音乐 / 文本
- **拖拽上传** - 支持点击或拖拽文件到上传区域
- **文案编辑** - Markdown 支持的标题输入框
- **实时状态** - Bot Token 连接状态检测
- **单二进制部署** - 前端嵌入 Go 服务，一套程序搞定

## 技术栈

| 层 | 技术 |
|---|---|
| 前端 | React 18 + TypeScript + Vite |
| 样式 | Tailwind CSS + shadcn/ui 组件库 |
| 图标 | Lucide React |
| 后端 | Go 1.21 + Standard Library |
| 推送 | go-telegram-bot-api/v5 |

## 项目结构

```
ui-feat/
├── src/                    # Telegram SDK 源码目录
│   ├── App.tsx            # 主应用组件 (移动到新位置)
│   └── telegram.go        # Telegram Bot SDK 封装
│   └── telegram_test.go   # 单元测试
├── frontend/               # 前端源代码
│   ├── src/               # React 源码
│   ├── package.json       # NPM 依赖
│   ├── vite.config.ts     # Vite 配置
│   └── ...
├── dist/                   # 构建输出 (运行 build 后生成)
├── server.go              # Go HTTP 服务器
├── go.mod                 # Go 依赖
├── .env.example           # 环境变量模板
└── README.md              # 本文档
```

## 快速开始

### 1. 配置环境变量

```bash
cp .env.example .env
# 编辑 .env 填入你的 Bot Token 和 Chat ID
```

获取方式：
- **Bot Token**: [@BotFather](https://t.me/botfather)
- **Chat ID**: [@userinfobot](https://t.me/userinfobot)

### 2. 构建前端

```bash
cd frontend
npm install
npm run build
# 输出会生成到 ../dist/ 目录
```

### 3. 启动服务

```bash
cd ..
go mod tidy
go run server.go
```

### 4. 访问应用

浏览器打开：http://localhost:8080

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

## 构建生产版本

### 前端

```bash
cd frontend
npm run build
```

### Go 服务

```bash
go build -o tg-push server.go
./tg-push
```

## License

MIT