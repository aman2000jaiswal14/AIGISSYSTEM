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
