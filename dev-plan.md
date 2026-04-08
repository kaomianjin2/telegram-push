# 开发计划文档

## 项目概述

本项目是在现有 Telegram 推送服务基础上，增加三个新功能模块：
1. **音乐搜索功能** - 从真实音乐平台搜索和下载音乐
2. **AI图像生成功能** - 通过参数配置生成AI图片
3. **视频源管理功能** - 抓取Bilibili、抖音、小红书视频内容并推送

---

## 一、音乐搜索功能

### 1.1 技术方案

**前端技术栈**：
- React + TypeScript
- Tailwind CSS
- Lucide React icons

**后端技术栈**：
- Go 1.21+
- 真实音乐平台API集成（使用环境变量配置API密钥）
- 支持平台：暂定为网易云音乐/酷狗音乐（需用户后续提供API）

**UI设计方案**：

```tsx
音乐搜索界面结构：
┌─────────────────────────────────┐
│  音乐搜索                        │  ← 标签页
├─────────────────────────────────┤
│  🔍 搜索框                       │
│  [请输入歌曲名称或歌手]           │
│  [搜索按钮]                      │
├─────────────────────────────────┤
│  搜索结果 (最多10条)              │
├─────────────────────────────────┤
│  ┌───┐  歌曲名 - 歌手            │
│  │封面│  ⏱️ 时长  🎵 试听  ⬇️ 下载  │
│  └───┘                          │
│                                  │
│  ┌───┐  歌曲名 - 歌手            │
│  │封面│  ⏱️ 时长  🎵 试听  ⬇️ 下载  │
│  └───┘                          │
└─────────────────────────────────┘
```

### 1.2 API接口设计

**后端新增接口**：

```go
// POST /api/music/search
// 搜索音乐
{
  "query": "稻香"
}
→
{
  "success": true,
  "results": [
    {
      "id": "123",
      "title": "稻香",
      "artist": "周杰伦",
      "duration": "3:45",
      "url": "https://music.example.com/123.mp3",
      "cover_url": "https://img.example.com/123.jpg",
      "platform": "netease"
    }
  ]
}

// POST /api/music/play
// 播放/下载音乐
{
  "music_id": "123",
  "action": "play" // or "download"
}
→
{
  "success": true,
  "file_url": "https://cdn.example.com/123.mp3"
}
```

### 1.3 文件结构

```
music/
├── music.go           # 音乐搜索核心逻辑
├── netease.go         # 网易云音乐API集成
├── kugou.go           # 酷狗音乐API集成
└── handler.go         # HTTP路由处理

frontend/src/
├── components/
│   └── MusicSearch.tsx    # 音乐搜索组件
└── App.tsx           # 添加音乐搜索标签页
```

### 1.4 环境变量

```env
# 音乐平台API配置
MUSIC_NETEASE_API_KEY=
MUSIC_KUGOU_API_KEY=
MUSIC_DEFAULT_PLATFORM=netease
```

---

## 二、AI图像生成功能

### 2.1 技术方案

**前端技术栈**：
- React + TypeScript
- Tailwind CSS
- 拖拽选择器组件（可选）

**后端技术栈**：
- Go 1.21+
- 集成第三方AI服务（Midjourney/DALL-E/文心一言等）
- 使用环境变量配置API密钥

**UI设计方案**：

```tsx
AI图像生成界面结构：
┌─────────────────────────────────┐
│  AI绘图                          │  ← 标签页
├─────────────────────────────────┤
│  提示词 (必填)                   │
│  ┌───────────────────────────┐  │
│  │ 一只可爱的猫咪坐在窗台上   │  │
│  │  阳光洒进来，温暖的氛围    │  │
│  └───────────────────────────┘  │
│                                  │
│  基础参数                        │
│  ● 图像尺寸                      │
│    ○ 512x512  ○ 1024x1024 (默认) │
│    ○ 1024x768  ○ 768x1024        │
│                                  │
│  ● 风格                          │
│    ○ 写实  ○ 动漫  ○ 抽象       │
│    ○ 生动  ○ 自然 (默认)         │
│                                  │
│  ● 质量                          │
│    ○ 标准  ○ 高清 (默认)         │
│                                  │
│  高级参数                        │
│  ● 随机种子: [42]                │
│  ● 生成数量: [1] 张              │
│                                  │
│  [🔄 随机种子]  [✨ 生成图片]     │
├─────────────────────────────────┤
│  生成结果 (网格布局)             │
│  ┌────┐ ┌────┐ ┌────┐          │
│  │图片1│ │图片2│ │图片3│         │
│  │下载│ │下载│ │下载│            │
│  └────┘ └────┘ └────┘          │
│                                  │
│  推送至 Telegram  [📤]           │
└─────────────────────────────────┘
```

