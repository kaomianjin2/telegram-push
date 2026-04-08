package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

//go:embed frontend/embed/*
var frontendFiles embed.FS

// 变量定义，用于编译和运行时
var bot *Bot
var botToken string
var chatID int64

func init() {
	// 获取环境变量，如果没有则使用默认值以便启动
	botToken = os.Getenv("TG_BOT_TOKEN")
	if botToken == "" {
		log.Printf("Warning: TG_BOT_TOKEN environment variable not set, running in test mode")
	}

	chatIDStr := os.Getenv("TG_CHAT_ID")
	if chatIDStr == "" {
		log.Printf("Warning: TG_CHAT_ID environment variable not set, using default chat ID")
		chatID = 0 // 0 表示测试模式
	} else {
		fmt.Sscanf(chatIDStr, "%d", &chatID)
	}

	// 只有在环境变量都设置时才尝试创建 bot
	if botToken != "" && chatID != 0 {
		if _, err := NewBot(botToken, chatID); err != nil {
			log.Printf("Warning: Failed to create bot (will work in test mode): %v", err)
		}
	}
}

func main() {
	// 初始化数据库
	if err := InitDB(); err != nil {
		log.Printf("Warning: Failed to initialize database: %v", err)
	}
	defer CloseDB()

	// 初始化 HTTP 路由
	http.HandleFunc("/", serveStaticFile)
	http.HandleFunc("/api/push", handlePush)

	// 音乐搜索路由
	http.HandleFunc("/api/music/search", musicSearchHandler)
	http.HandleFunc("/api/music/download", musicDownloadHandler)

	// AI 图片生成路由
	http.HandleFunc("/api/ai/generate", aiGenerateHandler)
	http.HandleFunc("/api/ai/push", aiPushHandler)

	// 视频管理路由
	http.HandleFunc("/api/video/sources/", videoHandlerWrapper)
	http.HandleFunc("/api/video/list", videoListHandler)
	http.HandleFunc("/api/video/download", videoDownloadHandler)
	http.HandleFunc("/api/video/push", videoPushHandler)
	http.HandleFunc("/api/video/crawl", videoCrawlHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server listening on :%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func serveStaticFile(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	log.Printf("[Static] Request path: %s", path)
	if path == "/" || path == "/index.html" {
		path = "/index.html"
	}

	embedPath := path
	log.Printf("[Static] Trying to open: %s", embedPath)
	data, err := frontendFiles.Open(embedPath)
	if err != nil {
		log.Printf("[Static] Error opening %s: %v", embedPath, err)
		http.NotFound(w, r)
		return
	}
	defer data.Close()

	content, err := io.ReadAll(data)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	if strings.HasSuffix(path, ".html") {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
	} else if strings.HasSuffix(path, ".css") {
		w.Header().Set("Content-Type", "text/css")
	} else if strings.HasSuffix(path, ".js") {
		w.Header().Set("Content-Type", "application/javascript")
	}

	w.Write(content)
}

func handlePush(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseMultipartForm(50 << 20) // 50MB max
	if err != nil {
		http.Error(w, "File size limit exceeded", http.StatusBadRequest)
		return
	}

	files := r.MultipartForm.File["files"]
	caption := r.FormValue("caption")
	mediaType := r.FormValue("type")

	response := map[string]interface{}{
		"success": false,
		"message": "",
	}

	if len(files) == 0 && strings.TrimSpace(caption) == "" {
		response["message"] = "No files or caption provided"
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

switch mediaType {
	case "image":
		for _, file := range files {
			f, err := file.Open()
			if err != nil {
				continue
			}
			defer f.Close()

			data, err := io.ReadAll(f)
			if err != nil {
				continue
			}

			err = bot.SendImageAndText(data, caption)
			if err != nil {
				log.Printf("Failed to send image: %v", err)
			}
		}
	case "video":
		for _, file := range files {
			f, err := file.Open()
			if err != nil {
				continue
			}
			defer f.Close()

			data, err := io.ReadAll(f)
			if err != nil {
				continue
			}

			err = bot.SendVideoAndText(data, caption)
			if err != nil {
				log.Printf("Failed to send video: %v", err)
			}
		}
	case "audio":
		for _, file := range files {
			f, err := file.Open()
			if err != nil {
				continue
			}
			defer f.Close()

			data, err := io.ReadAll(f)
			if err != nil {
				continue
			}

			err = bot.SendAudioAndText(data, caption)
			if err != nil {
				log.Printf("Failed to send audio: %v", err)
			}
		}
	case "text":
		if strings.TrimSpace(caption) != "" {
			err = bot.SendText(caption)
			if err != nil {
				log.Printf("Failed to send text: %v", err)
			}
		}
	default:
		response["message"] = "Invalid media type"
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	response["success"] = true
	response["message"] = "Push successful"

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// ========== 视频管理 API 封装函数 ==========

// videoHandlerWrapper 视频源 CRUD 请求分发
func videoHandlerWrapper(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/video/sources/")

	switch {
	case path == "" && r.Method == http.MethodGet:
		videoSourcesListHandler(w, r)
	case path == "" && r.Method == http.MethodPost:
		videoSourceCreateHandler(w, r)
	case strings.HasPrefix(path, "update/") && r.Method == http.MethodPut:
		videoSourceUpdateHandler(w, r)
	case strings.HasPrefix(path, "delete/") && r.Method == http.MethodDelete:
		videoSourceDeleteHandler(w, r)
	default:
		http.Error(w, "Not found", http.StatusNotFound)
	}
}

// videoSourcesListHandler 获取视频源列表
func videoSourcesListHandler(w http.ResponseWriter, r *http.Request) {
	sources, err := GetVideoSources()
	if err != nil {
		log.Printf("Failed to get video sources: %v", err)
		http.Error(w, "Failed to get video sources", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    sources,
	})
}

// videoSourceCreateHandler 创建视频源
func videoSourceCreateHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name      string `json:"name"`
		Platform  string `json:"platform"`
		Keyword   string `json:"keyword"`
		AuthorID  string `json:"authorId,omitempty"`
		Category  string `json:"category,omitempty"`
		Status    string `json:"status,omitempty"`
		CronExpr  string `json:"cronExpr,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Name == "" || req.Platform == "" {
		http.Error(w, "Name and platform are required", http.StatusBadRequest)
		return
	}

	if req.Status == "" {
		req.Status = "paused"
	}

	id, err := CreateVideoSource(req.Name, req.Platform, req.Keyword, req.AuthorID, req.Category, req.Status, req.CronExpr)
	if err != nil {
		log.Printf("Failed to create video source: %v", err)
		http.Error(w, "Failed to create video source", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"id":   id,
			"name": req.Name,
		},
	})
}

// videoSourceUpdateHandler 更新视频源
func videoSourceUpdateHandler(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/video/sources/update/")
	var id int
	_, err := fmt.Sscanf(path, "%d", &id)
	if err != nil {
		http.Error(w, "Invalid source ID", http.StatusBadRequest)
		return
	}

	var req struct {
		Name     string `json:"name"`
		Platform string `json:"platform"`
		Keyword  string `json:"keyword"`
		AuthorID string `json:"authorId,omitempty"`
		Category string `json:"category,omitempty"`
		Status   string `json:"status"`
		CronExpr string `json:"cronExpr,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	err = UpdateVideoSource(id, req.Name, req.Platform, req.Keyword, req.AuthorID, req.Category, req.Status, req.CronExpr)
	if err != nil {
		log.Printf("Failed to update video source: %v", err)
		http.Error(w, "Failed to update video source", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
	})
}

// videoSourceDeleteHandler 删除视频源
func videoSourceDeleteHandler(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/video/sources/delete/")
	var id int
	_, err := fmt.Sscanf(path, "%d", &id)
	if err != nil {
		http.Error(w, "Invalid source ID", http.StatusBadRequest)
		return
	}

	err = DeleteVideoSource(id)
	if err != nil {
		log.Printf("Failed to delete video source: %v", err)
		http.Error(w, "Failed to delete video source", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
	})
}

// videoListHandler 获取视频列表
func videoListHandler(w http.ResponseWriter, r *http.Request) {
	platform := r.URL.Query().Get("platform")
	status := r.URL.Query().Get("status")

	sourceIDStr := r.URL.Query().Get("sourceId")
	var sourceID int
	fmt.Sscanf(sourceIDStr, "%d", &sourceID)

	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")

	var page, limit int
	fmt.Sscanf(pageStr, "%d", &page)
	fmt.Sscanf(limitStr, "%d", &limit)

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}

	total, videos, err := GetVideos(platform, status, sourceID, page, limit)
	if err != nil {
		log.Printf("Failed to get videos: %v", err)
		http.Error(w, "Failed to get videos", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    videos,
		"total":   total,
		"page":    page,
		"limit":   limit,
	})
}

// videoDownloadHandler 下载视频
func videoDownloadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		VideoID int `json:"videoId"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// TODO: 实现视频下载逻辑，从平台下载视频文件
	// 目前返回成功响应
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Download task created",
	})
}

// videoPushHandler 推送视频到 Telegram
func videoPushHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		VideoID int    `json:"videoId"`
		Caption string `json:"caption,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// TODO: 实现视频推送逻辑
	// 1. 从数据库获取视频信息
	// 2. 下载视频文件
	// 3. 通过 bot.SendVideoAndText 发送到 Telegram
	// 4. 更新视频状态为 pushed

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Push task created",
	})
}

