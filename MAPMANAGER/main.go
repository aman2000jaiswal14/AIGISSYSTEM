package main

import (
	"log"
	"net/http"
	"os"

	"mapmanager/config"
	"mapmanager/handlers"
)

func main() {
	log.Println("Starting Map Manager & Optimizer Service...")

	// 1. Load Configurations
	config.LoadConfig()

	// 2. Scaffold working directories
	if err := os.MkdirAll(config.AppConfig.RawDataDir, 0755); err != nil {
		log.Fatalf("Failed to create raw input directory: %v", err)
	}
	if err := os.MkdirAll(config.AppConfig.OutputTileDir, 0755); err != nil {
		log.Fatalf("Failed to create output tiles directory: %v", err)
	}

	// 3. Define routes
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handlers.HandleHealth)
	mux.HandleFunc("/api/compile", handlers.HandleCompile)
	mux.HandleFunc("/api/list", handlers.HandleList)
	mux.HandleFunc("/api/upload", handlers.HandleUpload)

	handler := handlers.CORSMiddleware(mux)

	// 4. Start Server
	serverAddr := ":" + config.AppConfig.Port
	log.Printf("MAPMANAGER running on HTTP port %s", config.AppConfig.Port)
	if err := http.ListenAndServe(serverAddr, handler); err != nil {
		log.Fatalf("Server startup failed: %v", err)
	}
}
