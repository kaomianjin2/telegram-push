package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

// InitDB 初始化 SQLite 数据库
func InitDB() error {
	var err error

	// 获取项目根目录
	rootDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("获取工作目录失败: %w", err)
	}

	// 创建数据库文件路径
	dbPath := filepath.Join(rootDir, "telegram-push.db")

	// 连接数据库
	db, err = sql.Open("sqlite3", dbPath+"?_foreign_keys=on")
	if err != nil {
		return fmt.Errorf("打开数据库失败: %w", err)
	}

	// 测试连接
	if err = db.Ping(); err != nil {
		return fmt.Errorf("连接数据库失败: %w", err)
	}

	// 创建表结构
	if err = createTables(); err != nil {
		return fmt.Errorf("创建表结构失败: %w", err)
	}

	log.Printf("数据库初始化成功: %s", dbPath)
	return nil
}

// CloseDB 关闭数据库连接
func CloseDB() {
	if db != nil {
		db.Close()
	}
}

// createTables 创建数据库表
func createTables() error {
	// 视频采集任务表
	createVideoSourcesTable := `
	CREATE TABLE IF NOT EXISTS video_sources (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		platform TEXT NOT NULL,
		keyword TEXT,
		author_id TEXT,
		category TEXT,
		status TEXT NOT NULL DEFAULT 'active',
		cron_expr TEXT,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`

	// 视频条目表
	createVideosTable := `
	CREATE TABLE IF NOT EXISTS videos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		source_id INTEGER,
		platform TEXT NOT NULL,
		title TEXT NOT NULL,
		author TEXT,
		video_url TEXT NOT NULL,
		cover_url TEXT,
		duration TEXT,
		play_count INTEGER DEFAULT 0,
		like_count INTEGER DEFAULT 0,
		download_url TEXT,
		status TEXT NOT NULL DEFAULT 'pending',
		created_at TEXT NOT NULL,
		pushed_at TEXT,
		FOREIGN KEY (source_id) REFERENCES video_sources(id) ON DELETE SET NULL
	)`

	// 爬取日志表
	createCrawlLogsTable := `
	CREATE TABLE IF NOT EXISTS crawl_logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		source_id INTEGER,
		status TEXT,
		message TEXT,
		created_at TEXT NOT NULL,
		FOREIGN KEY (source_id) REFERENCES video_sources(id) ON DELETE SET NULL
	)`

	tables := []string{createVideoSourcesTable, createVideosTable, createCrawlLogsTable}

	for _, sql := range tables {
		if _, err := db.Exec(sql); err != nil {
			return err
		}
	}

	// 创建索引
	indexes := []string{
		"CREATE INDEX IF NOT EXISTS idx_videos_status ON videos(status)",
		"CREATE INDEX IF NOT EXISTS idx_videos_platform ON videos(platform)",
		"CREATE INDEX IF NOT EXISTS idx_videos_source_id ON videos(source_id)",
		"CREATE INDEX IF NOT EXISTS idx_video_sources_status ON video_sources(status)",
		"CREATE INDEX IF NOT EXISTS idx_crawl_logs_source_id ON crawl_logs(source_id)",
	}

	for _, sql := range indexes {
		if _, err := db.Exec(sql); err != nil {
			return err
		}
	}

	return nil
}

// GetCurrentTimestamp 获取当前时间戳
func GetCurrentTimestamp() string {
	return time.Now().Format(time.RFC3339)
}

// GetDB 获取数据库连接
func GetDB() *sql.DB {
	return db
}

// ========== 视频源管理操作 ==========

// CreateVideoSource 创建视频源配置
func CreateVideoSource(name, platform, keyword, authorID, category, status, cronExpr string) (int64, error) {
	var id int64
	err := db.QueryRow(`
		INSERT INTO video_sources (name, platform, keyword, author_id, category, status, cron_expr, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		RETURNING id`, name, platform, keyword, authorID, category, status, cronExpr,
		GetCurrentTimestamp(), GetCurrentTimestamp()).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("failed to create video source: %w", err)
	}
	return id, nil
}

