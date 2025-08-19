package sse

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/rs/zerolog"
)

// EventType represents the type of SSE event
type EventType string

const (
	EventMailReceived   EventType = "mail.received"
	EventMailSent       EventType = "mail.sent"
	EventMailDeleted    EventType = "mail.deleted"
	EventFolderUpdated  EventType = "folder.updated"
	EventQuotaUpdated   EventType = "quota.updated"
	EventDeliveryStatus EventType = "delivery.status"
	EventPing           EventType = "ping"
)

// Event represents an SSE event
type Event struct {
	Type      EventType              `json:"type"`
	Data      map[string]interface{} `json:"data"`
	UserID    int                    `json:"-"` // Don't send this to client
	Timestamp time.Time              `json:"timestamp"`
}

// Client represents a connected SSE client
type Client struct {
	ID       string
	UserID   int
	Channel  chan Event
	Done     chan bool
	LastPing time.Time
}

// Hub manages all SSE connections
type Hub struct {
	clients    map[string]*Client // Map of client ID to client
	userMap    map[int][]*Client  // Map of user ID to clients
	register   chan *Client
	unregister chan *Client
	broadcast  chan Event
	mu         sync.RWMutex
	logger     zerolog.Logger
}

// NewHub creates a new SSE hub
func NewHub(logger zerolog.Logger) *Hub {
	return &Hub{
		clients:    make(map[string]*Client),
		userMap:    make(map[int][]*Client),
		register:   make(chan *Client, 100),
		unregister: make(chan *Client, 100),
		broadcast:  make(chan Event, 1000),
		logger:     logger,
	}
}

// Run starts the hub's event loop
func (h *Hub) Run(ctx context.Context) {
	pingTicker := time.NewTicker(30 * time.Second)
	defer pingTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			h.closeAllClients()
			return

		case client := <-h.register:
			h.addClient(client)

		case client := <-h.unregister:
			h.removeClient(client)

		case event := <-h.broadcast:
			h.sendToUser(event.UserID, event)

		case <-pingTicker.C:
			h.sendPing()
		}
	}
}

// Register registers a new client
func (h *Hub) Register(client *Client) {
	h.register <- client
}

// Unregister unregisters a client
func (h *Hub) Unregister(client *Client) {
	h.unregister <- client
}

// Broadcast sends an event to a specific user
func (h *Hub) Broadcast(event Event) {
	select {
	case h.broadcast <- event:
	default:
		h.logger.Warn().
			Str("event_type", string(event.Type)).
			Int("user_id", event.UserID).
			Msg("Broadcast channel full, dropping event")
	}
}

// BroadcastToAll sends an event to all connected clients
func (h *Hub) BroadcastToAll(event Event) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, client := range h.clients {
		select {
		case client.Channel <- event:
		default:
			h.logger.Warn().
				Str("client_id", client.ID).
				Msg("Client channel full, dropping event")
		}
	}
}

// addClient adds a client to the hub
func (h *Hub) addClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.clients[client.ID] = client

	// Add to user map
	if clients, exists := h.userMap[client.UserID]; exists {
		h.userMap[client.UserID] = append(clients, client)
	} else {
		h.userMap[client.UserID] = []*Client{client}
	}

	h.logger.Info().
		Str("client_id", client.ID).
		Int("user_id", client.UserID).
		Int("total_clients", len(h.clients)).
		Msg("Client registered")
}

// removeClient removes a client from the hub
func (h *Hub) removeClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, exists := h.clients[client.ID]; !exists {
		return
	}

	delete(h.clients, client.ID)
	close(client.Channel)
	close(client.Done)

	// Remove from user map
	if clients, exists := h.userMap[client.UserID]; exists {
		newClients := make([]*Client, 0, len(clients)-1)
		for _, c := range clients {
			if c.ID != client.ID {
				newClients = append(newClients, c)
			}
		}
		if len(newClients) > 0 {
			h.userMap[client.UserID] = newClients
		} else {
			delete(h.userMap, client.UserID)
		}
	}

	h.logger.Info().
		Str("client_id", client.ID).
		Int("user_id", client.UserID).
		Int("total_clients", len(h.clients)).
		Msg("Client unregistered")
}

// sendToUser sends an event to all clients of a specific user
func (h *Hub) sendToUser(userID int, event Event) {
	h.mu.RLock()
	clients := h.userMap[userID]
	h.mu.RUnlock()

	for _, client := range clients {
		select {
		case client.Channel <- event:
		default:
			h.logger.Warn().
				Str("client_id", client.ID).
				Str("event_type", string(event.Type)).
				Msg("Client channel full, dropping event")
		}
	}
}

// sendPing sends a ping to all clients
func (h *Hub) sendPing() {
	h.mu.RLock()
	defer h.mu.RUnlock()

	pingEvent := Event{
		Type:      EventPing,
		Timestamp: time.Now(),
		Data:      map[string]interface{}{"message": "ping"},
	}

	for _, client := range h.clients {
		select {
		case client.Channel <- pingEvent:
			client.LastPing = time.Now()
		default:
			// Channel is full, client might be dead
		}
	}
}

// closeAllClients closes all client connections
func (h *Hub) closeAllClients() {
	h.mu.Lock()
	defer h.mu.Unlock()

	for _, client := range h.clients {
		close(client.Channel)
		close(client.Done)
	}

	h.clients = make(map[string]*Client)
	h.userMap = make(map[int][]*Client)
	
	h.logger.Info().Msg("All SSE clients closed")
}

// GetClientCount returns the current number of connected clients
func (h *Hub) GetClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// GetUserClientCount returns the number of clients for a specific user
func (h *Hub) GetUserClientCount(userID int) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.userMap[userID])
}

// FormatSSEMessage formats an event as an SSE message
func FormatSSEMessage(event Event) (string, error) {
	data, err := json.Marshal(map[string]interface{}{
		"type":      event.Type,
		"data":      event.Data,
		"timestamp": event.Timestamp.Unix(),
	})
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("event: %s\ndata: %s\n\n", event.Type, string(data)), nil
}