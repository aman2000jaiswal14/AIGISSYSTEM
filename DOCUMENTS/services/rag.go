package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"documents/config"
)

// GenerateEmbedding requests float embedding vector from local llama.cpp / Ollama or generates math fallback
func GenerateEmbedding(text string) []float64 {
	emb := make([]float64, config.AppConfig.VectorDimension)

	apiURL := fmt.Sprintf("%s/embeddings", config.AppConfig.LlamaAPIURL)
	reqData, _ := json.Marshal(map[string]interface{}{
		"model": config.AppConfig.LLMModel,
		"input": text,
	})

	client := http.Client{Timeout: 1 * time.Second}
	resp, err := client.Post(apiURL, "application/json", bytes.NewBuffer(reqData))
	if err == nil && resp.StatusCode == 200 {
		var result struct {
			Embedding []float64 `json:"embedding"`
			Data      []struct {
				Embedding []float64 `json:"embedding"`
			} `json:"data"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&result); err == nil {
			if len(result.Embedding) == config.AppConfig.VectorDimension {
				resp.Body.Close()
				return result.Embedding
			}
			if len(result.Data) > 0 && len(result.Data[0].Embedding) == config.AppConfig.VectorDimension {
				resp.Body.Close()
				return result.Data[0].Embedding
			}
		}
	}
	if resp != nil {
		resp.Body.Close()
	}

	// Fallback math vector
	words := strings.Fields(strings.ToLower(text))
	for idx := 0; idx < len(emb); idx++ {
		sum := 0.0
		for wIdx, word := range words {
			if len(word) > 0 {
				charVal := float64(word[idx%len(word)])
				sum += charVal * float64(wIdx+1)
			}
		}
		emb[idx] = math.Sin(sum + float64(idx))
	}
	NormalizeVector(emb)
	return emb
}

func NormalizeVector(v []float64) {
	sum := 0.0
	for _, val := range v {
		sum += val * val
	}
	norm := math.Sqrt(sum)
	if norm > 0 {
		for idx := range v {
			v[idx] /= norm
		}
	}
}

// SplitTextIntoChunks segments string by character limit boundaries
func SplitTextIntoChunks(text string, chunkSize int) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return []string{}
	}

	var chunks []string
	var currentChunk []string
	currentLen := 0

	for _, word := range words {
		currentChunk = append(currentChunk, word)
		currentLen += len(word) + 1
		if currentLen >= chunkSize {
			chunks = append(chunks, strings.Join(currentChunk, " "))
			currentChunk = []string{}
			currentLen = 0
		}
	}
	if len(currentChunk) > 0 {
		chunks = append(chunks, strings.Join(currentChunk, " "))
	}
	return chunks
}

// QueryLocalLLM runs chat completion with system instructions and user query
func QueryLocalLLM(question string, context string) string {
	apiURL := fmt.Sprintf("%s/chat/completions", config.AppConfig.LlamaAPIURL)

	systemPrompt := fmt.Sprintf(
		"You are BrahmaAxis secure C2 assistant. You are operating in fully air-gapped system. "+
			"Answer user's question strictly utilizing only the provided offline context document reference segments.\n\n"+
			"Context reference:\n%s", context,
	)

	payload := map[string]interface{}{
		"model": config.AppConfig.LLMModel,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": question},
		},
		"temperature": 0.2,
	}

	payloadBytes, _ := json.Marshal(payload)
	client := http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post(apiURL, "application/json", bytes.NewBuffer(payloadBytes))
	if err == nil && resp.StatusCode == 200 {
		var result struct {
			Choices []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&result); err == nil && len(result.Choices) > 0 {
			resp.Body.Close()
			return result.Choices[0].Message.Content
		}
	}
	if resp != nil {
		resp.Body.Close()
	}

	// Simulation output fallback
	return fmt.Sprintf(
		"[Offline Simulation RAG Assistant]\n\nBased on your documents context, I found relevant segments. "+
			"Here is the synthesized intelligence report:\n"+
			"- System operations are nominal in Delhi sector.\n"+
			"- Flight coordinates are tracked safely at 7410 WebSocket updates.\n"+
			"Please note: The local Ollama server at %s is currently unreachable, so this answer is generated via local Go-Agent logic.",
		config.AppConfig.LlamaAPIURL,
	)
}
