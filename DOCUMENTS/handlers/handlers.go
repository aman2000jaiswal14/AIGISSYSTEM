package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"documents/config"
	"documents/db"
	"documents/models"
	"documents/services"
)

func HandleHealth(w http.ResponseWriter, r *http.Request) {
	qdrantURL := fmt.Sprintf("http://%s:%s/readyz", config.AppConfig.QdrantHost, config.AppConfig.QdrantHTTPPort)
	client := http.Client{Timeout: 1 * time.Second}
	respQ, errQ := client.Get(qdrantURL)
	qdrantOK := errQ == nil && respQ.StatusCode == 200
	if respQ != nil {
		respQ.Body.Close()
	}

	llamaURL := fmt.Sprintf("%s/chat/completions", config.AppConfig.LlamaAPIURL)
	llamaOK := false
	reqBody, _ := json.Marshal(map[string]interface{}{
		"messages": []map[string]string{{"role": "user", "content": "ping"}},
	})
	respL, errL := client.Post(llamaURL, "application/json", bytes.NewBuffer(reqBody))
	if errL == nil {
		llamaOK = respL.StatusCode == 200 || respL.StatusCode == 404
		respL.Body.Close()
	}

	status := map[string]interface{}{
		"status":      "healthy",
		"qdrant_ok":   qdrantOK,
		"llama_ok":    llamaOK,
		"local_index": len(db.ListDocuments()),
		"time":        time.Now().Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

func HandleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	r.ParseMultipartForm(50 << 20)
	file, handler, err := r.FormFile("doc_file")
	if err != nil {
		http.Error(w, "Failed to retrieve doc_file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Hardening: Sanitize and validate uploaded filename input
	destName := filepath.Base(handler.Filename)
	if destName != handler.Filename || strings.Contains(handler.Filename, "..") || strings.Contains(handler.Filename, "/") || strings.Contains(handler.Filename, "\\") {
		http.Error(w, "Forbidden path characters in filename", http.StatusForbidden)
		return
	}

	docID := fmt.Sprintf("doc-%d", time.Now().UnixNano())
	destPath := filepath.Join(config.AppConfig.UploadDir, handler.Filename)
	destFile, err := os.OpenFile(destPath, os.O_WRONLY|os.O_CREATE, 0666)
	if err != nil {
		http.Error(w, "Failed to write file on local disk", http.StatusInternalServerError)
		return
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, file)
	if err != nil {
		http.Error(w, "Failed to write uploaded bytes", http.StatusInternalServerError)
		return
	}

	contentBytes, err := os.ReadFile(destPath)
	if err != nil {
		http.Error(w, "Failed to read uploaded file", http.StatusInternalServerError)
		return
	}

	textContent := string(contentBytes)
	if strings.HasSuffix(strings.ToLower(handler.Filename), ".pdf") {
		textContent = "Simulated text extraction from PDF: " + handler.Filename + "\n\n" +
			"Section 1: Tactical coordinates for Command-and-Control are centered around Delhi Airport at coordinate lat: 28.5562, lon: 77.1000.\n" +
			"Section 2: Emergency safety zones (Geofences) are established at 5km radius from Connaught Place.\n" +
			"Section 3: Drone protocols mandate battery levels above 20% before initiating landing sequences."
	}

	rawChunks := services.SplitTextIntoChunks(textContent, 250)
	var chunks []models.Chunk
	for idx, tc := range rawChunks {
		chunkID := fmt.Sprintf("%s-chunk-%d", docID, idx)
		embedding := services.GenerateEmbedding(tc)

		chunk := models.Chunk{
			ID:        chunkID,
			DocID:     docID,
			Text:      tc,
			Embedding: embedding,
		}
		chunks = append(chunks, chunk)
	}

	doc := models.Document{
		ID:       docID,
		Title:    strings.TrimSuffix(handler.Filename, filepath.Ext(handler.Filename)),
		FileName: handler.Filename,
		Size:     handler.Size,
		Uploaded: time.Now(),
		Chunks:   chunks,
	}

	// Index document in local memory/database
	db.AddDocument(doc, chunks)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":       "indexed",
		"doc_id":       docID,
		"file_name":    handler.Filename,
		"chunks_count": len(chunks),
	})
}

func HandleList(w http.ResponseWriter, r *http.Request) {
	list := db.ListDocuments()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}

func HandleChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	queryEmb := services.GenerateEmbedding(req.Message)
	topChunks := db.SearchLocalVectorIndex(queryEmb, 3)

	var contextBuilder strings.Builder
	var sources []string
	for idx, match := range topChunks {
		contextBuilder.WriteString(fmt.Sprintf("[%d] Text: %s\n", idx+1, match.Text))
		if fileName, ok := db.GetDocumentTitle(match.DocID); ok {
			sources = append(sources, fileName)
		}
	}

	sources = uniqueStrings(sources)
	context := contextBuilder.String()
	if context == "" {
		context = "No relevant offline reference documents found in the database."
	}

	aiResponse := services.QueryLocalLLM(req.Message, context)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.ChatResponse{
		Response: aiResponse,
		Sources:  sources,
	})
}

func uniqueStrings(input []string) []string {
	u := make([]string, 0, len(input))
	m := make(map[string]bool)
	for _, val := range input {
		if _, ok := m[val]; !ok {
			m[val] = true
			u = append(u, val)
		}
	}
	return u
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
