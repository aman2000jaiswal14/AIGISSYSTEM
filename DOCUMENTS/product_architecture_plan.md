# High-Performance 4D Geospatial GIS Platform Architecture Blueprint

This document outlines the product vision, software architecture, technical stack, and data pipelines for the industry-grade, 4D (Space + Time) GIS platform. Designed for secure, fully air-gapped (offline) environments, it uses a compiled, low-overhead tech stack to achieve top-notch throughput, low-latency API response, and high-frequency telemetry processing.

Each component is designed to be fully self-contained with its own independent environment setup (runtime dependencies, `.env` configurations, and build systems) mapping to ports strictly within the **7410 - 7500** range.

---

## 1. System Topology & Architecture

The system is partitioned into four major subsystems, running entirely on-premise without external dependencies (no internet connection required).

```mermaid
graph TD
    subgraph MAPMANAGER ["MAPMANAGER (Map Tiler & Optimizer)"]
        A[Raw Geospatial Data: GeoTIFF, DEM, Shapefiles, GeoJSON] --> B[Go-Wrapper & GDAL/Tippecanoe CLI Engine]
        B --> C[Single-file compilation: PMTiles / MBTiles]
        C --> D[(Map Tile Repository)]
    end

    subgraph GISSERVER ["GISSERVER (Go GIS & Telemetry Core)"]
        D --> E[Fast static Tile Server]
        F[(PostgreSQL / PostGIS)] --> G[Spatial Query & GeoJSON Vector API]
        H[Go-WebSocket Telemetry Hub] --> I[4D Telemetry Processor]
        I --> J[(QuestDB / TimescaleDB)]
        K[Native C++ AI Inference / GGUF Server] --> L[AI Feature Service]
    end

    subgraph DOCUMENTS ["DOCUMENTS (Document Management & RAG Engine)"]
        M[Upload: PDF, DOCX, TXT] --> N[Go Parser & OCR Engine]
        N --> O[(Vector DB / Local Qdrant / FAISS)]
        O --> P[Go RAG & Orchestration Engine]
    end

    subgraph FRONTENDCLIENT ["FRONTEND CLIENT (WebGL2/WebGPU 2D/3D C2 Portal)"]
        Q[CesiumJS / Maplibre GL JS Map View] <--> E
        Q <--> G
        Q <--> H
        Q <--> P
        R[Dashboard / Telemetry Control UI] <--> Q
        S[AI Assistant Sidebar] <--> P
    end

    style MAPMANAGER fill:#0f172a,stroke:#38bdf8,stroke-width:2px,color:#fff
    style GISSERVER fill:#0f172a,stroke:#38bdf8,stroke-width:2px,color:#fff
    style DOCUMENTS fill:#0f172a,stroke:#38bdf8,stroke-width:2px,color:#fff
    style FRONTENDCLIENT fill:#0f172a,stroke:#38bdf8,stroke-width:2px,color:#fff
```

---

## 2. Port Configuration Assignments (Port Range: 7410 - 7500)

To avoid network conflicts in production, all network services (APIs, databases, and message brokers) are assigned fixed ports within the target range:

| Service Name | Component | Port | Description |
| :--- | :--- | :--- | :--- |
| **GISSERVER Core** | `GISSERVER` | **7410** | REST API & WebSockets telemetry hub |
| **PostgreSQL + PostGIS** | `GISSERVER` | **7450** | Relational & spatial database storage |
| **QuestDB Web/Console** | `GISSERVER` | **7460** | Time-series telemetry console |
| **QuestDB ILP / TCP** | `GISSERVER` | **7461** | High-performance telemetry ingestion |
| **DOCUMENTS Service** | `DOCUMENTS` | **7420** | Text extraction & vector index management API |
| **Qdrant REST API** | `DOCUMENTS` | **7470** | Vector store HTTP interface |
| **Qdrant gRPC API** | `DOCUMENTS` | **7471** | High-performance vector query endpoint |
| **llama.cpp Server** | `DOCUMENTS` | **7480** | Native C++ LLM inference engine API |
| **MAPMANAGER Engine** | `MAPMANAGER` | **7430** | Map processing pipelines control API |
| **FRONTENDCLIENT Dev** | `FRONTENDCLIENT` | **7440** | Vite development server port |

---

## 3. Subsystem Environment Configurations