### 2.2 API接口设计

**后端新增接口**：

```go
// POST /api/ai/generate
// 生成AI图片
{
  "prompt": "一只可爱的猫咪坐在窗台上，阳光洒进来，温暖的氛围",
  "size": "1024x1024",
  "style": "natural",
  "quality": "hd",
  "seed": 42,
  "count": 1
}
→
{
  "success": true,
  "images": [
    {
      "id": "img_123",
      "url": "https://cdn.example.com/img_123.png",
      "seed": 42,
      "size": "1024x1024"
    }
  ],
  "cost": 0.01 // 积分/费用
}

// POST /api/ai/push
// 推送AI图片到Telegram
{
  "image_ids": ["img_123", "img_456"],
  "caption": "我的AI作品"
}
→
{
  "success": true,
  "message": "推送成功"
}
```

### 2.3 文件结构

```
ai/
├── ai.go              # AI图像生成核心逻辑
├── midjourney.go      # Midjourney API集成
├── dalle.go           # DALL-E API集成
├── wenxin.go          # 文心一言API集成
└── handler.go         # HTTP路由处理

frontend/src/
├── components/
│   └── AIGenerator.tsx    # AI生成组件
└── App.tsx           # 添加AI绘图标签页
```

### 2.4 环境变量

```env
# AI服务配置
AI_SERVICE=wenxin           # wenxin/dalle/midjourney
AI_WENXIN_API_KEY=
AI_WENXIN_SECRET_KEY=
AI_DALLE_API_KEY=
AI_MIDJOURNEY_WEBHOOK_URL=
```

---

## 三、视频源管理功能

### 3.1 技术方案

**前端技术栈**：
- React + TypeScript
- Tailwind CSS
- 表格组件（可选第三方库如react-table）

**后端技术栈**：
- Go 1.21+
- 三个平台爬虫/SDK集成
- 数据库存储（PostgreSQL）
- 定时任务（cron）

**UI设计方案**：

```tsx
视频源管理界面结构：
┌────────────────────────────────────────────┐
│  视频管理                                   │  ← 标签页
├────────────────────────────────────────────┤
│  平台: [哔哩哔哩 ▼]  关键词: [美食] [🔍]    │
│  状态: [全部 ▼]  分类: [推荐 ▼]            │
├────────────────────────────────────────────┤
│  ┌──────────────────────────────────────┐  │
│  │ 采集任务  [➕ 新建任务]               │  │
│  ├──────────────────────────────────────┤  │
│  │ 任务名    平台    状态    进度        │  │
│  │ 美食推荐  哔哩哔哩 ⏸️ 停止  0/100      │  │
│  │ 旅行视频  抖音    🔄 运行中 23/50      │  │
│  └──────────────────────────────────────┘  │
├────────────────────────────────────────────┤
│  ┌──────────────────────────────────────┐  │
│  │ 视频列表 (网格布局)                   │  │
│  ├──────────────────────────────────────┤  │
│  │ ┌────┐ ┌────┐ ┌────┐ ┌────┐        │  │
│  │ │视频1│ │视频2│ │视频3│ │视频4│       │  │
│  │ │时长│ │时长│ │时长│ │时长│          │  │
│  │ │操作│ │操作│ │操作│ │操作│          │  │
│  │ └────┘ └────┘ └────┘ └────┘        │  │
│  │    📥 下载  📤 推送  🗑️ 删除         │  │
│  └──────────────────────────────────────┘  │
├────────────────────────────────────────────┤
│  页码: [1] [2] [3] ... [10]               │
└────────────────────────────────────────────┘
```

