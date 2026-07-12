package config

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

type Config struct {
	Port            string
	QdrantHost      string
	QdrantHTTPPort  string
	QdrantGRPCPort  string
	LlamaAPIURL     string
	LLMModel        string
	UploadDir       string
	VectorDimension int
}

var AppConfig Config

func LoadConfig() {
	AppConfig = Config{
		Port:            "7420",
		QdrantHost:      "localhost",
		QdrantHTTPPort:  "7470",
		QdrantGRPCPort:  "7471",
		LlamaAPIURL:     "http://localhost:11434/v1",
		LLMModel:        "qwen2.5-coder:1.5b",
		UploadDir:       "./uploads",
		VectorDimension: 384,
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
		case "QDRANT_HOST":
			AppConfig.QdrantHost = val
		case "QDRANT_HTTP_PORT":
			AppConfig.QdrantHTTPPort = val
		case "QDRANT_GRPC_PORT":
			AppConfig.QdrantGRPCPort = val
		case "LLAMA_API_URL":
			AppConfig.LlamaAPIURL = val
		case "LLM_MODEL":
			AppConfig.LLMModel = val
		case "UPLOAD_DIR":
			AppConfig.UploadDir = val
		case "VECTOR_DIMENSION":
			var d int
			if _, err := fmt.Sscanf(val, "%d", &d); err == nil {
				AppConfig.VectorDimension = d
			}
		}
	}
}
