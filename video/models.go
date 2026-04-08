package video

import (
	"time"
)

// VideoSource 视频源配置
type VideoSource struct {
	ID        int       `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Platform  string    `json:"platform" db:"platform"`  // bilibili, douyin, xiaohongshu
	Keyword   string    `json:"keyword" db:"keyword"`
	AuthorID  string    `json:"authorId" db:"author_id"`
	Category  string    `json:"category" db:"category"`
	Status    string    `json:"status" db:"status"`      // active, paused, stopped
	CronExpr  string    `json:"cronExpr" db:"cron_expr"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt time.Time `json:"updatedAt" db:"updated_at"`
}

// Video 视频条目
type Video struct {
	ID         int       `json:"id" db:"id"`
	SourceID   int       `json:"sourceId" db:"source_id"`
	Platform   string    `json:"platform" db:"platform"`
	Title      string    `json:"title" db:"title"`
	Author     string    `json:"author" db:"author"`
	VideoURL   string    `json:"videoUrl" db:"video_url"`
	CoverURL   string    `json:"coverUrl" db:"cover_url"`
	Duration   string    `json:"duration" db:"duration"`
	PlayCount  int64     `json:"playCount" db:"play_count"`
	LikeCount  int64     `json:"likeCount" db:"like_count"`
	DownloadURL string   `json:"downloadUrl" db:"download_url"`
	Status     string    `json:"status" db:"status"`      // pending, downloading, downloaded, pushed
	CreatedAt  time.Time `json:"createdAt" db:"created_at"`
	PushedAt   *time.Time `json:"pushedAt" db:"pushed_at"`
}

// CrawlLog 爬取日志
type CrawlLog struct {
	ID        int       `json:"id" db:"id"`
	SourceID  int       `json:"sourceId" db:"source_id"`
	Status    string    `json:"status" db:"status"`      // success, failed
	Message   string    `json:"message" db:"message"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
}