### 3.2 数据库设计

```sql
-- 视频源配置表
CREATE TABLE video_sources (
    id SERIAL PRIMARY KEY,
    platform VARCHAR(20) NOT NULL, -- bilibili/douyin/xiaohongshu
    name VARCHAR(100) NOT NULL,    -- 任务名称
    keyword VARCHAR(200),          -- 搜索关键词
    author_id VARCHAR(100),        -- UP主/博主ID
    category VARCHAR(50),          -- 分类
    status VARCHAR(20) DEFAULT 'active', -- active/paused/stopped
    cron_expr VARCHAR(50),         -- 定时表达式
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 视频内容表
CREATE TABLE videos (
    id SERIAL PRIMARY KEY,
    source_id INTEGER REFERENCES video_sources(id),
    platform VARCHAR(20) NOT NULL,
    title VARCHAR(500) NOT NULL,
    author VARCHAR(100),
    video_url VARCHAR(1000) NOT NULL,
    cover_url VARCHAR(1000),
    duration VARCHAR(20),
    play_count BIGINT DEFAULT 0,
    like_count BIGINT DEFAULT 0,
    download_url VARCHAR(1000),
    status VARCHAR(20) DEFAULT 'pending', -- pending/downloading/downloaded/pushed
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    pushed_at TIMESTAMP
);

-- 采集任务日志表
CREATE TABLE crawl_logs (
    id SERIAL PRIMARY KEY,
    source_id INTEGER REFERENCES video_sources(id),
    status VARCHAR(20), -- success/failed
    message TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### 3.3 API接口设计

**后端新增接口**：

```go
// 视频源管理
POST /api/video/sources       # 创建视频源
GET  /api/video/sources       # 获取视频源列表
PUT  /api/video/sources/:id   # 更新视频源
DELETE /api/video/sources/:id # 删除视频源

// 视频内容管理
GET  /api/video/list          # 获取视频列表
POST /api/video/download      # 下载视频
POST /api/video/push          # 推送视频到Telegram
POST /api/video/crawl         # 手动触发采集

// 请求示例
POST /api/video/sources
{
  "platform": "bilibili",
  "name": "美食推荐",
  "keyword": "美食",
  "category": "美食",
  "cron_expr": "0 */6 * * *"
}

GET /api/video/list?platform=bilibili&status=pending&page=1&limit=20
```

### 3.4 文件结构

```
video/
├── models/                # 数据模型
│   ├── source.go
│   ├── video.go
│   └── log.go
├── crawler/               # 爬虫模块
│   ├── bilibili.go        # 哔哩哔哩爬虫
│   ├── douyin.go          # 抖音爬虫
│   ├── xiaohongshu.go     # 小红书爬虫
│   └── base.go            # 爬虫基类
├── database.go            # 数据库操作
├── scheduler.go           # 定时任务调度
└── handler.go             # HTTP路由处理

frontend/src/
├── components/
│   └── VideoManager.tsx   # 视频管理组件
└── App.tsx                # 添加视频管理标签页
```

### 3.5 环境变量

```env
# 数据库配置
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=
DB_NAME=tg_push

