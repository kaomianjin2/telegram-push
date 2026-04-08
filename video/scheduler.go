package video

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
)

// Scheduler 定时任务调度器
type Scheduler struct {
	cron     *cron.Cron
	database *Database
	mu       sync.Mutex
}

// NewScheduler 创建调度器实例
func NewScheduler(database *Database) *Scheduler {
	return &Scheduler{
		cron:     cron.New(),
		database: database,
	}
}

// Start 启动调度器
func (s *Scheduler) Start() {
	s.cron.Start()
	log.Println("Video scheduler started")
}

// Stop 停止调度器
func (s *Scheduler) Stop() {
	s.cron.Stop()
	log.Println("Video scheduler stopped")
}

// AddCrawlJob 添加爬取任务
func (s *Scheduler) AddCrawlJob(sourceID int, cronExpr string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 验证 cron 表达式
	if _, err := cron.ParseStandard(cronExpr); err != nil {
		return fmt.Errorf("invalid cron expression: %v", err)
	}

	// 添加定时任务
	_, err := s.cron.AddFunc(cronExpr, func() {
		s.runCrawlJob(sourceID)
	})

	if err != nil {
		return fmt.Errorf("failed to add cron job: %v", err)
	}

	log.Printf("Added crawl job for source %d with cron expr: %s", sourceID, cronExpr)
	return nil
}

// RemoveCrawlJob 移除爬取任务
func (s *Scheduler) RemoveCrawlJob(sourceID int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// 注意：cron 包没有提供直接删除任务的方法
	// 这里只是记录日志，实际删除需要更复杂的实现
	log.Printf("Removing crawl job for source %d (not implemented)", sourceID)
}

// runCrawlJob 执行爬取任务
func (s *Scheduler) runCrawlJob(sourceID int) {
	log.Printf("Starting crawl job for source %d", sourceID)

	// 获取视频源配置
	source, err := s.database.GetVideoSource(sourceID)
	if err != nil {
		log.Printf("Failed to get video source %d: %v", sourceID, err)
		s.createCrawlLog(sourceID, "failed", fmt.Sprintf("Failed to get source: %v", err))
		return
	}

	// 创建爬虫实例
	var crawler CrawlerInterface
	switch source.Platform {
	case "bilibili":
		crawler = NewBilibiliCrawler()
	case "douyin":
		crawler = NewDouyinCrawler()
	case "xiaohongshu":
		crawler = NewXiaohongshuCrawler()
	default:
		log.Printf("Unsupported platform: %s", source.Platform)
		s.createCrawlLog(sourceID, "failed", fmt.Sprintf("Unsupported platform: %s", source.Platform))
		return
	}

	// 执行爬取
	var videos []Video
	switch source.Platform {
	case "bilibili":
		bc := crawler.(*BilibiliCrawler)
		videos, err = bc.Search(source.Keyword, 10)
	case "douyin":
		dc := crawler.(*DouyinCrawler)
		videos, err = dc.Search(source.Keyword, 10)
	case "xiaohongshu":
		xc := crawler.(*XiaohongshuCrawler)
		videos, err = xc.Search(source.Keyword, 10)
	}

	if err != nil {
		log.Printf("Crawling failed for source %d: %v", sourceID, err)
		s.createCrawlLog(sourceID, "failed", fmt.Sprintf("Crawling failed: %v", err))
		return
	}

	// 保存视频到数据库
	for _, video := range videos {
		video.SourceID = sourceID
		video.Status = "pending"
		video.CreatedAt = time.Now()

		err = s.database.CreateVideo(&video)
		if err != nil {
			log.Printf("Failed to save video: %v", err)
			// 继续处理其他视频
		}
	}

	log.Printf("Crawl job completed for source %d, found %d videos", sourceID, len(videos))
	s.createCrawlLog(sourceID, "success", fmt.Sprintf("Successfully crawled %d videos", len(videos)))
}

// createCrawlLog 创建爬取日志
func (s *Scheduler) createCrawlLog(sourceID int, status, message string) {
	log := CrawlLog{
		SourceID: sourceID,
		Status:   status,
		Message:  message,
		CreatedAt: time.Now(),
	}
	s.database.CreateCrawlLog(&log)
}

// CrawlerInterface 爬虫接口
type CrawlerInterface interface {
	Search(keyword string, limit int) ([]Video, error)
}