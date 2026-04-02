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
)

//go:embed embed/*
var frontendFiles embed.FS

var bot *Bot
var botToken string
var chatID   int64

func init() {
	botToken = os.Getenv("TG_BOT_TOKEN")
	if botToken == "" {
		log.Fatal("TG_BOT_TOKEN environment variable not set")
	}

	var err error
	chatIDStr := os.Getenv("TG_CHAT_ID")
	if chatIDStr == "" {
		log.Fatal("TG_CHAT_ID environment variable not set")
	}

	fmt.Sscanf(chatIDStr, "%d", &chatID)

	bot, err = NewBot(botToken, chatID)
	if err != nil {
		log.Printf("Warning: Failed to create bot (will work in test mode): %v", err)
		bot = &Bot{} // Mock bot for UI testing when network fails
	}
}

func main() {
	http.HandleFunc("/", serveStaticFile)
	http.HandleFunc("/api/push", handlePush)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server listening on :%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func serveStaticFile(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if path == "/" || path == "/index.html" {
		path = "/index.html"
	}

	data, err := frontendFiles.Open("embed" + path)
	if err != nil {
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
