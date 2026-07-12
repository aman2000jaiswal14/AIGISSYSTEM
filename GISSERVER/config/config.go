package config

import (
	"bufio"
	"log"
	"os"
	"strings"
)

type Config struct {
	Port           string
	PostgresURL    string
	QuestDBURL     string
	QuestDBILPPort string
	TileDir        string
	AllowedOrigin  string
}

var AppConfig Config

func LoadConfig() {
	// Set default values
	AppConfig = Config{
		Port:           "7410",
		PostgresURL:    "postgres://gis_user:gis_pass@localhost:7450/gis_db?sslmode=disable",
		QuestDBURL:     "http://localhost:7460",
		QuestDBILPPort: "7461",
		TileDir:        "../MAPMANAGER/tiles",
		AllowedOrigin:  "*",
	}

	file, err := os.Open(".env")
	if err != nil {
		log.Println("config: No .env file found, using defaults.")
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "#") || !strings.Contains(line, "=") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])

		switch key {
		case "PORT":
			AppConfig.Port = val
		case "POSTGRES_URL":
			AppConfig.PostgresURL = val
		case "QUESTDB_URL":
			AppConfig.QuestDBURL = val
		case "QUESTDB_ILP_PORT":
			AppConfig.QuestDBILPPort = val
		case "TILE_DIR":
			AppConfig.TileDir = val
		case "ALLOWED_ORIGIN":
			AppConfig.AllowedOrigin = val
		}
	}

	// Create tile directory if not exists
	if err := os.MkdirAll(AppConfig.TileDir, 0755); err != nil {
		log.Printf("config warning: Failed to create tile directory: %v", err)
	}
}
