# Phase 2: GISSERVER Core & Telemetry Processing

This module is the high-concurrency flight tracker and spatial telemetry broker for the system.

---

## 1. Low-Level Design (LLD) Packages

The service is split into clean, modular Go packages:
- **`gisserver/config`**: Parses configurations.
- **`gisserver/models`**: Declares types for `TelemetryPacket` and `FleetEntity`.
- **`gisserver/db`**: Connects to PostGIS database pools and registers QuestDB ILP connections.
- **`gisserver/hub`**: Organizes a channel-driven, thread-safe WebSocket client manager.
- **`gisserver/handlers`**: Declares routes, handles socket upgrades, and fetches fleet logs.
- **`gisserver/services`**: Executes the background orbit trajectory simulator and generates test logs.

---

## 2. Influx Line Protocol (ILP) Telemetry Pipeline

High-rate telemetry coordinates are written to QuestDB using its fast TCP line protocol rather than SQL queries, optimizing throughput:
```
[Simulator Tick] 
   ──> Write to Hub broadcast channel
   ──> Convert to ILP String: "telemetry_logs,entity_id=uav-alpha latitude=28.61,longitude=77.20... \n"
   ──> Write over raw TCP socket directly to Port 7461
```

---

## 3. Database-Free Fallback Architecture

To operate in strict air-gapped environments without heavy container software, the server operates on a dual-mode database model:
- **Postgres Check**: If the Postgres connection fails, the handlers automatically return mock fleet metadata lists (`uav-alpha`, `uav-beta`, `ugv-gamma`) in pure JSON.
- **QuestDB Check**: If QuestDB is unreachable, the system writes warnings to logs, skips persistence, and routes real-time telemetry coordinates straight to WebSocket clients anyway.
- **History Fallback**: If QuestDB is offline, querying history generates a high-quality Connaught Place circular flight path on-the-fly, keeping the visual UI operable.