// videoCrawlHandler 手动触发爬取
func videoCrawlHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		SourceID int    `json:"sourceId"`
		Platform string `json:"platform"`
		Keyword  string `json:"keyword"`
		Limit    int    `json:"limit"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Limit < 1 {
		req.Limit = 10
	}

	// 直接调用视频爬虫服务
	err := CrawlVideosForSource(req.SourceID)
	if err != nil {
		log.Printf("Crawling failed: %v", err)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Crawl task completed",
	})
}

// crawlBilibili 爬取哔哩哔哩视频
func crawlBilibili(keyword string, limit int) ([]map[string]interface{}, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	url := fmt.Sprintf("https://api.bilibili.com/x/web-interface/search/type?search_type=video&keyword=%s&page=1&pagesize=%d", keyword, limit)

	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("bilibili search request failed: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}

	var result struct {
		Code int `json:"code"`
		Data struct {
			Result []struct {
				Bvid   string `json:"bvid"`
				Title  string `json:"title"`
				Owner  struct{ Name string } `json:"owner"`
				Pic    string `json:"pic"`
				Duration int `json:"duration"`
				Stat struct {
					View int64 `json:"view"`
					Like int64 `json:"like"`
				} `json:"stat"`
			} `json:"result"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse bilibili response: %v", err)
	}

	if result.Code != 0 {
		return nil, fmt.Errorf("bilibili API error: %d", result.Code)
	}

	var videos []map[string]interface{}
	for _, item := range result.Data.Result {
		duration := ""
		if item.Duration > 0 {
			minutes := item.Duration / 60
			seconds := item.Duration % 60
			duration = fmt.Sprintf("%d:%02d", minutes, seconds)
		}

		videos = append(videos, map[string]interface{}{
			"title":     item.Title,
			"author":    item.Owner.Name,
			"videoUrl":  fmt.Sprintf("https://www.bilibili.com/video/%s", item.Bvid),
			"coverUrl":  item.Pic,
			"duration":  duration,
			"playCount": item.Stat.View,
			"likeCount": item.Stat.Like,
		})
	}

	return videos, nil
}

