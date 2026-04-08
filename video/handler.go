package video

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

// Handler 视频管理处理器
type Handler struct {
	database *Database
	scheduler *Scheduler
}

// NewHandler 创建视频管理处理器
func NewHandler(database *Database, scheduler *Scheduler) *Handler {
	return &Handler{
		database: database,
		scheduler: scheduler,
	}
}

// HandleCreateSource 处理创建视频源请求
func (h *Handler) HandleCreateSource(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var source VideoSource
	if err := json.NewDecoder(r.Body).Decode(&source); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// 设置默认值
	if source.Status == "" {
		source.Status = "active"
	}
	source.CreatedAt = time.Now()
	source.UpdatedAt = time.Now()

	if err := h.database.CreateVideoSource(&source); err != nil {
		http.Error(w, "Failed to create video source", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Video source created successfully",
		"data":    source,
	})
}

// HandleGetSources 处理获取视频源列表请求
func (h *Handler) HandleGetSources(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 解析查询参数
	filter := make(map[string]interface{})
	if platform := r.URL.Query().Get("platform"); platform != "" {
		filter["platform"] = platform
	}
	if status := r.URL.Query().Get("status"); status != "" {
		filter["status"] = status
	}

	sources, err := h.database.GetVideoSources(filter)
	if err != nil {
		http.Error(w, "Failed to get video sources", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Sources retrieved successfully",
		"data":    sources,
	})
}

// HandleGetSource 处理获取单个视频源请求
func (h *Handler) HandleGetSource(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 从 URL 参数获取 ID
	idStr := r.URL.Path[len("/api/video/source/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid source ID", http.StatusBadRequest)
		return
	}

	source, err := h.database.GetVideoSource(id)
	if err != nil {
		http.Error(w, "Failed to get video source", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Source retrieved successfully",
		"data":    source,
	})
}

// HandleUpdateSource 处理更新视频源请求
func (h *Handler) HandleUpdateSource(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 从 URL 参数获取 ID
	idStr := r.URL.Path[len("/api/video/source/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid source ID", http.StatusBadRequest)
		return
	}

	var source VideoSource
	if err := json.NewDecoder(r.Body).Decode(&source); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	source.ID = id
	source.UpdatedAt = time.Now()

	if err := h.database.UpdateVideoSource(&source); err != nil {
		http.Error(w, "Failed to update video source", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Video source updated successfully",
		"data":    source,
	})
}

// HandleDeleteSource 处理删除视频源请求
func (h *Handler) HandleDeleteSource(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 从 URL 参数获取 ID
	idStr := r.URL.Path[len("/api/video/source/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid source ID", http.StatusBadRequest)
		return
	}

	if err := h.database.DeleteVideoSource(id); err != nil {
		http.Error(w, "Failed to delete video source", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Video source deleted successfully",
	})
}

// HandleGetVideos 处理获取视频列表请求
func (h *Handler) HandleGetVideos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 解析查询参数
	filter := make(map[string]interface{})
	if platform := r.URL.Query().Get("platform"); platform != "" {
		filter["platform"] = platform
	}
	if status := r.URL.Query().Get("status"); status != "" {
		filter["status"] = status
	}
	if sourceID := r.URL.Query().Get("source_id"); sourceID != "" {
		filter["source_id"] = sourceID
	}

	page := 1
	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil {
			page = p
		}
	}

	limit := 20
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	offset := (page - 1) * limit

	videos, err := h.database.GetVideos(filter, offset, limit)
	if err != nil {
		http.Error(w, "Failed to get videos", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Videos retrieved successfully",
		"data":    videos,
	})
}

// HandleDownloadVideo 处理视频下载请求
func (h *Handler) HandleDownloadVideo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// TODO: 实现视频下载逻辑
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"message": "Not implemented yet",
	})
}

// HandlePushVideo 处理视频推送请求
func (h *Handler) HandlePushVideo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// TODO: 实现视频推送逻辑
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"message": "Not implemented yet",
	})
}

// HandleCrawlNow 处理手动触发采集请求
func (h *Handler) HandleCrawlNow(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// TODO: 实现手动采集逻辑
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"message": "Not implemented yet",
	})
}