package models

import "time"

type Document struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	FileName  string    `json:"file_name"`
	Size      int64     `json:"size"`
	Uploaded  time.Time `json:"uploaded_at"`
	Chunks    []Chunk   `json:"-"`
}

type Chunk struct {
	ID        string    `json:"id"`
	DocID     string    `json:"doc_id"`
	Text      string    `json:"text"`
	Embedding []float64 `json:"-"`
}

type ChatRequest struct {
	Message string `json:"message"`
}

type ChatResponse struct {
	Response string   `json:"response"`
	Sources  []string `json:"sources"`
}