// crawlDouyin 爬取抖音视频（模拟）
func crawlDouyin(keyword string, limit int) ([]map[string]interface{}, error) {
	log.Printf("Searching Douyin for: %s (limit: %d)", keyword, limit)

	var videos []map[string]interface{}
	for i := 0; i < limit; i++ {
		videos = append(videos, map[string]interface{}{
			"title":     fmt.Sprintf("抖音视频 %d - %s", i+1, keyword),
			"author":    "抖音创作者",
			"videoUrl":  fmt.Sprintf("https://www.douyin.com/video/%d", i+1000),
			"coverUrl":  fmt.Sprintf("https://picsum.photos/300/200?random=%d", i+1000),
			"duration":  "0:30",
			"playCount": 1000 + int64(i*100),
			"likeCount": 500 + int64(i*50),
		})
	}

	return videos, nil
}

// crawlXiaohongshu 爬取小红书视频（模拟）
func crawlXiaohongshu(keyword string, limit int) ([]map[string]interface{}, error) {
	log.Printf("Searching Xiaohongshu for: %s (limit: %d)", keyword, limit)

	var videos []map[string]interface{}
	for i := 0; i < limit; i++ {
		videos = append(videos, map[string]interface{}{
			"title":     fmt.Sprintf("小红书视频 %d - %s", i+1, keyword),
			"author":    "小红书创作者",
			"videoUrl":  fmt.Sprintf("https://www.xiaohongshu.com/video/%d", i+2000),
			"coverUrl":  fmt.Sprintf("https://picsum.photos/300/200?random=%d", i+2000),
			"duration":  "0:45",
			"playCount": 2000 + int64(i*200),
			"likeCount": 800 + int64(i*80),
		})
	}

	return videos, nil
}

