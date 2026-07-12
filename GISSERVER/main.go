package main

import (
	"log"
	"net/http"

	"gisserver/config"
	"gisserver/db"
	"gisserver/handlers"
	"gisserver/hub"
	"gisserver/services"
)

func main() {
	log.Println("Starting High-Performance GIS & Telemetry Server...")

	// 1. Load configuration variables
	config.LoadConfig()

	// 2. Initialize WebSocket Hub
	hub.InitHub()

	// 3. Initialize SQL & QuestDB connection pools
	db.InitPostgres()
	db.InitQuestDB()
	defer db.Close()

	// 4. Start background flight simulators
	services.StartTelemetrySimulator()

	// 5. Build Routing Table
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handlers.HandleHealth)
	mux.HandleFunc("/api/fleet", handlers.HandleFleet)
	mux.HandleFunc("/api/telemetry/history", handlers.HandleTelemetryHistory)
	mux.HandleFunc("/api/metrics", handlers.HandleMetrics)
	mux.HandleFunc("/telemetry/ws", handlers.HandleWS)

	// Static map tiler pipeline endpoint
	tileHandler := http.StripPrefix("/tiles/", http.FileServer(http.Dir(config.AppConfig.TileDir)))
	mux.Handle("/tiles/", handlers.CORSMiddleware(tileHandler))

	// CORS wrapper
	handler := handlers.CORSMiddleware(mux)

	// 6. Listen & Serve
	serverAddr := ":" + config.AppConfig.Port
	log.Printf("GISSERVER running on HTTP port %s (Tiles served from: %s)", config.AppConfig.Port, config.AppConfig.TileDir)
	if err := http.ListenAndServe(serverAddr, handler); err != nil {
		log.Fatalf("Server startup failed: %v", err)
	}
}
