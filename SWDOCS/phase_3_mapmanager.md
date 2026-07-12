# Phase 3: MAPMANAGER Pipeline & Ingestion

This subsystem handles raw geospatial files, converting shapefiles, GeoJSONs, and GeoTIFFs into optimized web-map tiles.

---

## 1. Tiling Pipelines

The tiler service coordinates external Unix binaries using standard Go command exec pools:
- **Vector Compilation**: Compiles shapefiles or raw GeoJSONs into `.pmtiles` vector tiles via `tippecanoe`:
  ```bash
  tippecanoe -o output.pmtiles -zg --overwrite --projection=EPSG:4326 input.geojson
  ```
- **Raster Translation**: Warps raster TIFF files into standard Web Mercator coordinates via `gdalwarp`, and packages them into tiled structures via `gdal_translate`:
  ```bash
  gdalwarp -t_srs EPSG:3857 -r bilinear input.tif temp.tif
  gdal_translate -of MBTILES temp.tif output.pmtiles
  ```

---

## 2. Simulated Tiler Fallback

If `GDAL` or `Tippecanoe` commands are not installed on the system, the microservice implements an automatic mock fallback:
- It creates a valid, lightweight PMTiles file stub on disk with the correct file header bytes (`P`, `M`, `\x03`).
- This allows operators to test the upload pipeline, verify UI compiling progress, and load mock maps without requiring system-level dependencies.

---

## 3. Directory Structure & Raw Map Ingestion

The root folder contains a dedicated `RAWMAPFILES/` directory where operators store raw vector datasets (GeoJSON, Shapefiles) and raster DEM/TIFF files. 

The `MAPMANAGER` service environment variables are configured in `MAPMANAGER/.env`:
```env
PORT=7430
RAW_DATA_DIR=../RAWMAPFILES
OUTPUT_TILE_DIR=./tiles
```

### Sample Datasets Included:
1. **`RAWMAPFILES/sample_vector.geojson`**: A vector dataset containing BrahmaAxis Sector Alpha polygon bounds and a flight corridor line.
2. **`RAWMAPFILES/sample_dem.tif`**: A mock raster GeoTIFF Digital Elevation Model (DEM) header file containing coordinates and elevation properties.

---

## 4. Triggering Map Compilation via API

You can programmatically compile maps by sending a `POST` request to `http://localhost:7430/api/compile`.

#### Vector Compilation Example:
```bash
curl -X POST -H "Content-Type: application/json" \
  -d '{"file_name": "sample_vector.geojson", "type": "vector", "layer_id": "sector_alpha"}' \
  http://localhost:7430/api/compile
```

#### Raster/DEM Compilation Example:
```bash
curl -X POST -H "Content-Type: application/json" \
  -d '{"file_name": "sample_dem.tif", "type": "raster", "layer_id": "delhi_elevation"}' \
  http://localhost:7430/api/compile
```

#### Retrieve Compiled Layers:
```bash
curl -s http://localhost:7430/api/list
# Output: ["delhi_elevation.pmtiles","sector_alpha.pmtiles"]
```

