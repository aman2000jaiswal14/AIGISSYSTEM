package config

import (
	"bufio"
	"log"
	"os"
	"strings"
)

type Config struct {
	Port          string
	RawDataDir    string
	OutputTileDir string
}

var AppConfig Config

func LoadConfig() {
	AppConfig = Config{
		Port:          "7430",
		RawDataDir:    "./raw_input",
		OutputTileDir: "./tiles",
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
		case "RAW_DATA_DIR":
			AppConfig.RawDataDir = val
		case "OUTPUT_TILE_DIR":
			AppConfig.OutputTileDir = val
		}
	}
}
