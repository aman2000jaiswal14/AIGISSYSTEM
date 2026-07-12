package hub

import (
	"log"
	"sync"

	"gisserver/models"

	"github.com/gorilla/websocket"
)

type Hub struct {
	clients    map[*websocket.Conn]bool
	broadcast  chan models.TelemetryPacket
	register   chan *websocket.Conn
	unregister chan *websocket.Conn
	mu         sync.Mutex
}

var ActiveHub *Hub

func InitHub() {
	ActiveHub = &Hub{
		clients:    make(map[*websocket.Conn]bool),
		broadcast:  make(chan models.TelemetryPacket, 1000),
		register:   make(chan *websocket.Conn),
		unregister: make(chan *websocket.Conn),
	}
	go ActiveHub.run()
}

func (h *Hub) Register(conn *websocket.Conn) {
	h.register <- conn
}

func (h *Hub) Unregister(conn *websocket.Conn) {
	h.unregister <- conn
}

func (h *Hub) Broadcast(packet models.TelemetryPacket) {
	select {
	case h.broadcast <- packet:
	default:
		// Drop packet if hub channel is full to prevent blocking
	}
}

func (h *Hub) run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
			log.Printf("hub: WebSocket client registered. Total: %d", h.ClientsCount())
		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				client.Close()
			}
			h.mu.Unlock()
			log.Printf("hub: WebSocket client unregistered.")
		case packet := <-h.broadcast:
			h.mu.Lock()
			for client := range h.clients {
				err := client.WriteJSON(packet)
				if err != nil {
					log.Printf("hub: Write error: %v", err)
					client.Close()
					delete(h.clients, client)
				}
			}
			h.mu.Unlock()
		}
	}
}

func (h *Hub) ClientsCount() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.clients)
}
