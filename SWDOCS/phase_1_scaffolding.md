# Phase 1: Environment Bootstrapping & Port Scaffolding

This phase established the core network layout, directory hierarchy, environment variable variables, and build tools needed for isolated operation.

---

## 1. Directory Layout

The workspace is organized into four separate applications plus two shared workspaces:
```
AIGISSYSTEM/
 ├── setup.sh            # Global bootstrap compiler script
 ├── run.sh              # Joint services execution controller
 ├── docker-compose.yml  # Local DB databases container setup
 ├── GISSERVER/          # Go high-rate telemetry broker
 ├── DOCUMENTS/          # Go chunker and offline RAG manager
 ├── MAPMANAGER/         # Go map compiler and GDAL/Tippecanoe wrapper
 ├── FRONTENDCLIENT/     # React/Vite/Maplibre GL portal UI
 ├── RAWMAPFILES/        # Operator folder for raw raster & vector data
 └── SWDOCS/             # Comprehensive system documentation
```

---

## 2. Environment Variables configuration

Each component contains its own `.env` configuration file mapping to specific ports and options:

### A. GISSERVER (`GISSERVER/.env`)
```ini
PORT=7410
POSTGRES_URL=postgres://gis_user:gis_pass@localhost:7450/gis_db?sslmode=disable
QUESTDB_URL=http://localhost:7460
QUESTDB_ILP_PORT=7461
TILE_DIR=../MAPMANAGER/tiles
```

### B. DOCUMENTS (`DOCUMENTS/.env`)
```ini
PORT=7420
QDRANT_HOST=localhost
QDRANT_HTTP_PORT=7470
QDRANT_GRPC_PORT=7471
LLAMA_API_URL=http://localhost:11434/v1
LLM_MODEL=qwen2.5-coder:1.5b
UPLOAD_DIR=./uploads
VECTOR_DIMENSION=384
```

### C. MAPMANAGER (`MAPMANAGER/.env`)
```ini
PORT=7430
RAW_DATA_DIR=./raw_input
OUTPUT_TILE_DIR=./tiles
GDAL_DATA_PATH=/usr/share/gdal
```

### D. FRONTENDCLIENT (`FRONTENDCLIENT/.env`)
```ini
VITE_GIS_SERVER_URL=http://localhost:7410
VITE_TELEMETRY_WS_URL=ws://localhost:7410/telemetry/ws
VITE_DOCS_SERVER_URL=http://localhost:7420
```

---

## 3. High-Level Design (HLD) Network Routing

All inter-service API traffic uses the strictly defined port range `7410-7500` to prevent collisions on customer servers:
```
           [ Client Browser ]
                   │
    ┌──────────────┼──────────────┐
    ▼ (7440)       ▼ (7410)       ▼ (7420)
[Frontend]    [GISSERVER]    [DOCUMENTS]
                   │              │
                   ▼ (7461/7450)  ▼ (7470/11434)
               [QuestDB]      [Qdrant / Ollama]
```
- Local databases (Postgres, QuestDB, Qdrant) are isolated inside docker-compose networks or run locally.
- Services utilize CORS middleware allowing secure cross-origin API querying from local browsers.
