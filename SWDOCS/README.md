# BrahmaAxis 4D Geospatial GIS & Command-and-Control Platform

This folder (`SWDOCS/`) maintains the exhaustive system engineering documentation, architecture blueprints, low-level design patterns, and running instructions for each implementation phase of the secure, air-gapped **4D (Space + Time) GIS platform**.

---

## 1. System Overview

The BrahmaAxis platform is designed for completely secure, offline (air-gapped) environments. It enables real-time fleet asset tracking, tactical GIS overlays, historical 4D playbacks, and local RAG-based AI document assistant synthesis without relying on internet connections.

The platform is split into four core components running within a designated port range:

```
                  ┌──────────────────────────────────────────────┐
                  │          FRONTENDCLIENT (React/Vite)         │
                  │                 [Port: 7440]                 │
                  └──────┬─────────────────┬───────────────┬─────┘
                         │                 │               │
      WebSocket / HTTP   │   HTTP (Tiles)  │   HTTP RAG    │   HTTP Compiler
      (Telemetry Feed)   │                 │   (AI Chat)   │   (Tiler UI)
                         ▼                 ▼               ▼
           ┌─────────────┴──┐      ┌───────┴──────┐  ┌─────┴────────┐
           │   GISSERVER    │      │  MAPMANAGER  │  │  DOCUMENTS   │
           │  (Go Telemetry)│      │ (Go Tiler)   │  │ (Go RAG Core)│
           │  [Port: 7410]  │      │ [Port: 7430] │  │ [Port: 7420] │
           └──────┬─────┬───┘      └───────┬──────┘  └─────┬────┬───┘
                  │     │                  │               │    │
         Postgres │     │ QuestDB          │ GDAL /        │    │ Qdrant
         (PostGIS)│     │ (ILP Protocol)   │ Tippecanoe    │    │ (Vector DB)
         [7450]   │     │ [7461 / 7460]    │ CLI           │    │ [7470 / 7471]
                  ▼     ▼                  ▼               ▼    ▼
           [( PostgreSQL )]          [( Map Output )]    [( Qdrant Vector )]
           [(   QuestDB  )]          [(  Directory )]    [( Ollama Llama  )]
                                                         [( [Port: 11434] )]
```

---

## 2. Port Allocation Index (Port Range: 7410 - 7500)

| Port | Component / Service | Protocol | Function |
| :--- | :--- | :--- | :--- |
| **7410** | `GISSERVER` | HTTP / WS | Telemetry broker, REST fleet endpoint, and WebSocket stream. |
| **7420** | `DOCUMENTS` | HTTP | Document ingestion parser and vector query assistant RAG router. |
| **7430** | `MAPMANAGER` | HTTP | Vector and Raster map tile compile pipelines manager. |
| **7440** | `FRONTENDCLIENT` | HTTP | Vite development server serving the operator portal UI. |
| **7450** | `PostgreSQL` | TCP | Relational metadata store with PostGIS extension. |
| **7460** | `QuestDB Web` | HTTP | Time-series query web browser dashboard. |
| **7461** | `QuestDB ILP` | TCP | High-speed Influx Line Protocol (ILP) TCP logger endpoint. |
| **7470** | `Qdrant HTTP` | HTTP | Vector similarity databases controller interface. |
| **7471** | `Qdrant gRPC` | TCP | High-performance vector database querying endpoint. |
| **11434**| `Ollama API` | HTTP | Secure LLM completions endpoint (defaults to Qwen 1.5b). |

---

## 3. Subsystem Environments

- **GISSERVER**: Compiled Go binary running telemetry simulators and WebSocket servers. Connects to Postgres and QuestDB, or triggers in-memory fallbacks when DBs are unreachable.
- **DOCUMENTS**: Modular RAG broker parsing PDF/TXT files, indexing them in local memory or Qdrant collections, and calling local Ollama (`qwen2.5-coder:1.5b`) for chat prompts.
- **MAPMANAGER**: Subprocess manager orchestrating `gdalwarp` and `tippecanoe` compilers to bundle GeoJSONs and GeoTIFFs into single-file PMTiles.
- **FRONTENDCLIENT**: HTML5/Javascript WebGL dashboard built with Maplibre GL JS, rendering high-speed vehicle trails and orbital trajectories in real-time.

---

## 4. Phase-by-Phase Documentation Directory

Explore specific development, architectural, and low-level designs in the phase files:
- [Phase 1: Bootstrapping & Configuration](file:///home/aman/aman/AIGISSYSTEM/SWDOCS/phase_1_scaffolding.md)
- [Phase 2: GISSERVER Telemetry Core](file:///home/aman/aman/AIGISSYSTEM/SWDOCS/phase_2_gisserver.md)
- [Phase 3: MAPMANAGER Tiler Engine](file:///home/aman/aman/AIGISSYSTEM/SWDOCS/phase_3_mapmanager.md)
- [Phase 4: DOCUMENTS RAG AI Engine](file:///home/aman/aman/AIGISSYSTEM/SWDOCS/phase_4_documents.md)
- [Phase 5: FRONTENDCLIENT Portal](file:///home/aman/aman/AIGISSYSTEM/SWDOCS/phase_5_frontend.md)
- [Phase 6: Integration, Hardening & Security](file:///home/aman/aman/AIGISSYSTEM/SWDOCS/phase_6_hardening.md)
