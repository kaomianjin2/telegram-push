package video

import (
	"database/sql"
	"fmt"
	"log"
	"time"
)

// Database 数据库操作结构体
type Database struct {
	db *sql.DB
}

// NewDatabase 创建数据库实例
func NewDatabase(db *sql.DB) *Database {
	return &Database{db: db}
}

// CreateTables 创建数据库表
func (d *Database) CreateTables() error {
	tables := []string{
		`
		CREATE TABLE IF NOT EXISTS video_sources (
			id SERIAL PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			platform VARCHAR(20) NOT NULL,
			keyword VARCHAR(200),
			author_id VARCHAR(100),
			category VARCHAR(50),
			status VARCHAR(20) DEFAULT 'active',
			cron_expr VARCHAR(50),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
		`,
		`
		CREATE TABLE IF NOT EXISTS videos (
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
			status VARCHAR(20) DEFAULT 'pending',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			pushed_at TIMESTAMP
		);
		`,
		`
		CREATE TABLE IF NOT EXISTS crawl_logs (
			id SERIAL PRIMARY KEY,
			source_id INTEGER REFERENCES video_sources(id),
			status VARCHAR(20),
			message TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
		`,
	}

	for _, table := range tables {
		_, err := d.db.Exec(table)
		if err != nil {
			return fmt.Errorf("failed to create table: %v", err)
		}
	}

	return nil
}

// CreateVideoSource 创建视频源
func (d *Database) CreateVideoSource(source *VideoSource) error {
	query := `
		INSERT INTO video_sources (name, platform, keyword, author_id, category, status, cron_expr)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at
	`

	err := d.db.QueryRow(query, source.Name, source.Platform, source.Keyword,
		source.AuthorID, source.Category, source.Status, source.CronExpr).
		Scan(&source.ID, &source.CreatedAt, &source.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create video source: %v", err)
	}

	return nil
}

// GetVideoSources 获取视频源列表
func (d *Database) GetVideoSources(filter map[string]interface{}) ([]VideoSource, error) {
	query := "SELECT * FROM video_sources WHERE 1=1"
	args := []interface{}{}

	// 添加过滤条件
	if platform, ok := filter["platform"]; ok {
		query += " AND platform = $1"
		args = append(args, platform)
	}
	if status, ok := filter["status"]; ok {
		query += " AND status = $2"
		args = append(args, status)
	}

	query += " ORDER BY created_at DESC"

	rows, err := d.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get video sources: %v", err)
	}
	defer rows.Close()

	var sources []VideoSource
	for rows.Next() {
		var source VideoSource
		err := rows.Scan(&source.ID, &source.Name, &source.Platform, &source.Keyword,
			&source.AuthorID, &source.Category, &source.Status, &source.CronExpr,
			&source.CreatedAt, &source.UpdatedAt)
		if err != nil {
			log.Printf("failed to scan video source: %v", err)
			continue
		}
		sources = append(sources, source)
	}

	return sources, nil
}

// GetVideoSource 获取单个视频源
func (d *Database) GetVideoSource(id int) (*VideoSource, error) {
	var source VideoSource
	query := `
		SELECT id, name, platform, keyword, author_id, category, status, cron_expr, created_at, updated_at
		FROM video_sources WHERE id = $1
	`

	err := d.db.QueryRow(query, id).
		Scan(&source.ID, &source.Name, &source.Platform, &source.Keyword,
			&source.AuthorID, &source.Category, &source.Status, &source.CronExpr,
			&source.CreatedAt, &source.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to get video source: %v", err)
	}

	return &source, nil
}

// UpdateVideoSource 更新视频源
func (d *Database) UpdateVideoSource(source *VideoSource) error {
	query := `
		UPDATE video_sources SET name=$1, platform=$2, keyword=$3, author_id=$4,
		category=$5, status=$6, cron_expr=$7, updated_at=NOW()
		WHERE id=$8
	`

	_, err := d.db.Exec(query, source.Name, source.Platform, source.Keyword,
		source.AuthorID, source.Category, source.Status, source.CronExpr, source.ID)

	if err != nil {
		return fmt.Errorf("failed to update video source: %v", err)
	}

	return nil
}

