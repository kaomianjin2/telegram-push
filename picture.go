package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

// AIService AI 图片生成服务接口
type AIService interface {
	GenerateImage(prompt string, options AIGenerateOptions) (*GeneratedImageResult, error)
}

// AIGenerateOptions AI 生成参数
type AIGenerateOptions struct {
	Size    string `json:"size"`
	Style   string `json:"style"`
	Quality string `json:"quality"`
	Seed    int    `json:"seed"`
}

// GeneratedImageResult AI 生成结果（带扩展字段）
type GeneratedImageResult struct {
	ID        string `json:"id"`
	URL       string `json:"url"`
	Blob      []byte `json:"-"` // 用于存储实际的图片数据
	Seed      int    `json:"seed"`
	Size      string `json:"size"`
	Prompt    string `json:"prompt"`
	CreatedAt int64  `json:"created_at"`
}

// GeneratedImageStore 已生成图片的存储
type GeneratedImageStore struct {
	images map[string]*GeneratedImageResult
}

var aiStore = &GeneratedImageStore{
	images: make(map[string]*GeneratedImageResult),
}

// GetAIService 获取配置的 AI 服务
func GetAIService() AIService {
	service := os.Getenv("AI_SERVICE")
	if service == "" {
		service = "mock" // 默认使用 mock 服务
	}

	switch service {
	case "wenxin":
		return NewWenxinService()
	case "dalle":
		return NewDALLEService()
	default:
		return NewMockAIService()
	}
}

// MockAIService 模拟 AI 服务（开发/测试时使用）
type MockAIService struct{}

func NewMockAIService() *MockAIService {
	return &MockAIService{}
}

func (m *MockAIService) GenerateImage(prompt string, opts AIGenerateOptions) (*GeneratedImageResult, error) {
	log.Printf("[Mock AI] Generating image for prompt: %s", prompt)

	// 模拟 API 调用延迟
	time.Sleep(1500 * time.Millisecond)

	// 根据 seed 生成确定的随机图片 URL
	sizeParts := strings.Split(opts.Size, "x")
	width := 1024
	height := 1024
	if len(sizeParts) == 2 {
		fmt.Sscanf(sizeParts[0], "%d", &width)
		fmt.Sscanf(sizeParts[1], "%d", &height)
	}

	result := &GeneratedImageResult{
		ID:        fmt.Sprintf("ai_%d", time.Now().UnixNano()),
		URL:       fmt.Sprintf("https://picsum.photos/seed/%d/%d/%d", opts.Seed, width, height),
		Seed:      opts.Seed,
		Size:      opts.Size,
		Prompt:    prompt,
		CreatedAt: time.Now().Unix(),
	}

	aiStore.images[result.ID] = result

	return result, nil
}

// WenxinService 文心一言 AI 服务
type WenxinService struct {
	APIKey     string
	SecretKey  string
	AccessToken string
}

func NewWenxinService() *WenxinService {
	return &WenxinService{
		APIKey:     os.Getenv("AI_WENXIN_API_KEY"),
		SecretKey:  os.Getenv("AI_WENXIN_SECRET_KEY"),
	}
}

func (w *WenxinService) getAccessToken() (string, error) {
	if w.AccessToken != "" {
		return w.AccessToken, nil
	}

	url := fmt.Sprintf("https://aip.baidubce.com/oauth/2.0/token?grant_type=client_credentials&client_id=%s&client_secret=%s", w.APIKey, w.SecretKey)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return "", fmt.Errorf("failed to get access token: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var result struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		Error       string `json:"error"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("failed to parse access token response: %w", err)
	}

	if result.Error != "" {
		return "", fmt.Errorf("wenxin api error: %s", result.Error)
	}

	w.AccessToken = result.AccessToken
	return result.AccessToken, nil
}

