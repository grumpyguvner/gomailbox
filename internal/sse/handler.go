package sse

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

// Handler handles SSE connections
type Handler struct {
	hub    *Hub
	logger zerolog.Logger
}

// NewHandler creates a new SSE handler
func NewHandler(hub *Hub, logger zerolog.Logger) *Handler {
	return &Handler{
		hub:    hub,
		logger: logger,
	}
}

// HandleSSE handles SSE connections for authenticated users
func (h *Handler) HandleSSE(c *gin.Context) {
	// Get user ID from context (set by auth middleware)
	userIDRaw, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userID, ok := userIDRaw.(int)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user ID"})
		return
	}

	// Set SSE headers
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no") // Disable Nginx buffering

	// Create client
	client := &Client{
		ID:       uuid.New().String(),
		UserID:   userID,
		Channel:  make(chan Event, 100),
		Done:     make(chan bool),
		LastPing: time.Now(),
	}

	// Register client
	h.hub.Register(client)

	// Ensure client is unregistered when connection closes
	defer func() {
		h.hub.Unregister(client)
	}()

	// Create a context that cancels when the client disconnects
	ctx, cancel := context.WithCancel(c.Request.Context())
	defer cancel()

	// Send initial connection event
	initialEvent := Event{
		Type:      "connected",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"message":   "Connected to SSE stream",
			"client_id": client.ID,
		},
	}

	if err := h.sendEvent(c.Writer, initialEvent); err != nil {
		h.logger.Error().Err(err).Str("client_id", client.ID).Msg("Failed to send initial event")
		return
	}

	// Flush immediately to establish connection
	if f, ok := c.Writer.(http.Flusher); ok {
		f.Flush()
	}

	// Start goroutine to detect client disconnect
	go func() {
		<-ctx.Done()
		client.Done <- true
	}()

	// Main event loop
	for {
		select {
		case <-client.Done:
			h.logger.Debug().Str("client_id", client.ID).Msg("Client disconnected")
			return

		case event := <-client.Channel:
			if err := h.sendEvent(c.Writer, event); err != nil {
				if err == io.EOF || err == context.Canceled {
					h.logger.Debug().Str("client_id", client.ID).Msg("Client connection closed")
				} else {
					h.logger.Error().Err(err).Str("client_id", client.ID).Msg("Failed to send event")
				}
				return
			}

			// Flush after sending event
			if f, ok := c.Writer.(http.Flusher); ok {
				f.Flush()
			}

		case <-time.After(45 * time.Second):
			// Send keepalive if no events for 45 seconds
			keepalive := Event{
				Type:      EventPing,
				Timestamp: time.Now(),
				Data:      map[string]interface{}{"message": "keepalive"},
			}
			if err := h.sendEvent(c.Writer, keepalive); err != nil {
				h.logger.Debug().Str("client_id", client.ID).Msg("Failed to send keepalive, client disconnected")
				return
			}
			if f, ok := c.Writer.(http.Flusher); ok {
				f.Flush()
			}
		}
	}
}

// sendEvent sends an event to the client
func (h *Handler) sendEvent(w io.Writer, event Event) error {
	message, err := FormatSSEMessage(event)
	if err != nil {
		return fmt.Errorf("failed to format SSE message: %w", err)
	}

	_, err = fmt.Fprint(w, message)
	return err
}

// HandleStatus returns the current SSE connection status
func (h *Handler) HandleStatus(c *gin.Context) {
	// Get user ID from context if authenticated
	var userCount int
	if userIDRaw, exists := c.Get("userID"); exists {
		if userID, ok := userIDRaw.(int); ok {
			userCount = h.hub.GetUserClientCount(userID)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"total_clients": h.hub.GetClientCount(),
		"user_clients":  userCount,
		"status":        "active",
	})
}