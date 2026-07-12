package db

import (
	"database/sql"
	"fmt"
	"log"
	"net"
	"strings"
	"sync"
	"time"

	"gisserver/config"
	"gisserver/models"

	_ "github.com/lib/pq"
)

var (
	SQLDB       *sql.DB
	questConn   net.Conn
	questConnMu sync.Mutex
)

func InitPostgres() {
	var err error
	SQLDB, err = sql.Open("postgres", config.AppConfig.PostgresURL)
	if err != nil {
		log.Printf("db: Failed to open Postgres connection: %v", err)
		return
	}

	SQLDB.SetMaxOpenConns(25)
	SQLDB.SetMaxIdleConns(5)
	SQLDB.SetConnMaxLifetime(5 * time.Minute)

	err = SQLDB.Ping()
	if err != nil {
		log.Printf("db warning: Postgres not reachable: %v. Database fallback mode activated.", err)
		return
	}

	log.Println("db: Successfully connected to PostgreSQL/PostGIS.")

	// Bootstrapping
	_, err = SQLDB.Exec(`
		CREATE TABLE IF NOT EXISTS fleet_entities (
			id VARCHAR(50) PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			type VARCHAR(50) NOT NULL,
			status VARCHAR(20) NOT NULL,
			metadata JSONB
		);
	`)
	if err != nil {
		log.Printf("db warning: Schema bootstrapping failed: %v", err)
	}

	var count int
	err = SQLDB.QueryRow("SELECT COUNT(*) FROM fleet_entities").Scan(&count)
	if err == nil && count == 0 {
		_, _ = SQLDB.Exec(`
			INSERT INTO fleet_entities (id, name, type, status, metadata) VALUES
			('uav-alpha', 'Scout UAV Alpha', 'UAV', 'Active', '{"model": "Quadrotor X-1", "payload": "Thermal Camera"}'),
			('uav-beta', 'Patrol UAV Beta', 'UAV', 'Active', '{"model": "FixedWing Falcon", "payload": "Multispectral LiDAR"}'),
			('ugv-gamma', 'Ground Unit Gamma', 'UGV', 'Active', '{"model": "Crawler Rover", "payload": "Radiation Sensor"}');
		`)
		log.Println("db: Scaffolded mock fleet entities into fleet_entities table.")
	}
}

func InitQuestDB() {
	questConnMu.Lock()
	defer questConnMu.Unlock()

	addr := "localhost:" + config.AppConfig.QuestDBILPPort
	conn, err := net.DialTimeout("tcp", addr, 3*time.Second)
	if err != nil {
		log.Printf("db warning: QuestDB ILP port unreachable at %s (%v). Telemetry time-series logging will be skipped.", addr, err)
		return
	}

	questConn = conn
	log.Printf("db: Successfully connected to QuestDB ILP endpoint at %s", addr)
}

func WriteTelemetryToQuestDB(p models.TelemetryPacket) {
	questConnMu.Lock()
	conn := questConn
	questConnMu.Unlock()

	if conn == nil {
		return
	}

	line := fmt.Sprintf(
		"telemetry_logs,entity_id=%s latitude=%f,longitude=%f,altitude=%f,heading=%f,speed=%f,battery=%di,status_msg=\"%s\" %d\n",
		p.EntityID, p.Latitude, p.Longitude, p.Altitude, p.Heading, p.Speed, p.Battery, escapeILPString(p.StatusMsg), p.Timestamp.UnixNano(),
	)

	questConnMu.Lock()
	defer questConnMu.Unlock()

	_ = questConn.SetWriteDeadline(time.Now().Add(1 * time.Second))
	_, err := questConn.Write([]byte(line))
	if err != nil {
		log.Printf("db: QuestDB connection lost. Reconnecting...")
		questConn.Close()
		questConn = nil
		go func() {
			time.Sleep(5 * time.Second)
			InitQuestDB()
		}()
	}
}

func GetQuestConn() net.Conn {
	questConnMu.Lock()
	defer questConnMu.Unlock()
	return questConn
}

func Close() {
	if SQLDB != nil {
		SQLDB.Close()
	}
	questConnMu.Lock()
	if questConn != nil {
		questConn.Close()
	}
	questConnMu.Unlock()
}

func escapeILPString(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	return s
}