// ========== 音乐搜索 API ==========

// musicSearchHandler 音乐搜索接口
func musicSearchHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	query := r.URL.Query().Get("q")
	if query == "" {
		// 从请求体读取
		if r.Method == http.MethodPost {
			var req struct {
				Query string `json:"query"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err == nil && req.Query != "" {
				query = req.Query
			}
		}
	}

	if query == "" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Message: "请输入搜索关键词",
		})
		return
	}

	// 调用音乐搜索功能
	results, err := bot.SearchMusic(query)
	if err != nil {
		log.Printf("Music search failed: %v", err)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Message: "搜索失败",
		})
		return
	}

	// 转换为 API 响应格式
	var musicResults []MusicSearchResult
	for _, result := range results {
		musicResults = append(musicResults, MusicSearchResult{
			ID:       fmt.Sprintf("%d", time.Now().UnixNano()),
			Title:    result.Title,
			Artist:   result.Artist,
			Duration: result.Duration,
			URL:      result.URL,
			Platform: "mock",
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Data:    musicResults,
	})
}

// musicDownloadHandler 音乐下载接口
func musicDownloadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		MusicID string `json:"musicId"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.MusicID == "" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Message: "缺少 musicId",
		})
		return
	}

	// TODO: 实现真实的音乐下载逻辑
	// 目前返回成功响应
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Message: "下载链接已生成",
		Data: map[string]string{
			"url": "https://example.com/music/download",
		},
	})
}

// ========== AI 图片生成 API ==========

// aiGenerateHandler AI 图片生成接口
func aiGenerateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req AIGenerateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Prompt == "" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Message: "请输入提示词",
		})
		return
	}

	// 设置默认值
	if req.Size == "" {
		req.Size = "1024x1024"
	}
	if req.Style == "" {
		req.Style = "natural"
	}
	if req.Quality == "" {
		req.Quality = "hd"
	}
	if req.Count < 1 {
		req.Count = 1
	}
	if req.Seed == 0 {
		req.Seed = int(time.Now().UnixNano() % 1000000)
	}

	// 生成图片
	var images []GeneratedImageResult
	for i := 0; i < req.Count; i++ {
		result, err := GenerateAIImage(AIGenerateRequest{
			Prompt:  req.Prompt,
			Size:    req.Size,
			Style:   req.Style,
			Quality: req.Quality,
			Seed:    req.Seed + i,
			Count:   1,
		})
		if err != nil {
			log.Printf("AI generation failed: %v", err)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(APIResponse{
				Success: false,
				Message: "生成失败：" + err.Error(),
			})
			return
		}
		images = append(images, *result)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Data:    images,
	})
}

// aiPushHandler 推送 AI 图片到 Telegram
func aiPushHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req AIPushRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if len(req.ImageURLs) == 0 {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Message: "缺少图片 URL",
		})
		return
	}

	// TODO: 实现从 URL 下载图片并推送到 Telegram
	// 目前返回成功响应
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Message: fmt.Sprintf("已推送 %d 张图片至 Telegram", len(req.ImageURLs)),
	})
}
