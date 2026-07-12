package services

import (
	"math"
	"math/rand"
	"time"

	"gisserver/db"
	"gisserver/hub"
	"gisserver/models"
)

func StartTelemetrySimulator() {
	// Starting position (Delhi Connaught Place)
	centerLat := 28.6139
	centerLon := 77.2090

	angles := map[string]float64{
		"uav-alpha": 0.0,
		"uav-beta":  math.Pi * 2 / 3,
		"ugv-gamma": math.Pi * 4 / 3,
	}

	radii := map[string]float64{
		"uav-alpha": 0.015,
		"uav-beta":  0.025,
		"ugv-gamma": 0.008,
	}

	altitudes := map[string]float64{
		"uav-alpha": 150.0,
		"uav-beta":  280.0,
		"ugv-gamma": 0.0,
	}

	speeds := map[string]float64{
		"uav-alpha": 12.5,
		"uav-beta":  24.0,
		"ugv-gamma": 3.2,
	}

	ticker := time.NewTicker(1000 * time.Millisecond)
	go func() {
		defer ticker.Stop()
		for range ticker.C {
			now := time.Now()
			for entityID, angle := range angles {
				var delta float64
				if entityID == "ugv-gamma" {
					delta = 0.005
				} else {
					delta = 0.02
				}
				angles[entityID] = angle + delta

				lat := centerLat + radii[entityID]*math.Sin(angles[entityID])
				lon := centerLon + radii[entityID]*math.Cos(angles[entityID])

				lat += (rand.Float64() - 0.5) * 0.0002
				lon += (rand.Float64() - 0.5) * 0.0002

				alt := altitudes[entityID]
				if entityID != "ugv-gamma" {
					alt += math.Sin(angles[entityID]*3) * 15.0
				}

				heading := (angles[entityID] + math.Pi/2) * (180 / math.Pi)
				heading = math.Mod(heading, 360)
				if heading < 0 {
					heading += 360
				}

				battery := 100 - int((now.Unix()/15)%50)

				packet := models.TelemetryPacket{
					EntityID:  entityID,
					Timestamp: now,
					Latitude:  lat,
					Longitude: lon,
					Altitude:  alt,
					Heading:   heading,
					Speed:     speeds[entityID] + (rand.Float64()-0.5)*1.5,
					Battery:   battery,
					StatusMsg: "SYS_OK | Link Signal 98%",
				}

				// Broadcast to WebSocket clients
				hub.ActiveHub.Broadcast(packet)

				// Write to QuestDB
				db.WriteTelemetryToQuestDB(packet)
			}
		}
	}()
}

// GenerateMockHistory returns coordinates representing past points along trajectories
func GenerateMockHistory(entityID string) []map[string]interface{} {
	centerLat := 28.6139
	centerLon := 77.2090
	var radius float64
	var baseAlt float64
	var speed float64

	switch entityID {
	case "uav-alpha":
		radius = 0.015
		baseAlt = 150.0
		speed = 12.5
	case "uav-beta":
		radius = 0.025
		baseAlt = 280.0
		speed = 24.0
	default:
		radius = 0.008
		baseAlt = 0.0
		speed = 3.2
	}

	history := make([]map[string]interface{}, 50)
	now := time.Now()

	for i := 0; i < 50; i++ {
		t := float64(i) * 0.15
		lat := centerLat + radius*math.Sin(t)
		lon := centerLon + radius*math.Cos(t)
		alt := baseAlt
		if baseAlt > 0 {
			alt += math.Sin(t*3) * 15.0
		}
		heading := (t + math.Pi/2) * (180 / math.Pi)
		timestamp := now.Add(time.Duration(-50+i) * 5 * time.Second)

		history[i] = map[string]interface{}{
			"timestamp": timestamp.Format(time.RFC3339Nano),
			"latitude":  lat,
			"longitude": lon,
			"altitude":  alt,
			"heading":   math.Mod(heading, 360),
			"speed":     speed,
			"battery":   95 - i/2,
		}
	}

	return history
}

func init() {
	rand.Seed(time.Now().UnixNano())
}