# 爬虫配置
BILIBILI_COOKIE=
DOUYIN_TOKEN=
XIAOHONGSHU_COOKIE=
PROXY_URL=              # 代理服务器（可选）
```

---

## 四、整体架构调整

### 4.1 目录结构调整

```
telegram-push/
├── server.go              # 主入口（新增路由注册）
├── telegram.go            # Telegram Bot核心
├── music/                 # 音乐搜索模块（新增）
│   ├── music.go
│   └── handler.go
├── ai/                    # AI图像生成模块（新增）
│   ├── ai.go
│   └── handler.go
├── video/                 # 视频管理模块（新增）
│   ├── models/
│   ├── crawler/
│   └── handler.go
├── frontend/              # 前端
│   ├── src/
│   │   ├── App.tsx        # 更新：添加三个新标签页
│   │   └── components/    # 新增组件目录
│   │       ├── MusicSearch.tsx
│   │       ├── AIGenerator.tsx
│   │       └── VideoManager.tsx
└── .env.example           # 更新：添加新环境变量
```

### 4.2 前端路由更新

```tsx
// App.tsx 新增标签页
const tabs = [
  { id: 'image', label: '图片', icon: Image },
  { id: 'video', label: '视频', icon: Video },
  { id: 'audio', label: '音频', icon: Music },
  { id: 'text', label: '文本', icon: FileText },
  { id: 'music', label: '音乐搜索', icon: Search },      // 新增
  { id: 'ai', label: 'AI绘图', icon: Sparkles },          // 新增
  { id: 'video-manager', label: '视频管理', icon: Monitor } // 新增
]
```

---

## 五、开发阶段计划

### 阶段一：音乐搜索功能（预计3-5天）

**第1天：前端界面开发**
- [ ] 创建 `frontend/src/components/MusicSearch.tsx`
- [ ] 添加音乐搜索标签页到 `App.tsx`
- [ ] 实现搜索框和结果展示组件
- [ ] 实现播放/下载按钮交互

**第2天：后端接口开发**
- [ ] 创建 `music/handler.go`，实现 `/api/music/search` 接口
- [ ] 创建 `music/music.go`，实现搜索逻辑（使用mock数据）
- [ ] 创建 `music/netease.go`，预留真实API集成接口
- [ ] 在 `server.go` 中注册音乐路由

**第3天：前后端联调**
- [ ] 前端调用后端搜索接口
- [ ] 实现结果渲染和交互
- [ ] 测试搜索、播放、下载功能
- [ ] 优化UI细节和错误处理

**第4-5天：真实API集成（等待用户提供API密钥）**
- [ ] 集成真实音乐平台API
- [ ] 实现音乐下载功能
- [ ] 测试完整流程
- [ ] 性能优化

---

### 阶段二：AI图像生成功能（预计4-6天）

**第1天：前端界面开发**
- [ ] 创建 `frontend/src/components/AIGenerator.tsx`
- [ ] 添加AI绘图标签页到 `App.tsx`
- [ ] 实现提示词输入框
- [ ] 实现参数选择器（尺寸、风格、质量）
- [ ] 实现高级参数（种子、数量）

**第2天：前端结果展示**
- [ ] 实现生成结果网格布局
- [ ] 实现图片预览和下载功能
- [ ] 实现推送至Telegram按钮
- [ ] 添加加载状态和错误提示

**第3天：后端接口开发**
- [ ] 创建 `ai/handler.go`，实现 `/api/ai/generate` 接口
- [ ] 创建 `ai/ai.go`，实现生成逻辑（使用mock数据）
- [ ] 创建 `ai/wenxin.go`，预留文心一言API集成
- [ ] 在 `server.go` 中注册AI路由

**第4天：前后端联调**
- [ ] 前端调用后端生成接口
- [ ] 实现生成进度显示
- [ ] 实现图片展示和操作
- [ ] 测试完整流程

**第5-6天：真实API集成（等待用户提供API密钥）**
- [ ] 集成文心一言/DALL-E API
- [ ] 实现计费/积分逻辑（可选）
- [ ] 测试完整流程
- [ ] 性能优化

---

### 阶段三：视频源管理功能（预计7-10天）

**第1-2天：数据库设计和初始化**
- [ ] 设计数据库表结构
- [ ] 创建数据库迁移脚本
- [ ] 实现数据库连接和操作封装
- [ ] 创建model定义

**第3天：后端接口开发（视频源管理）**
- [ ] 创建 `video/handler.go`
- [ ] 实现视频源CRUD接口
- [ ] 实现视频列表查询接口
- [ ] 在 `server.go` 中注册视频路由

**第4-5天：爬虫模块开发**
- [ ] 创建 `video/crawler/base.go` 基类
- [ ] 实现 `video/crawler/bilibili.go` 哔哩哔哩爬虫
- [ ] 实现 `video/crawler/douyin.go` 抖音爬虫
- [ ] 实现 `video/crawler/xiaohongshu.go` 小红书爬虫
- [ ] 实现手动触发采集接口

**第6天：定时任务和下载功能**
- [ ] 创建 `video/scheduler.go` 定时任务调度
- [ ] 实现视频下载功能
- [ ] 实现推送至Telegram接口
- [ ] 实现任务状态管理

**第7天：前端界面开发（视频源管理）**
- [ ] 创建 `frontend/src/components/VideoManager.tsx`
- [ ] 添加视频管理标签页到 `App.tsx`
- [ ] 实现视频源列表和表单
- [ ] 实现视频内容网格展示

**第8天：前端交互功能**
- [ ] 实现视频下载和推送按钮
- [ ] 实现搜索和筛选功能
- [ ] 实现分页功能
- [ ] 添加加载状态和错误提示

**第9-10天：前后端联调和测试**
- [ ] 前后端联调
- [ ] 测试完整流程（采集、下载、推送）
- [ ] 优化性能和稳定性
- [ ] 编写使用文档

---

## 六、测试计划

### 6.1 单元测试
- [ ] 音乐搜索API测试
- [ ] AI图像生成参数验证测试
- [ ] 视频爬虫解析测试
- [ ] 数据库操作测试

### 6.2 集成测试
- [ ] 前后端接口联调测试
- [ ] 完整业务流程测试
- [ ] 错误处理和边界情况测试

### 6.3 性能测试
- [ ] 并发请求测试
- [ ] 大文件上传/下载测试
- [ ] 数据库查询性能测试

---

## 七、部署和配置

### 7.1 环境变量配置

创建 `.env` 文件：

```env
# Telegram配置
TG_BOT_TOKEN=your_bot_token
TG_CHAT_ID=your_chat_id

