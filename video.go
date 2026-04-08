package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-co-op/gocron"
)

// VideoService defines the interface for video crawling services
type VideoService interface {
  CrawlVideos(sourceID int) ([]VideoItem, error)
}

// VideoItem represents a crawled video entry
type VideoItem struct {
  SourceID    int
  Platform    string
  Title       string
  Author      string
  VideoURL    string
  CoverURL    string
  Duration    string
  PlayCount   int64
  LikeCount   int64
  DownloadURL string
  Status      string
}

// MockVideoService provides mock implementation for development
type MockVideoService struct{}

func (m *MockVideoService) CrawlVideos(sourceID int) ([]VideoItem, error) {
  log.Printf("[Mock] Crawling videos for source %d", sourceID)
  time.Sleep(1 * time.Second)

  return []VideoItem{
    {
      SourceID:    sourceID,
      Platform:    "mock",
      Title:       "Mock Video 1",
      Author:      "Mock Author",
      VideoURL:    "https://example.com/mock1.mp4",
      CoverURL:    "https://example.com/mock1.jpg",
      Duration:    "05:30",
      PlayCount:   1000,
      LikeCount:   100,
      DownloadURL: "",
      Status:      "pending",
    },
  }, nil
}

// BilibiliService implements video crawling for Bilibili platform
type BilibiliService struct {
  APIKey string
}

func (b *BilibiliService) CrawlVideos(sourceID int) ([]VideoItem, error) {
  sourcePtr, err := GetVideoSource(sourceID)
  if err != nil {
    return nil, err
  }
  source := *sourcePtr

  log.Printf("[Bilibili] Crawling source %d (keyword: %v, author: %v)",
    sourceID, source["keyword"], source["authorId"])
  var searchParams string
  if authorID, ok := source["authorId"].(string); ok && authorID != "" {
    searchParams = fmt.Sprintf("mid=%s", authorID)
  } else if keyword, ok := source["keyword"].(string); ok && keyword != "" {
    searchParams = fmt.Sprintf("keyword=%s", keyword)
  } else {
    return nil, fmt.Errorf("no author ID or keyword configured")
  }

  // Make request to Bilibili API
  url := fmt.Sprintf("https://api.bilibili.com/x/space/arc/search?%s", searchParams)
  client := &http.Client{Timeout: 10 * time.Second}
  req, err := http.NewRequest("GET", url, nil)
  if err != nil {
    return nil, err
  }

  if b.APIKey != "" {
    req.Header.Set("Authorization", "Bearer "+b.APIKey)
  }

  resp, err := client.Do(req)
  if err != nil {
    return nil, fmt.Errorf("request failed: %w", err)
  }
  defer resp.Body.Close()

  // In a real implementation, we'd parse the API response here
  // This is a simplified example that returns mock data
  return []VideoItem{
    {
      SourceID:  sourceID,
      Platform:  "bilibili",
      Title:     "Bilibili Example Video",
      Author:    "Bilibili Author",
      VideoURL:  "https://example.com/bilibili.mp4",
      CoverURL:  "https://example.com/bilibili.jpg",
      Duration:  "10:25",
      PlayCount: 5000,
      LikeCount: 500,
      Status:    "pending",
    },
  }, nil
}

// GetVideoService returns the configured video service
type videoServiceConfig struct {
  Name   string
  APIKey string
}

func GetVideoService() VideoService {
  service := os.Getenv("VIDEO_SERVICE")
  if service == "" {
    service = "mock"
  }

  switch service {
  case "bilibili":
    return &BilibiliService{
      APIKey: os.Getenv("VIDEO_BILIBILI_API_KEY"),
    }
  default:
    return &MockVideoService{}
  }
}

// CrawlVideosForSource crawls and processes videos for a given source
func CrawlVideosForSource(sourceID int) error {
  service := GetVideoService()
  items, err := service.CrawlVideos(sourceID)
  if err != nil {
    CreateCrawlLog(sourceID, "error", err.Error())
    return err
  }

  for _, item := range items {
    _, err := CreateVideo(
      item.SourceID,
      item.Platform,
      item.Title,
      item.Author,
      item.VideoURL,
      item.CoverURL,
      item.Duration,
      item.PlayCount,
      item.LikeCount,
      item.DownloadURL,
      item.Status,
    )
    if err != nil {
      log.Printf("Failed to save video: %v", err)
      CreateCrawlLog(sourceID, "error", "Database save failed: "+err.Error())
    }
  }

  CreateCrawlLog(sourceID, "success", fmt.Sprintf("Crawled %d videos", len(items)))
  return nil
}

// StartVideoCrawler checks all active sources and crawls as needed
func StartVideoCrawler() {
  sources, err := GetVideoSources()
  if err != nil {
    log.Printf("Failed to get video sources: %v", err)
    return
  }

  for _, source := range sources {
    status, ok := source["status"].(string)
    if !ok || status != "active" {
      continue
    }

    sourceIDFloat, ok := source["id"].(float64)
    if !ok {
      continue
    }
    sourceID := int(sourceIDFloat)

    cronExpr, ok := source["cronExpr"].(string)
    if !ok || cronExpr == "" {
      // Run immediately for sources without cron
      log.Printf("Processing video source: %s", source["name"])
      if err := CrawlVideosForSource(sourceID); err != nil {
        log.Printf("Crawling failed for source %d: %v", sourceID, err)
      }
      continue
    }

    // Schedule with cron expression
    s := gocron.NewScheduler(time.UTC)
    s.Cron(cronExpr).Do(func() {
      log.Printf("Running scheduled crawl for %s", source["name"])
      if err := CrawlVideosForSource(sourceID); err != nil {
        log.Printf("Scheduled crawl failed: %v", err)
      }
    })
    s.StartAsync()
  }
}