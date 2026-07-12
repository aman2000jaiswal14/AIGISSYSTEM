# Phase 4: DOCUMENTS & Offline AI RAG Engine

This microservice acts as the offline document parser, vector index manager, and local AI agent prompt generator.

---

## 1. Document Segmentation & Ingestion

When documents (SOPs, PDF manuals, text files) are uploaded:
- The system extracts raw text contents (includes simulated PDF text extraction stubs).
- Text content is segmented into sliding-window text chunks of a configurable size (defaults to 250 characters).
- For each chunk, a mathematical embedding vector is generated.

---

## 2. Ollama & LLM Integration (Qwen 1.5b)

The system integrates with local Ollama instances to generate text embeddings and run chat queries:
- **API Target**: `http://localhost:11434/v1` (OpenAI-compatible Ollama layer).
- **Target Model**: `qwen2.5-coder:1.5b` (highly efficient for lightweight workstation hardware).
- **Fallback Chaining**: Since Ollama's `qwen2.5-coder` model may run in a configuration where native embeddings are disabled, the system catches errors and automatically falls back to generating a high-fidelity, deterministic math-based embedding vector.
- **RAG Generation**: Query requests fetch the top 3 similar text chunks, bundle them inside a custom system prompt, and post the context to Ollama's chat completions endpoint.

---

## 3. Pure-Go Vector DB Fallback

If the external Qdrant vector database (Port 7470) is unreachable, the system executes search indexing entirely in local RAM:
- It maintains document lists and chunk arrays in memory using thread-safe read-write locks (`sync.RWMutex`).
- Searching executes a custom Cosine Similarity dot-product function across all active chunk vectors, sorting and returning the top matches within sub-milliseconds.