# 音乐平台配置
MUSIC_NETEASE_API_KEY=
MUSIC_KUGOU_API_KEY=
MUSIC_DEFAULT_PLATFORM=netease

# AI服务配置
AI_SERVICE=wenxin
AI_WENXIN_API_KEY=
AI_WENXIN_SECRET_KEY=

# 数据库配置
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=tg_push

# 爬虫配置
BILIBILI_COOKIE=
DOUYIN_TOKEN=
XIAOHONGSHU_COOKIE=
PROXY_URL=
```

### 7.2 数据库初始化

```bash
# 安装PostgreSQL
# 创建数据库
createdb tg_push

# 运行迁移脚本（待开发）
go run migrate/*.go
```

### 7.3 构建和运行

```bash
# 前端构建
cd frontend
npm install
npm run build

# 后端构建
cd ..
go build -o tg-push-server server.go telegram.go music/*.go ai/*.go video/*.go

# 运行
./tg-push-server
```

---

## 八、风险和应对

### 8.1 技术风险

**风险1：音乐平台API限制**
- 应对：准备多个平台备用，实现API降级策略

**风险2：AI服务费用较高**
- 应对：实现积分系统，设置每日限额

**风险3：视频平台反爬虫**
- 应对：使用代理池，降低请求频率，模拟真实用户行为

### 8.2 时间风险

**风险：开发周期过长**
- 应对：采用敏捷开发，每阶段交付可用版本，及时调整计划

---

## 九、下一步行动

1. **确认开发计划**：与用户确认此开发计划是否符合预期
2. **开始阶段一**：音乐搜索功能开发
3. **定期同步**：每个阶段完成后与用户同步进度和演示效果
4. **收集反馈**：根据用户反馈调整后续开发

---

## 十、附录

### 10.1 参考文档
- [网易云音乐API](https://github.com/Binaryify/NeteaseCloudMusicApi)
- [文心一言API](https://cloud.baidu.com/product/wenxinworkshop)
- [Bilibili API](https://github.com/SocialSisterYi/bilibili-API-collect)
- [抖音API](https://developer.open-douyin.com/)

### 10.2 依赖包
```go
// 音乐搜索
github.com/go-resty/resty/v2       // HTTP客户端

// AI图像生成
github.com/go-resty/resty/v2       // HTTP客户端

// 视频爬虫
github.com/gocolly/colly/v2        // 爬虫框架
github.com/PuerkitoBio/goquery     // HTML解析

// 数据库
github.com/lib/pq                  // PostgreSQL驱动
gorm.io/gorm                       // ORM（可选）
```

---

**文档版本**: v1.0  
**创建日期**: 2026-04-03  
**最后更新**: 2026-04-03