// GetVideoSources 获取视频源列表
func GetVideoSources() ([]map[string]interface{}, error) {
	rows, err := db.Query(`SELECT * FROM video_sources ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("failed to get video sources: %w", err)
	}
	defer rows.Close()

	var sources []map[string]interface{}
	for rows.Next() {
		var id int
		var name, platform, keyword, authorID, category, status, cronExpr, createdAt, updatedAt string
		err := rows.Scan(&id, &name, &platform, &keyword, &authorID, &category, &status, &cronExpr, &createdAt, &updatedAt)
		if err != nil {
			continue
		}
		source := map[string]interface{}{
			"id":        id,
			"name":      name,
			"platform":  platform,
			"keyword":   keyword,
			"authorId":  authorID,
			"category":  category,
			"status":    status,
			"cronExpr":  cronExpr,
			"createdAt": createdAt,
			"updatedAt": updatedAt,
		}
		sources = append(sources, source)
	}
	return sources, nil
}

// GetVideoSource 获取单个视频源
func GetVideoSource(id int) (*map[string]interface{}, error) {
	var name, platform, keyword, authorID, category, status, cronExpr, createdAt, updatedAt string
	var sourceID int
	err := db.QueryRow(`
		SELECT id, name, platform, keyword, author_id, category, status, cron_expr, created_at, updated_at
		FROM video_sources WHERE id = ?`, id).Scan(
		&sourceID, &name, &platform, &keyword, &authorID, &category, &status, &cronExpr, &createdAt, &updatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get video source: %w", err)
	}

	source := map[string]interface{}{
		"id":        sourceID,
		"name":      name,
		"platform":  platform,
		"keyword":   keyword,
		"authorId":  authorID,
		"category":  category,
		"status":    status,
		"cronExpr":  cronExpr,
		"createdAt": createdAt,
		"updatedAt": updatedAt,
	}
	return &source, nil
}

// UpdateVideoSource 更新视频源
func UpdateVideoSource(id int, name, platform, keyword, authorID, category, status, cronExpr string) error {
	_, err := db.Exec(`
		UPDATE video_sources SET name=?, platform=?, keyword=?, author_id=?,
		category=?, status=?, cron_expr=?, updated_at=? WHERE id=?`,
		name, platform, keyword, authorID, category, status, cronExpr,
		GetCurrentTimestamp(), id)
	if err != nil {
		return fmt.Errorf("failed to update video source: %w", err)
	}
	return nil
}

// DeleteVideoSource 删除视频源
func DeleteVideoSource(id int) error {
	_, err := db.Exec("DELETE FROM video_sources WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete video source: %w", err)
	}
	return nil
}

// ========== 视频管理操作 ==========

// CreateVideo 创建视频条目
func CreateVideo(sourceID int, platform, title, author, videoURL, coverURL, duration string, playCount, likeCount int64, downloadURL, status string) (int64, error) {
	now := GetCurrentTimestamp()
	result, err := db.Exec(`
		INSERT INTO videos (source_id, platform, title, author, video_url, cover_url,
		duration, play_count, like_count, download_url, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		sourceID, platform, title, author, videoURL, coverURL,
		duration, playCount, likeCount, downloadURL, status, now, now)
	if err != nil {
		return 0, fmt.Errorf("failed to create video: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get insert id: %w", err)
	}
	return id, nil
}

// GetVideos 获取视频列表
func GetVideos(platform, status string, sourceID int, page, limit int) (total int64, videos []map[string]interface{}, err error) {
	// 获取总数
	countQuery := "SELECT COUNT(*) FROM videos WHERE 1=1"
	countArgs := []interface{}{}
	if platform != "" {
		countQuery += " AND platform = ?"
		countArgs = append(countArgs, platform)
	}
	if status != "" {
		countQuery += " AND status = ?"
		countArgs = append(countArgs, status)
	}
	if sourceID > 0 {
		countQuery += " AND source_id = ?"
		countArgs = append(countArgs, sourceID)
	}
	err = db.QueryRow(countQuery, countArgs...).Scan(&total)
	if err != nil {
		return 0, nil, fmt.Errorf("failed to get video count: %w", err)
	}

	// 获取数据
	query := "SELECT * FROM videos WHERE 1=1"
	args := []interface{}{}
	if platform != "" {
		query += " AND platform = ?"
		args = append(args, platform)
	}
	if status != "" {
		query += " AND status = ?"
		args = append(args, status)
	}
	if sourceID > 0 {
		query += " AND source_id = ?"
		args = append(args, sourceID)
	}
	query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, limit, (page-1)*limit)

	rows, err := db.Query(query, args...)
	if err != nil {
		return 0, nil, fmt.Errorf("failed to get videos: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var platform, title, author, videoURL, coverURL, duration, downloadURL, status, createdAt, pushedAt string
		var sourceIDVal sql.NullInt64
		var playCount, likeCount int64

		err := rows.Scan(&id, &sourceIDVal, &platform, &title, &author, &videoURL, &coverURL,
			&duration, &playCount, &likeCount, &downloadURL, &status, &createdAt, &pushedAt)
		if err != nil {
			continue
		}

		video := map[string]interface{}{
			"id":       id,
			"platform": platform,
			"title":    title,
			"author":   author,
			"videoUrl": videoURL,
			"coverUrl": coverURL,
			"duration": duration,
			"playCount": playCount,
			"likeCount": likeCount,
			"downloadUrl": downloadURL,
			"status":    status,
			"createdAt": createdAt,
		}

		if sourceIDVal.Valid {
			video["sourceId"] = sourceIDVal.Int64
		}
		if pushedAt != "" {
			video["pushedAt"] = pushedAt
		}
		videos = append(videos, video)
	}
	return total, videos, nil
}

// UpdateVideoStatus 更新视频状态
func UpdateVideoStatus(id int, status, downloadURL string) error {
	query := "UPDATE videos SET status = ?"
	args := []interface{}{status}

	if downloadURL != "" {
		query += ", download_url = ?"
		args = append(args, downloadURL)
	}

	query += " WHERE id = ?"
	args = append(args, id)

	_, err := db.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("failed to update video status: %w", err)
	}
	return nil
}

