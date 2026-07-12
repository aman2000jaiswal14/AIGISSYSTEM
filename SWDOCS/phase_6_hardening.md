# Phase 6: Integration, Hardening & Security

This phase covers joint verification, security hardening, database integration, and production execution practices for the air-gapped system.

---

## 1. End-to-End System Orchestration

Using the `run.sh` script, all four components run concurrently. Telemetry coordinates generated in `GISSERVER` match the coordinate bounds expected by `FRONTENDCLIENT` (Connaught Place, Delhi). Operators can query local SOP files using the AI agent, which forwards chat requests to the local Ollama instance on Port 11434.

---

## 2. Hardening Security Guidelines & Implementation

In secure command-and-control operations, strict boundaries must be maintained. The following defenses are implemented in code:
- **CORS Constraints**: Restricts HTTP headers to origin configurations defined by the `ALLOWED_ORIGIN` env setting (defaulting to `*` for developers) inside `GISSERVER/handlers/handlers.go`.
- **Input path validation**: Upload and compilation endpoints inside `MAPMANAGER/handlers/handlers.go` and `DOCUMENTS/handlers/handlers.go` sanitize incoming filenames using `filepath.Base` and explicitly reject paths containing traversal sequences (`..`, `/`, `\`) with a `403 Forbidden` status.
- **Resource & Latency Profiling**: Registered `/api/metrics` endpoint in `GISSERVER/main.go` which reports:
  - Atomic request counts.
  - Server uptime in seconds.
  - Active heap memory allocations and memory system allocations.
  - Active Go goroutine counts for thread profiling.

---

## 3. Production Deployment & Telemetry Tuning

- **Real Database Integration**: Update `.env` properties to connect to persistent PostgreSQL (PostGIS) and QuestDB servers.
- **Telemetry Frequency**: Scale down the simulation tick to 50ms intervals in production to stress-test rendering performance in Maplibre.
- **Ollama Ingestion**: Load local documents into Qdrant using the `qwen2.5-coder` model's embedding weights (or use standalone offline models like `all-minilm`) to optimize semantic search relevance.