func (w *WenxinService) GenerateImage(prompt string, opts AIGenerateOptions) (*GeneratedImageResult, error) {
	accessToken, err := w.getAccessToken()
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("https://aip.baidubce.com/rpc/2.0/ai_custom/v1/wenxinworkshop/text2image/online_contest?access_token=%s", accessToken)

	// 映射风格参数
	styleMap := map[string]string{
		"realistic": "realistic",
		"anime":     "anime",
		"abstract":  "abstract",
		"vivid":     "vivid",
		"natural":   "default",
	}
	style := styleMap[opts.Style]
	if style == "" {
		style = "default"
	}

	reqBody := map[string]interface{}{
		"prompt":   prompt,
		"size":     opts.Size,
		"style":    style,
		"quality":  opts.Quality,
		"seed":     opts.Seed,
		"n":        1,
	}

	bodyBytes, _ := json.Marshal(reqBody)

	client := &http.Client{Timeout: 60 * time.Second}
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request to wenxin: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var result struct {
		LogID       string `json:"log_id"`
		ErrorCode   int    `json:"error_code"`
		ErrorMsg    string `json:"error_msg"`
		Result      []struct {
			URL string `json:"url"`
			CssURL string `json:"css_url"`
		} `json:"result"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse wenxin response: %w", err)
	}

	if result.ErrorCode != 0 {
		return nil, fmt.Errorf("wenxin api error: %d - %s", result.ErrorCode, result.ErrorMsg)
	}

	if len(result.Result) == 0 {
		return nil, fmt.Errorf("no image generated")
	}

	generatedResult := &GeneratedImageResult{
		ID:        fmt.Sprintf("wenxin_%d", time.Now().UnixNano()),
		URL:       result.Result[0].URL,
		Seed:      opts.Seed,
		Size:      opts.Size,
		Prompt:    prompt,
		CreatedAt: time.Now().Unix(),
	}

	aiStore.images[generatedResult.ID] = generatedResult

	return generatedResult, nil
}

// DALLEService OpenAI DALL-E 服务
type DALLEService struct {
	APIKey string
	BaseURL string
}

func NewDALLEService() *DALLEService {
	baseURL := os.Getenv("DALLE_BASE_URL")
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}

	return &DALLEService{
		APIKey:  os.Getenv("AI_DALLE_API_KEY"),
		BaseURL: baseURL,
	}
}

func (d *DALLEService) GenerateImage(prompt string, opts AIGenerateOptions) (*GeneratedImageResult, error) {
	url := fmt.Sprintf("%s/images/generations", d.BaseURL)

	// 映射尺寸参数
	sizeMap := map[string]string{
		"512x512":    "512x512",
		"1024x1024":  "1024x1024",
		"1024x768":   "1024x768",
		"768x1024":   "768x1024",
	}
	dalleSize := sizeMap[opts.Size]
	if dalleSize == "" {
		dalleSize = "1024x1024"
	}

	reqBody := map[string]interface{}{
		"model":  "dall-e-3",
		"prompt": prompt,
		"n":      1,
		"size":   dalleSize,
	}

	bodyBytes, _ := json.Marshal(reqBody)

	client := &http.Client{Timeout: 120 * time.Second}
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", d.APIKey))

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request to dalle: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var result struct {
		Created int64 `json:"created"`
		Data    []struct {
			URL string `json:"url"`
		} `json:"data"`
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse dalle response: %w", err)
	}

	if result.Error.Message != "" {
		return nil, fmt.Errorf("dalle api error: %s", result.Error.Message)
	}

	if len(result.Data) == 0 {
		return nil, fmt.Errorf("no image generated")
	}

	generatedResult := &GeneratedImageResult{
		ID:        fmt.Sprintf("dalle_%d", time.Now().UnixNano()),
		URL:       result.Data[0].URL,
		Seed:      opts.Seed,
		Size:      opts.Size,
		Prompt:    prompt,
		CreatedAt: result.Created,
	}

	aiStore.images[generatedResult.ID] = generatedResult

	return generatedResult, nil
}

// GenerateAIImage 生成 AI 图片的主函数
func GenerateAIImage(request AIGenerateRequest) (*GeneratedImageResult, error) {
	service := GetAIService()

	opts := AIGenerateOptions{
		Size:    request.Size,
		Style:   request.Style,
		Quality: request.Quality,
		Seed:    request.Seed,
	}

	if opts.Size == "" {
		opts.Size = "1024x1024"
	}
	if opts.Style == "" {
		opts.Style = "natural"
	}
	if opts.Quality == "" {
		opts.Quality = "hd"
	}
	if opts.Seed == 0 {
		opts.Seed = int(time.Now().UnixNano() % 1000000)
	}

	return service.GenerateImage(request.Prompt, opts)
}

// GetGeneratedImage 获取已生成的图片
func GetGeneratedImage(id string) (*GeneratedImageResult, bool) {
	img, exists := aiStore.images[id]
	return img, exists
}

// ComputeHMAC 计算 HMAC 签名（用于 API 安全）
func ComputeHMAC(message, secret string) string {
	key := []byte(secret)
	h := hmac.New(sha256.New, key)
	h.Write([]byte(message))
	return hex.EncodeToString(h.Sum(nil))
}