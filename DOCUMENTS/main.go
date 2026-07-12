package main

import (
	"log"
	"net/http"
	"os"

	"documents/config"
	"documents/handlers"
)

func main() {
	log.Println("Starting DOCUMENTS Management & Offline RAG Server...")

	// 1. Load configuration flags
	config.LoadConfig()

	// 2. Scaffold working directories
	if err := os.MkdirAll(config.AppConfig.UploadDir, 0755); err != nil {
		log.Fatalf("Failed to create upload directory: %v", err)
	}

	// 3. Define routes
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handlers.HandleHealth)
	mux.HandleFunc("/api/documents/upload", handlers.HandleUpload)
	mux.HandleFunc("/api/documents/list", handlers.HandleList)
	mux.HandleFunc("/api/documents/chat", handlers.HandleChat)

	handler := handlers.CORSMiddleware(mux)

	// 4. Start Server
	serverAddr := ":" + config.AppConfig.Port
	log.Printf("DOCUMENTS Service running on HTTP port %s (Uploads stored in: %s)", config.AppConfig.Port, config.AppConfig.UploadDir)
	if err := http.ListenAndServe(serverAddr, handler); err != nil {
		log.Fatalf("Server startup failed: %v", err)
	}
}
