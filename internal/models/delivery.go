package models

import (
	"time"
)

type DeliveryStatus struct {
	ID           int       `json:"id" db:"id"`
	QueueID      string    `json:"queue_id" db:"queue_id"`
	MessageID    string    `json:"message_id" db:"message_id"`
	UserEmail    string    `json:"user_email" db:"user_email"`
	Status       string    `json:"status" db:"status"`
	AttemptCount int       `json:"attempt_count" db:"attempt_count"`
	LastError    *string   `json:"last_error,omitempty" db:"last_error"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

type SendMessageRequest struct {
	From        string            `json:"from" binding:"required,email"`
	To          []string          `json:"to" binding:"required,min=1,dive,email"`
	Cc          []string          `json:"cc,omitempty" binding:"omitempty,dive,email"`
	Bcc         []string          `json:"bcc,omitempty" binding:"omitempty,dive,email"`
	Subject     string            `json:"subject" binding:"required"`
	Text        string            `json:"text,omitempty"`
	HTML        string            `json:"html,omitempty"`
	Attachments []Attachment      `json:"attachments,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
}

type Attachment struct {
	Filename      string `json:"filename" binding:"required"`
	ContentBase64 string `json:"content_base64" binding:"required"`
	ContentType   string `json:"content_type,omitempty"`
}

type SendMessageResponse struct {
	QueueID   string `json:"queue_id"`
	Status    string `json:"status"`
	MessageID string `json:"message_id"`
}