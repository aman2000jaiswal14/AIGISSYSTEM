# Phase 5: FRONTENDCLIENT Visual Portal

This module compiles the operator control interface, delivering a hardware-accelerated, responsive dashboard.

---

## 1. Modular React Structure

The application is decomposed into clean, single-responsibility files:
- **`App.jsx`**: Manages unified application state, pings, and coordinates cross-component events.
- **`hooks/useWebSocket.js`**: Connects to the telemetry stream and tracks connection status.
- **`components/Header.jsx`**: Renders navigation menus and status indicators.
- **`components/MapViewport.jsx`**: Instantiates Maplibre GL canvas, handles custom marker DOM injection, and draws trajectory path trails.
- **`components/SidebarLeft.jsx`**: Displays vehicle metrics cards, C2 triggers, and real-time Recharts charts.
- **`components/SidebarRight.jsx`**: Handles drag-and-drop document upload and AI chat queries.
- **`components/TimelinePanel.jsx`**: Provides scrubber sliders and play/pause options.

---

## 2. Maplibre GL JS Offline Overlays

The map component operates on a 100% offline configuration:
- **Offline Styling**: It constructs a custom JSON style style specifying a solid dark background color and vector grids, bypassing calls to external tile providers.
- **Dynamic Entities**: It updates marker positions instantly as telemetry frames arrive over the socket, rotating SVG vehicle designs using heading degrees.
- **Path Trails**: It updates a GeoJSON `LineString` source dynamically, rendering historical paths behind selected assets.

---

## 3. 4D Playback Timeline Scrubber

The scrubber panel lets operators pause the live WebSocket telemetry stream and scrub back in time:
- **Playback mode**: Automatically loads the last 50 trajectory points from the historical API endpoint.
- **Interpolation**: Adjusting the slider (0 to 100) calculates the corresponding coordinate index and snaps the active marker back to that historical position, easing the map viewport accordingly.