// DeleteVideoSource 删除视频源
func (d *Database) DeleteVideoSource(id int) error {
	query := "DELETE FROM video_sources WHERE id = $1"
	_, err := d.db.Exec(query, id)

	if err != nil {
		return fmt.Errorf("failed to delete video source: %v", err)
	}

	return nil
}

// CreateVideo 创建视频条目
func (d *Database) CreateVideo(video *Video) error {
	query := `
		INSERT INTO videos (source_id, platform, title, author, video_url, cover_url,
		duration, play_count, like_count, download_url, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id, created_at
	`

	err := d.db.QueryRow(query, video.SourceID, video.Platform, video.Title, video.Author,
		video.VideoURL, video.CoverURL, video.Duration, video.PlayCount, video.LikeCount,
		video.DownloadURL, video.Status, time.Now()).
		Scan(&video.ID, &video.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create video: %v", err)
	}

	return nil
}

// GetVideos 获取视频列表
func (d *Database) GetVideos(filter map[string]interface{}, offset, limit int) ([]Video, error) {
	query := "SELECT * FROM videos WHERE 1=1"
	args := []interface{}{}

	// 添加过滤条件
	if platform, ok := filter["platform"]; ok {
		query += " AND platform = $1"
		args = append(args, platform)
	}
	if status, ok := filter["status"]; ok {
		query += " AND status = $2"
		args = append(args, status)
	}
	if sourceID, ok := filter["source_id"]; ok {
		query += " AND source_id = $3"
		args = append(args, sourceID)
	}

	query += " ORDER BY created_at DESC"
	query += " LIMIT $4 OFFSET $5"

	args = append(args, limit, offset)
	rows, err := d.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get videos: %v", err)
	}
	defer rows.Close()

	var videos []Video
	for rows.Next() {
		var video Video
		err := rows.Scan(&video.ID, &video.SourceID, &video.Platform, &video.Title,
			&video.Author, &video.VideoURL, &video.CoverURL, &video.Duration,
			&video.PlayCount, &video.LikeCount, &video.DownloadURL, &video.Status,
			&video.CreatedAt, &video.PushedAt)
		if err != nil {
			log.Printf("failed to scan video: %v", err)
			continue
		}
		videos = append(videos, video)
	}

	return videos, nil
}

// GetVideo 获取单个视频
func (d *Database) GetVideo(id int) (*Video, error) {
	var video Video
	query := `
		SELECT id, source_id, platform, title, author, video_url, cover_url,
		duration, play_count, like_count, download_url, status, created_at, pushed_at
		FROM videos WHERE id = $1
	`

	err := d.db.QueryRow(query, id).
		Scan(&video.ID, &video.SourceID, &video.Platform, &video.Title,
			&video.Author, &video.VideoURL, &video.CoverURL, &video.Duration,
			&video.PlayCount, &video.LikeCount, &video.DownloadURL, &video.Status,
			&video.CreatedAt, &video.PushedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to get video: %v", err)
	}

	return &video, nil
}

// UpdateVideo 更新视频状态
func (d *Database) UpdateVideo(video *Video) error {
	query := `
		UPDATE videos SET source_id=$1, platform=$2, title=$3, author=$4,
		video_url=$5, cover_url=$6, duration=$7, play_count=$8, like_count=$9,
		download_url=$10, status=$11, pushed_at=$12, updated_at=NOW()
		WHERE id=$13
	`

	_, err := d.db.Exec(query, video.SourceID, video.Platform, video.Title, video.Author,
		video.VideoURL, video.CoverURL, video.Duration, video.PlayCount, video.LikeCount,
		video.DownloadURL, video.Status, video.PushedAt, video.ID)

	if err != nil {
		return fmt.Errorf("failed to update video: %v", err)
	}

	return nil
}

// CreateCrawlLog 创建爬取日志
func (d *Database) CreateCrawlLog(log *CrawlLog) error {
	query := `
		INSERT INTO crawl_logs (source_id, status, message)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`

	err := d.db.QueryRow(query, log.SourceID, log.Status, log.Message).
		Scan(&log.ID, &log.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create crawl log: %v", err)
	}

	return nil
}