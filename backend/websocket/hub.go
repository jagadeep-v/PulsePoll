package websocket

import (
	"sync"
	"time"

	ws "github.com/gorilla/websocket"
)

type Hub struct {
	mu      sync.Mutex
	clients map[string]map[*ws.Conn]bool
}

var PollHub = NewHub()

func NewHub() *Hub {
	return &Hub{
		clients: make(map[string]map[*ws.Conn]bool),
	}
}

// Register a client for a specific poll
func (h *Hub) Register(pollID string, conn *ws.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.clients[pollID] == nil {
		h.clients[pollID] = make(map[*ws.Conn]bool)
	}

	h.clients[pollID][conn] = true
}

// Remove a disconnected client
func (h *Hub) Unregister(pollID string, conn *ws.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if clients, exists := h.clients[pollID]; exists {
		delete(clients, conn)

		if len(clients) == 0 {
			delete(h.clients, pollID)
		}
	}

	conn.Close()
}

// Broadcast updated results to connected clients
func (h *Hub) Broadcast(pollID string, message interface{}) {
	h.mu.Lock()
	defer h.mu.Unlock()

	clients := h.clients[pollID]

	for conn := range clients {
		conn.SetWriteDeadline(
			time.Now().Add(5 * time.Second),
		)

		err := conn.WriteJSON(message)

		if err != nil {
			conn.Close()
			delete(clients, conn)
		}
	}

	if len(clients) == 0 {
		delete(h.clients, pollID)
	}
}

// Return the number of connected clients
func (h *Hub) ClientCount(pollID string) int {
	h.mu.Lock()
	defer h.mu.Unlock()

	return len(h.clients[pollID])
}
