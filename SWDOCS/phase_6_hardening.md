# Phase 6: Integration, Hardening & Security

This phase covers joint verification, security hardening, database integration, and production execution practices for the air-gapped system.

---

## 1. End-to-End System Orchestration

Using the `run.sh` script, all four components run concurrently. Telemetry coordinates generated in `GISSERVER` match the coordinate bounds expected by `FRONTENDCLIENT` (Connaught Place, Delhi). Operators can query local SOP files using the AI agent, which forwards chat requests to the local Ollama instance on Port 11434.

---

## 2. Hardening Security Guidelines

In secure command-and-control operations, strict boundaries must be maintained:
- **CORS Constraints**: For production releases, restrict headers in middleware handlers to allow query requests only from designated workstation client IPs rather than allowing wildcard origins (`*`).
- **Input Sanitization**: Block terminal traversal characters (`..`) in upload pathways to prevent directory traversal exploits when compiling PMTiles or writing files.
- **WebSocket Validation**: Authenticate client handshakes with temporary token tokens passed via URL query parameters, checking them against PostgreSQL sessions before upgrading.

---

## 3. Production Deployment & Telemetry Tuning

- **Real Database Integration**: Update `.env` properties to connect to persistent PostgreSQL (PostGIS) and QuestDB servers.
- **Telemetry Frequency**: Scale down the simulation tick to 50ms intervals in production to stress-test rendering performance in Maplibre.
- **Ollama Ingestion**: Load local documents into Qdrant using the `qwen2.5-coder` model's embedding weights (or use standalone offline models like `all-minilm`) to optimize semantic search relevance.
