package webserver

import (
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"github.com/amiftachulh/pal-manager/internal/palserver"
)

type SSEClient struct {
	connID string
	userID string
	stream chan string
}

type Hub struct {
	mu      sync.RWMutex
	clients map[string]*SSEClient
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[string]*SSEClient),
	}
}

func (h *Hub) Register(c *SSEClient) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[c.connID] = c
	log.Printf("[SSE] Register User: %s (Conn: %s). Total Connections: %d\n", c.userID, c.connID, len(h.clients))
}

func (h *Hub) Unregister(connID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if client, exists := h.clients[connID]; exists {
		delete(h.clients, connID)
		close(client.stream)
		log.Printf(
			"[SSE] Unregister User: %s (Conn: %s). Total Connections: %d\n",
			client.userID,
			connID,
			len(h.clients),
		)
	}
}

func (h *Hub) BroadcastStatus(excludeConnID string, status palserver.ServerStatus) error {
	b, err := json.Marshal(status)
	if err != nil {
		return fmt.Errorf("failed to marshal server status: %w", err)
	}

	jsonStr := string(b)

	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, client := range h.clients {
		if client.connID == excludeConnID {
			continue
		}

		select {
		case client.stream <- jsonStr:
		default:
			log.Printf(
				"[BroadcastStatus] Dropping message for User: %s (Conn: %s) due to full channel\n",
				client.userID,
				client.connID,
			)
		}
	}

	return nil
}