// MarkVideoAsPushed 标记视频已推送
func MarkVideoAsPushed(id int) error {
	_, err := db.Exec("UPDATE videos SET pushed_at = ? WHERE id = ?", GetCurrentTimestamp(), id)
	if err != nil {
		return fmt.Errorf("failed to mark video as pushed: %w", err)
	}
	return nil
}

// ========== 爬取日志操作 ==========

// CreateCrawlLog 创建爬取日志
func CreateCrawlLog(sourceID int, status, message string) error {
	_, err := db.Exec(`
		INSERT INTO crawl_logs (source_id, status, message, created_at)
		VALUES (?, ?, ?, ?)`, sourceID, status, message, GetCurrentTimestamp())
	if err != nil {
		return fmt.Errorf("failed to create crawl log: %w", err)
	}
	return nil
}

// GetCrawlLogs 获取爬取日志
func GetCrawlLogs(sourceID int, limit int) ([]map[string]interface{}, error) {
	rows, err := db.Query(`
		SELECT * FROM crawl_logs WHERE source_id = ? ORDER BY created_at DESC LIMIT ?`,
		sourceID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get crawl logs: %w", err)
	}
	defer rows.Close()

	var logs []map[string]interface{}
	for rows.Next() {
		var id, sourceID int
		var status, message, createdAt string
		err := rows.Scan(&id, &sourceID, &status, &message, &createdAt)
		if err != nil {
			continue
		}
		logEntry := map[string]interface{}{
			"id":        id,
			"sourceId":  sourceID,
			"status":    status,
			"message":   message,
			"createdAt": createdAt,
		}
		logs = append(logs, logEntry)
	}
	return logs, nil
}