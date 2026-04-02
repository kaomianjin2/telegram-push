# 音乐搜索UI设计文档

## 设计目标
为Telegram Bot实现一个音乐搜索UI，允许用户通过歌名搜索全平台音乐资源，支持在线播放和下载功能。

## UI设计方案

### 1. 命令交互界面
- 命令格式: `/music <歌曲名称>`
- 示例: `/music 稻香`

### 2. 搜索结果展示
- 以列表形式显示搜索结果
- 每条结果包含：
  - 歌曲名称
  - 演唱者
  - 歌曲时长
  - 下载链接

### 3. 交互功能
- 播放按钮：点击后发送音乐文件
- 下载按钮：点击后提供下载链接

### 4. 页面布局
```
🔍 搜索结果:

1. 歌曲名称 - 演唱者
   时长: 3:45 | 链接: https://example.com/music1.mp3

2. 歌曲名称 - 演唱者  
   时长: 4:20 | 链接: https://example.com/music2.mp3

3. 歌曲名称 - 演唱者
   时长: 3:15 | 链接: https://example.com/music3.mp3
```

## 技术实现要点

### 文件结构
- `music.go` - 音乐搜索相关功能实现
- `telegram.go` - 扩展Bot结构以支持音乐搜索

### 核心功能
1. `SearchMusic(query string)` - 音乐搜索
2. `SendMusicSearchResults(results []MusicResult)` - 发送搜索结果
3. `DownloadMusic(url string)` - 音乐下载

### 数据结构
```go
type MusicResult struct {
    Title    string
    Artist   string
    Duration string
    URL      string
    Cover    []byte
}
```

## 用户体验流程
1. 用户在Telegram中输入 `/music 稻香`
2. Bot返回搜索结果列表
3. 用户可以选择喜欢的歌曲
4. 点击播放或下载按钮获取音乐