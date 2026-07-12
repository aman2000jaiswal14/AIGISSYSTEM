package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"mapmanager/config"
	"mapmanager/services"
)

type CompileRequest struct {
	FileName string `json:"file_name"`
	Type     string `json:"type"`
	LayerID  string `json:"layer_id"`
}

func HandleHealth(w http.ResponseWriter, r *http.Request) {
	_, errGdal := exec.LookPath("gdalinfo")
	_, errTippe := exec.LookPath("tippecanoe")
	_, errPmtiles := exec.LookPath("pmtiles")

	status := map[string]interface{}{
		"status":          "healthy",
		"gdal_installed":  errGdal == nil,
		"tippecanoe_ok":   errTippe == nil,
		"pmtiles_cli_ok":  errPmtiles == nil,
		"raw_input_dir":   config.AppConfig.RawDataDir,
		"output_tile_dir": config.AppConfig.OutputTileDir,
		"time":            time.Now().Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

func HandleCompile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CompileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Hardening: Sanitize and validate filename input against path traversal
	cleanFile := filepath.Base(req.FileName)
	if cleanFile != req.FileName || strings.Contains(req.FileName, "..") || strings.Contains(req.FileName, "/") || strings.Contains(req.FileName, "\\") {
		http.Error(w, "Forbidden path characters in filename", http.StatusForbidden)
		return
	}

	outputPath, status := services.CompileMap(req.FileName, req.Type, req.LayerID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":      status,
		"layer_id":    req.LayerID,
		"output_file": outputPath,
		"message":     "Map compilation process finished.",
	})
}

func HandleList(w http.ResponseWriter, r *http.Request) {
	files, err := os.ReadDir(config.AppConfig.OutputTileDir)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var layers []string
	for _, f := range files {
		if strings.HasSuffix(f.Name(), ".pmtiles") || strings.HasSuffix(f.Name(), ".mbtiles") {
			layers = append(layers, f.Name())
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(layers)
}

func HandleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// Limit to 200MB file uploads
	r.ParseMultipartForm(200 << 20)
	file, handler, err := r.FormFile("map_file")
	if err != nil {
		http.Error(w, "Failed to retrieve map_file from payload", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Hardening: Sanitize and validate uploaded filename input
	destName := filepath.Base(handler.Filename)
	if destName != handler.Filename || strings.Contains(handler.Filename, "..") || strings.Contains(handler.Filename, "/") || strings.Contains(handler.Filename, "\\") {
		http.Error(w, "Forbidden path characters in filename", http.StatusForbidden)
		return
	}

	destPath := filepath.Join(config.AppConfig.RawDataDir, handler.Filename)
	destFile, err := os.OpenFile(destPath, os.O_WRONLY|os.O_CREATE, 0666)
	if err != nil {
		http.Error(w, "Failed to write file on local disk", http.StatusInternalServerError)
		return
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, file)
	if err != nil {
		http.Error(w, "Failed to copy uploaded bytes", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "uploaded",
		"file_name": handler.Filename,
		"path":      destPath,
		"size":      handler.Size,
	})
}

func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Access-Control-Allow-Headers, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}
