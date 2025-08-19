package models

import (
	"time"
)

// WebhookEndpoint represents a configured webhook endpoint
type WebhookEndpoint struct {
	ID         int       `json:"id" db:"id"`
	URL        string    `json:"url" db:"url"`
	Secret     string    `json:"-" db:"secret"`
	Events     []string  `json:"events" db:"events"`
	IsActive   bool      `json:"is_active" db:"is_active"`
	MaxRetries int       `json:"max_retries" db:"max_retries"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

// WebhookEvent represents an event to be sent to webhooks
type WebhookEvent struct {
	ID          int                    `json:"id" db:"id"`
	EndpointID  int                    `json:"endpoint_id" db:"endpoint_id"`
	EventType   string                 `json:"event_type" db:"event_type"`
	Payload     map[string]interface{} `json:"payload" db:"payload"`
	Status      string                 `json:"status" db:"status"` // pending, delivered, failed
	Attempts    int                    `json:"attempts" db:"attempts"`
	LastAttempt *time.Time             `json:"last_attempt,omitempty" db:"last_attempt"`
	LastError   *string                `json:"last_error,omitempty" db:"last_error"`
	CreatedAt   time.Time              `json:"created_at" db:"created_at"`
}

// DeliveryWebhookPayload represents the payload for delivery status webhooks
type DeliveryWebhookPayload struct {
	QueueID   string                 `json:"queue_id"`
	Status    string                 `json:"status"`
	Timestamp time.Time              `json:"timestamp"`
	Details   map[string]interface{} `json:"details,omitempty"`
}

// WebhookDeliveryRequest represents the request to register a webhook
type CreateWebhookRequest struct {
	URL        string   `json:"url" binding:"required,url"`
	Secret     string   `json:"secret" binding:"required,min=16"`
	Events     []string `json:"events" binding:"required,min=1"`
	MaxRetries int      `json:"max_retries" binding:"min=0,max=10"`
}

// UpdateWebhookRequest represents the request to update a webhook
type UpdateWebhookRequest struct {
	URL        *string  `json:"url,omitempty" binding:"omitempty,url"`
	Secret     *string  `json:"secret,omitempty" binding:"omitempty,min=16"`
	Events     []string `json:"events,omitempty" binding:"omitempty,min=1"`
	IsActive   *bool    `json:"is_active,omitempty"`
	MaxRetries *int     `json:"max_retries,omitempty" binding:"omitempty,min=0,max=10"`
}