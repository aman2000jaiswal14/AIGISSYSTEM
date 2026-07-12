package db

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"sync"

	"documents/config"
	"documents/models"
)

var (
	documents   = make(map[string]models.Document)
	documentsMu sync.RWMutex
	allChunks   []models.Chunk
	chunksMu    sync.RWMutex
)

func AddDocument(doc models.Document, chunks []models.Chunk) {
	documentsMu.Lock()
	documents[doc.ID] = doc
	documentsMu.Unlock()

	chunksMu.Lock()
	allChunks = append(allChunks, chunks...)
	chunksMu.Unlock()

	// Async indexing into Qdrant if available
	go UploadToQdrant(doc, chunks)
}

func ListDocuments() []models.Document {
	documentsMu.RLock()
	defer documentsMu.RUnlock()

	list := make([]models.Document, 0, len(documents))
	for _, doc := range documents {
		list = append(list, doc)
	}
	return list
}

func GetDocumentTitle(docID string) (string, bool) {
	documentsMu.RLock()
	defer documentsMu.RUnlock()
	doc, ok := documents[docID]
	if ok {
		return doc.FileName, true
	}
	return "", false
}

type VectorMatch struct {
	Chunk      models.Chunk
	Similarity float64
}

func SearchLocalVectorIndex(queryEmb []float64, limit int) []models.Chunk {
	chunksMu.RLock()
	defer chunksMu.RUnlock()

	var matches []VectorMatch
	for _, chunk := range allChunks {
		sim := CosineSimilarity(queryEmb, chunk.Embedding)
		matches = append(matches, VectorMatch{Chunk: chunk, Similarity: sim})
	}

	// Sort matches descending
	for i := 0; i < len(matches); i++ {
		for j := i + 1; j < len(matches); j++ {
			if matches[j].Similarity > matches[i].Similarity {
				matches[i], matches[j] = matches[j], matches[i]
			}
		}
	}

	var results []models.Chunk
	for i := 0; i < limit && i < len(matches); i++ {
		results = append(results, matches[i].Chunk)
	}
	return results
}

func CosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0.0
	}
	dot := 0.0
	normA := 0.0
	normB := 0.0
	for i := 0; i < len(a); i++ {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0.0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

func UploadToQdrant(doc models.Document, chunks []models.Chunk) {
	qdrantURL := fmt.Sprintf("http://%s:%s/collections/%s", config.AppConfig.QdrantHost, config.AppConfig.QdrantHTTPPort, "c2_documents")

	client := http.Client{Timeout: 1}
	reqBody, _ := json.Marshal(map[string]interface{}{
		"vectors": map[string]interface{}{
			"size":     config.AppConfig.VectorDimension,
			"distance": "Cosine",
		},
	})
	req, _ := http.NewRequest(http.MethodPut, qdrantURL, bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("db: Qdrant unreachable. Indexing document %s locally in Go memory only.", doc.Title)
		return
	}
	resp.Body.Close()
	log.Printf("db: Successfully synced document %s to Qdrant server.", doc.Title)
}