### 1. DOCUMENTS Environment (`DOCUMENTS/.env`)
```env
PORT=7420
QDRANT_HOST=localhost
QDRANT_HTTP_PORT=7470
QDRANT_GRPC_PORT=7471
LLAMA_API_URL=http://localhost:7480/v1
UPLOAD_DIR=./uploads
VECTOR_DIMENSION=384
```

### 2. GISSERVER Environment (`GISSERVER/.env`)
```env
PORT=7410
POSTGRES_URL=postgres://gis_user:gis_pass@localhost:7450/gis_db?sslmode=disable
QUESTDB_URL=http://localhost:7460
QUESTDB_ILP_PORT=7461
TILE_DIR=../MAPMANAGER/tiles
```

### 3. MAPMANAGER Environment (`MAPMANAGER/.env`)
```env
PORT=7430
RAW_DATA_DIR=./raw_input
OUTPUT_TILE_DIR=./tiles
GDAL_DATA_PATH=/usr/share/gdal
```

### 4. FRONTENDCLIENT Environment (`FRONTENDCLIENT/.env`)
```env
VITE_GIS_SERVER_URL=http://localhost:7410
VITE_TELEMETRY_WS_URL=ws://localhost:7410/telemetry/ws
VITE_DOCS_SERVER_URL=http://localhost:7420
VITE_MAP_VIEW_DEFAULT_LAT=28.6139
VITE_MAP_VIEW_DEFAULT_LON=77.2090
```

---

## 4. Multi-Phase Production Execution Plan

To build, verify, and harden the system step-by-step, the implementation is organized into six consecutive phases:

### Phase 1: Environment Bootstrapping & Port Scaffolding
* **Objectives**: Initialize standard Go projects, configure `.env` variables, spin up port structures, and set up Docker-Compose layouts.
* **Deliverables**:
  * Root `docker-compose.yml` defining services on designated ports (7450 for Postgres, 7460 for QuestDB, 7470 for Qdrant, 7480 for llama.cpp).
  * Go modules initialized in `GISSERVER`, `MAPMANAGER`, and `DOCUMENTS`.
  * Node.js/Vite project initialized in `FRONTENDCLIENT` configured to run on port `7440`.

### Phase 2: GISSERVER Core & Telemetry Processing
* **Objectives**: Implement Go network routes, build the real-time WebSocket hub, and set up DB connection pools.
* **Deliverables**:
  * High-performance HTTP server in Go serving static map tiles from PMTiles files.
  * Real-time WebSocket handlers accepting telemetry packets and broadcasting to active clients.
  * Database adapters connecting to PostgreSQL/PostGIS and writing telemetry logs to QuestDB.
  * Local telemetry generator utility to test high-rate streams.

### Phase 3: MAPMANAGER Pipeline & Ingestion
* **Objectives**: Create map compilation wrappers that automate tiling of raw GIS formats.
* **Deliverables**:
  * Go processor executing `gdalwarp` / `gdal_translate` CLI commands locally.
  * Tippecanoe integration compiling GeoJSON data into optimized vector `.pmtiles` files.
  * Elevation tile compiler converting raster DEM data into quantized mesh format.

### Phase 4: DOCUMENTS & Offline AI Engine
* **Objectives**: Implement vector indexing, document scraping, OCR parser, and RAG execution flow.
* **Deliverables**:
  * PDF/text parsing worker pool in Go.
  * Integration with Qdrant for storing and querying text embeddings.
  * Connection module to `llama.cpp` server (port 7480) for running context-grounded local chat assistant.

### Phase 5: FRONTENDCLIENT Visual Portal
* **Objectives**: Assemble the user interface with hardware-accelerated 2D/3D map engines, timelines, and command hubs.
* **Deliverables**:
  * Split Map View: Maplibre GL JS for lightweight vector tactical overlays and CesiumJS for global 3D air/space telemetry tracks.
  * 4D Playback Timeline: Slider allowing users to select time boundaries and playback telemetry trails.
  * C2 Command panel to trigger actions or draw geofences.
  * Sidebar AI Chat component linked to the DOCUMENTS search engine.

### Phase 6: Integration, Profiling, and Hardening
* **Objectives**: Run end-to-end telemetry loads, profile API latencies under concurrent usage, and lock down secure offline endpoints.
* **Deliverables**:
  * Production system launch scripts.
  * Load test statistics demonstrating sub-millisecond response rates.
  * Fully validated, air-gapped system confirmation report.
