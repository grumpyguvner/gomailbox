package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gomailbox/gomailbox/internal/models"
	"github.com/gomailbox/gomailbox/internal/storage"
	"github.com/rs/zerolog"
)

type Service struct {
	webhookRepo *storage.WebhookRepository
	httpClient  *http.Client
	logger      zerolog.Logger
}

func NewService(webhookRepo *storage.WebhookRepository, logger zerolog.Logger) *Service {
	return &Service{
		webhookRepo: webhookRepo,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		logger: logger,
	}
}

// TriggerDeliveryStatusWebhook triggers webhooks for delivery status changes
func (s *Service) TriggerDeliveryStatusWebhook(ctx context.Context, status *models.DeliveryStatus) error {
	payload := models.DeliveryWebhookPayload{
		QueueID:   status.QueueID,
		Status:    status.Status,
		Timestamp: time.Now(),
		Details: map[string]interface{}{
			"message_id":    status.MessageID,
			"user_email":    status.UserEmail,
			"attempt_count": status.AttemptCount,
		},
	}

	if status.LastError != nil {
		payload.Details["error"] = *status.LastError
	}

	return s.TriggerWebhook(ctx, "delivery.status", payload)
}

// TriggerWebhook triggers webhooks for a specific event type
func (s *Service) TriggerWebhook(ctx context.Context, eventType string, payload interface{}) error {
	// Get all active endpoints subscribed to this event
	endpoints, err := s.webhookRepo.ListActiveEndpoints(ctx, eventType)
	if err != nil {
		return fmt.Errorf("failed to list active endpoints: %w", err)
	}

	// Convert payload to map
	payloadMap, err := s.payloadToMap(payload)
	if err != nil {
		return fmt.Errorf("failed to convert payload: %w", err)
	}

	// Queue webhook events for each endpoint
	for _, endpoint := range endpoints {
		event := &models.WebhookEvent{
			EndpointID: endpoint.ID,
			EventType:  eventType,
			Payload:    payloadMap,
			Status:     "pending",
			Attempts:   0,
		}

		if err := s.webhookRepo.CreateEvent(ctx, event); err != nil {
			s.logger.Error().
				Int("endpoint_id", endpoint.ID).
				Str("event_type", eventType).
				Err(err).
				Msg("Failed to queue webhook event")
		}
	}

	return nil
}

// ProcessPendingWebhooks processes pending webhook events
func (s *Service) ProcessPendingWebhooks(ctx context.Context) error {
	events, err := s.webhookRepo.GetPendingEvents(ctx, 100)
	if err != nil {
		return fmt.Errorf("failed to get pending events: %w", err)
	}

	for _, event := range events {
		if err := s.sendWebhook(ctx, event); err != nil {
			s.logger.Error().
				Int("event_id", event.ID).
				Err(err).
				Msg("Failed to send webhook")
		}
	}

	return nil
}

// sendWebhook sends a single webhook event
func (s *Service) sendWebhook(ctx context.Context, event *models.WebhookEvent) error {
	// Get endpoint details
	endpoint, err := s.webhookRepo.GetEndpointByID(ctx, event.EndpointID)
	if err != nil {
		return fmt.Errorf("failed to get endpoint: %w", err)
	}

	// Prepare the payload
	payload, err := json.Marshal(map[string]interface{}{
		"event_type": event.EventType,
		"timestamp":  time.Now().Format(time.RFC3339),
		"data":       event.Payload,
	})
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	// Create the request
	req, err := http.NewRequestWithContext(ctx, "POST", endpoint.URL, bytes.NewBuffer(payload))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Webhook-Event", event.EventType)
	req.Header.Set("X-Webhook-ID", fmt.Sprintf("%d", event.ID))

	// Add HMAC signature if secret is configured
	if endpoint.Secret != "" {
		signature := s.generateSignature(payload, endpoint.Secret)
		req.Header.Set("X-Webhook-Signature", signature)
	}

	// Send the request
	resp, err := s.httpClient.Do(req)
	if err != nil {
		// Update event status as failed
		errMsg := err.Error()
		s.webhookRepo.UpdateEventStatus(ctx, event.ID, "pending", event.Attempts+1, &errMsg)
		return fmt.Errorf("failed to send webhook: %w", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		// Success
		s.webhookRepo.UpdateEventStatus(ctx, event.ID, "delivered", event.Attempts+1, nil)
		s.logger.Info().
			Int("event_id", event.ID).
			Str("url", endpoint.URL).
			Int("status_code", resp.StatusCode).
			Msg("Webhook delivered successfully")
	} else {
		// Failed, but got a response
		errMsg := fmt.Sprintf("HTTP %d", resp.StatusCode)
		newStatus := "pending"
		if event.Attempts+1 >= endpoint.MaxRetries {
			newStatus = "failed"
		}
		s.webhookRepo.UpdateEventStatus(ctx, event.ID, newStatus, event.Attempts+1, &errMsg)
		
		s.logger.Warn().
			Int("event_id", event.ID).
			Str("url", endpoint.URL).
			Int("status_code", resp.StatusCode).
			Int("attempts", event.Attempts+1).
			Msg("Webhook delivery failed")
	}

	return nil
}

// generateSignature generates HMAC-SHA256 signature for webhook payload
func (s *Service) generateSignature(payload []byte, secret string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write(payload)
	return "sha256=" + hex.EncodeToString(h.Sum(nil))
}

// payloadToMap converts a payload to a map
func (s *Service) payloadToMap(payload interface{}) (map[string]interface{}, error) {
	// Marshal to JSON then unmarshal to map
	jsonBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(jsonBytes, &result); err != nil {
		return nil, err
	}

	return result, nil
}

// StartProcessor starts the webhook processor in a goroutine
func (s *Service) StartProcessor(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for {
			select {
			case <-ctx.Done():
				ticker.Stop()
				return
			case <-ticker.C:
				if err := s.ProcessPendingWebhooks(ctx); err != nil {
					s.logger.Error().Err(err).Msg("Failed to process webhooks")
				}
			}
		}
	}()
}