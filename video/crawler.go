package video

import (
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/go-resty/resty/v2"
)

// Crawler 爬虫基类
type Crawler struct {
	Client *resty.Client
}

// BaseCrawler 爬虫基础结构
type BaseCrawler struct {
	Crawler *Crawler
}

// NewCrawler 创建爬虫实例
func NewCrawler() *Crawler {
	return &Crawler{
		Client: resty.New().
			SetTimeout(30 * time.Second).
			SetHeader("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36"),
	}
}

// BilibiliCrawler 哔哩哔哩爬虫
type BilibiliCrawler struct {
	*Crawler
}

// NewBilibiliCrawler 创建哔哩哔哩爬虫
func NewBilibiliCrawler() *BilibiliCrawler {
	return &BilibiliCrawler{
		Crawler: NewCrawler(),
	}
}

// SearchBilibili 搜索哔哩哔哩视频
func (bc *BilibiliCrawler) Search(keyword string, limit int) ([]Video, error) {
	url := "https://api.bilibili.com/x/web-interface/search/type"
	params := map[string]string{
		"search_type": "video",
		"keyword":     keyword,
		"page":        "1",
		"pagesize":    strconv.Itoa(limit),
	}

	resp, err := bc.Client.R().
		SetQueryParams(params).
		Get(url)

	if err != nil {
		return nil, fmt.Errorf("bilibili search request failed: %v", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("bilibili search returned status: %d", resp.StatusCode())
	}

	var result struct {
		Code int `json:"code"`
		Data struct {
			Result []struct {
				Bvid     string `json:"bvid"`
				Title    string `json:"title"`
				Owner    struct {
					Name string `json:"name"`
				} `json:"owner"`
				Pic      string `json:"pic"`
				Duration int    `json:"duration"`
				Stat     struct {
					View   int64 `json:"view"`
					Like   int64 `json:"like"`
				} `json:"stat"`
			} `json:"result"`
		} `json:"data"`
	}

	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return nil, fmt.Errorf("failed to parse bilibili response: %v", err)
	}

	if result.Code != 0 {
		return nil, fmt.Errorf("bilibili API error: %d", result.Code)
	}

	var videos []Video
	for _, item := range result.Data.Result {
		duration := ""
		if item.Duration > 0 {
			minutes := item.Duration / 60
			seconds := item.Duration % 60
			duration = fmt.Sprintf("%d:%02d", minutes, seconds)
		}

		videos = append(videos, Video{
			Platform:   "bilibili",
			Title:      item.Title,
			Author:     item.Owner.Name,
			VideoURL:   fmt.Sprintf("https://www.bilibili.com/video/%s", item.Bvid),
			CoverURL:   item.Pic,
			Duration:   duration,
			PlayCount:  item.Stat.View,
			LikeCount:  item.Stat.Like,
			Status:     "pending",
			CreatedAt:  time.Now(),
		})
	}

	return videos, nil
}

// DouyinCrawler 抖音爬虫
type DouyinCrawler struct {
	*Crawler
}

// NewDouyinCrawler 创建抖音爬虫
func NewDouyinCrawler() *DouyinCrawler {
	return &DouyinCrawler{
		Crawler: NewCrawler(),
	}
}

// SearchDouyin 搜索抖音视频
func (dc *DouyinCrawler) Search(keyword string, limit int) ([]Video, error) {
	// 实际实现需要通过抖音API或逆向工程
	// 这里只是示例结构
	log.Printf("Searching Douyin for: %s (limit: %d)", keyword, limit)

	// 模拟返回数据
	var videos []Video
	for i := 0; i < limit; i++ {
		videos = append(videos, Video{
			Platform:   "douyin",
			Title:      fmt.Sprintf("抖音视频 %d - %s", i+1, keyword),
			Author:     "抖音创作者",
			VideoURL:   fmt.Sprintf("https://www.douyin.com/video/%d", i+1000),
			CoverURL:   fmt.Sprintf("https://picsum.photos/300/200?random=%d", i+1000),
			Duration:   "0:30",
			PlayCount:  1000 + int64(i*100),
			LikeCount:  500 + int64(i*50),
			Status:     "pending",
			CreatedAt:  time.Now(),
		})
	}

	return videos, nil
}

// XiaohongshuCrawler 小红书爬虫
type XiaohongshuCrawler struct {
	*Crawler
}

// NewXiaohongshuCrawler 创建小红书爬虫
func NewXiaohongshuCrawler() *XiaohongshuCrawler {
	return &XiaohongshuCrawler{
		Crawler: NewCrawler(),
	}
}

// SearchXiaohongshu 搜索小红书视频
func (xc *XiaohongshuCrawler) Search(keyword string, limit int) ([]Video, error) {
	// 实际实现需要通过小红书API或逆向工程
	// 这里只是示例结构
	log.Printf("Searching Xiaohongshu for: %s (limit: %d)", keyword, limit)

	// 模拟返回数据
	var videos []Video
	for i := 0; i < limit; i++ {
		videos = append(videos, Video{
			Platform:   "xiaohongshu",
			Title:      fmt.Sprintf("小红书视频 %d - %s", i+1, keyword),
			Author:     "小红书创作者",
			VideoURL:   fmt.Sprintf("https://www.xiaohongshu.com/video/%d", i+2000),
			CoverURL:   fmt.Sprintf("https://picsum.photos/300/200?random=%d", i+2000),
			Duration:   "0:45",
			PlayCount:  2000 + int64(i*200),
			LikeCount:  800 + int64(i*80),
			Status:     "pending",
			CreatedAt:  time.Now(),
		})
	}

	return videos, nil
}
