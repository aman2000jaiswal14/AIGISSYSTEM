package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"runtime"
	"strings"
	"sync/atomic"
	"time"

	"gisserver/config"
	"gisserver/db"
	"gisserver/hub"
	"gisserver/services"

	"github.com/gorilla/websocket"
)

var (
	startTime    = time.Now()
	requestCount int64
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if config.AppConfig.AllowedOrigin == "*" || config.AppConfig.AllowedOrigin == "" {
			return true
		}
		return origin == config.AppConfig.AllowedOrigin
	},
}

func HandleHealth(w http.ResponseWriter, r *http.Request) {
	status := map[string]string{
		"status":   "healthy",
		"database": "online",
		"questdb":  "online",
		"time":     time.Now().Format(time.RFC3339),
	}

	if db.SQLDB == nil || db.SQLDB.Ping() != nil {
		status["database"] = "offline (fallback schema active)"
	}

	if db.GetQuestConn() == nil {
		status["questdb"] = "offline (ILP stream disconnected)"
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

func HandleFleet(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if db.SQLDB == nil || db.SQLDB.Ping() != nil {
		// Mock offline fallback response
		mockFleet := []map[string]interface{}{
			{"id": "uav-alpha", "name": "Scout UAV Alpha", "type": "UAV", "status": "Active", "metadata": map[string]string{"model": "Quadrotor X-1"}},
			{"id": "uav-beta", "name": "Patrol UAV Beta", "type": "UAV", "status": "Active", "metadata": map[string]string{"model": "FixedWing Falcon"}},
			{"id": "ugv-gamma", "name": "Ground Unit Gamma", "type": "UGV", "status": "Active", "metadata": map[string]string{"model": "Crawler Rover"}},
		}
		json.NewEncoder(w).Encode(mockFleet)
		return
	}

	rows, err := db.SQLDB.Query("SELECT id, name, type, status, metadata FROM fleet_entities")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var fleet []map[string]interface{}
	for rows.Next() {
		var id, name, ytype, status, metadataStr string
		if err := rows.Scan(&id, &name, &ytype, &status, &metadataStr); err != nil {
			continue
		}

		var metadata map[string]interface{}
		_ = json.Unmarshal([]byte(metadataStr), &metadata)

		fleet = append(fleet, map[string]interface{}{
			"id":       id,
			"name":     name,
			"type":     ytype,
			"status":   status,
			"metadata": metadata,
		})
	}

	json.NewEncoder(w).Encode(fleet)
}

func HandleTelemetryHistory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	entityID := r.URL.Query().Get("entity_id")
	if entityID == "" {
		http.Error(w, "Missing entity_id parameter", http.StatusBadRequest)
		return
	}

	questAvailable := db.GetQuestConn() != nil

	if questAvailable {
		query := fmt.Sprintf("SELECT timestamp, latitude, longitude, altitude, heading, speed, battery, status_msg FROM telemetry_logs WHERE entity_id='%s' ORDER BY timestamp ASC LIMIT 500", entityID)
		url := fmt.Sprintf("%s/exec?query=%s", config.AppConfig.QuestDBURL, strings.ReplaceAll(query, " ", "%20"))

		client := http.Client{Timeout: 2 * time.Second}
		resp, err := client.Get(url)
		if err == nil && resp.StatusCode == 200 {
			var result map[string]interface{}
			if err := json.NewDecoder(resp.Body).Decode(&result); err == nil {
				json.NewEncoder(w).Encode(result["dataset"])
				resp.Body.Close()
				return
			}
		}
		if resp != nil {
			resp.Body.Close()
		}
	}

	// Generate mock trajectory fallback
	history := services.GenerateMockHistory(entityID)
	json.NewEncoder(w).Encode(history)
}

func HandleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("handlers: WebSocket upgrade failed: %v", err)
		return
	}
	hub.ActiveHub.Register(conn)

	// Listen for closing events
	go func() {
		defer func() {
			hub.ActiveHub.Unregister(conn)
		}()
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				break
			}
		}
	}()
}

func HandleMetrics(w http.ResponseWriter, r *http.Request) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	stats := map[string]interface{}{
		"uptime_seconds": time.Since(startTime).Seconds(),
		"total_requests": atomic.LoadInt64(&requestCount),
		"memory_alloc_mb": float64(m.Alloc) / 1024 / 1024,
		"sys_memory_mb":   float64(m.Sys) / 1024 / 1024,
		"num_goroutines":  runtime.NumGoroutine(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&requestCount, 1)

		origin := config.AppConfig.AllowedOrigin
		if origin == "" {
			origin = "*"
		}
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Access-Control-Allow-Headers, Authorization, X-Requested-With, Range")
		w.Header().Set("Access-Control-Expose-Headers", "Content-Range, Content-Length, Accept-Ranges")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}
