package main

// 音乐搜索结果
type MusicSearchResult struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Artist   string `json:"artist"`
	Duration string `json:"duration"`
	URL      string `json:"url"`
	CoverURL string `json:"coverUrl"`
	Platform string `json:"platform"`
}

// 视频采集任务
type VideoSource struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Platform  string `json:"platform"`
	Keyword   string `json:"keyword"`
	Status    string `json:"status"` // running, paused, active
	Progress  string `json:"progress"`
	CronExpr  string `json:"cronExpr"`
	CreatedAt string `json:"createdAt"`
}

// 视频条目
type Video struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Author    string `json:"author"`
	Platform  string `json:"platform"`
	CoverURL  string `json:"coverUrl"`
	VideoURL  string `json:"videoUrl"`
	Duration  string `json:"duration"`
	PlayCount int    `json:"playCount"`
	Status    string `json:"status"` // pending, downloading, downloaded, pushed
	CreatedAt string `json:"createdAt"`
	SourceID  int    `json:"sourceId"`
}

// AI 生成请求
type AIGenerateRequest struct {
	Prompt  string `json:"prompt"`
	Size    string `json:"size"`
	Style   string `json:"style"`
	Quality string `json:"quality"`
	Seed    int    `json:"seed"`
	Count   int    `json:"count"`
}

// AI 生成结果
type AIGenerateResult struct {
	ID   string `json:"id"`
	URL  string `json:"url"`
	Seed int    `json:"seed"`
	Size string `json:"size"`
}

// AI 图片推送请求
type AIPushRequest struct {
	ImageURLs []string `json:"imageUrls"` // 图片 URL 列表
	Caption   string   `json:"caption"`   // 说明文字
}

// API 响应结构
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
