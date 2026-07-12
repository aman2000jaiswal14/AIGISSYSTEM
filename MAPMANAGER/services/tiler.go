package services

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"mapmanager/config"
)

// CompileMap runs Tippecanoe / GDAL warp processes or falls back to writing a mock PMTiles stub
func CompileMap(fileName string, layerType string, layerID string) (string, string) {
	inputPath := filepath.Join(config.AppConfig.RawDataDir, fileName)
	outputPath := filepath.Join(config.AppConfig.OutputTileDir, layerID+".pmtiles")

	if _, err := os.Stat(inputPath); os.IsNotExist(err) {
		log.Printf("tiler: Input file %s not found. Generating simulated mock PMTiles file.", fileName)
		CreateMockPMTilesFile(outputPath)
		return outputPath, "completed_simulated"
	}

	log.Printf("tiler: Compiling layer %s (%s) from file %s", layerID, layerType, fileName)

	var cmd *exec.Cmd
	switch layerType {
	case "vector":
		cmd = exec.Command("tippecanoe", "-o", outputPath, "-zg", "--overwrite", "--projection=EPSG:4326", inputPath)
	case "raster":
		tempTif := filepath.Join(config.AppConfig.OutputTileDir, layerID+"_warped.tif")
		warpCmd := exec.Command("gdalwarp", "-t_srs", "EPSG:3857", "-r", "bilinear", inputPath, tempTif)
		if err := warpCmd.Run(); err != nil {
			log.Printf("tiler warning: gdalwarp failed: %v. Generating simulated mock fallback.", err)
			CreateMockPMTilesFile(outputPath)
			return outputPath, "completed_simulated"
		}
		cmd = exec.Command("gdal_translate", "-of", "MBTILES", tempTif, outputPath)
	default:
		CreateMockPMTilesFile(outputPath)
		return outputPath, "completed_simulated"
	}

	if cmd != nil {
		output, err := cmd.CombinedOutput()
		if err != nil {
			log.Printf("tiler warning: Compile command failed: %v. Output: %s. Generating simulated mock fallback.", err, string(output))
			CreateMockPMTilesFile(outputPath)
			return outputPath, "completed_simulated"
		}
		log.Printf("tiler: Native compilation completed successfully for layer %s", layerID)
	}

	return outputPath, "completed"
}

// CreateMockPMTilesFile creates a dummy PMTiles file structure for testing offline visualization
func CreateMockPMTilesFile(path string) {
	file, err := os.Create(path)
	if err != nil {
		log.Printf("tiler error: Failed to create mock PMTiles: %v", err)
		return
	}
	defer file.Close()

	header := make([]byte, 127)
	header[0] = 'P'
	header[1] = 'M'
	header[2] = 3 // Spec version 3
	header[3] = 0 // Dummy length
	_, _ = file.Write(header)
	log.Printf("tiler: Mock PMTiles file created at: %s", path)
}
