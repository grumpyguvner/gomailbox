package storage

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/gomailbox/gomailbox/internal/models"
	"github.com/lib/pq"
)

type WebhookRepository struct {
	db *PostgresDB
}

func NewWebhookRepository(db *PostgresDB) *WebhookRepository {
	return &WebhookRepository{db: db}
}

// CreateEndpoint creates a new webhook endpoint
func (r *WebhookRepository) CreateEndpoint(ctx context.Context, endpoint *models.WebhookEndpoint) error {
	query := `
		INSERT INTO webhook_endpoints (url, secret, events, is_active, max_retries, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
		RETURNING id, created_at, updated_at`

	err := r.db.pool.QueryRow(ctx, query,
		endpoint.URL,
		endpoint.Secret,
		pq.Array(endpoint.Events),
		endpoint.IsActive,
		endpoint.MaxRetries,
	).Scan(&endpoint.ID, &endpoint.CreatedAt, &endpoint.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create webhook endpoint: %w", err)
	}
	return nil
}

// GetEndpointByID retrieves a webhook endpoint by ID
func (r *WebhookRepository) GetEndpointByID(ctx context.Context, id int) (*models.WebhookEndpoint, error) {
	query := `
		SELECT id, url, secret, events, is_active, max_retries, created_at, updated_at
		FROM webhook_endpoints
		WHERE id = $1`

	var endpoint models.WebhookEndpoint
	err := r.db.pool.QueryRow(ctx, query, id).Scan(
		&endpoint.ID,
		&endpoint.URL,
		&endpoint.Secret,
		pq.Array(&endpoint.Events),
		&endpoint.IsActive,
		&endpoint.MaxRetries,
		&endpoint.CreatedAt,
		&endpoint.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get webhook endpoint: %w", err)
	}
	return &endpoint, nil
}

// ListActiveEndpoints retrieves all active webhook endpoints for specific events
func (r *WebhookRepository) ListActiveEndpoints(ctx context.Context, eventType string) ([]*models.WebhookEndpoint, error) {
	query := `
		SELECT id, url, secret, events, is_active, max_retries, created_at, updated_at
		FROM webhook_endpoints
		WHERE is_active = true AND $1 = ANY(events)`

	rows, err := r.db.pool.Query(ctx, query, eventType)
	if err != nil {
		return nil, fmt.Errorf("failed to list webhook endpoints: %w", err)
	}
	defer rows.Close()

	var endpoints []*models.WebhookEndpoint
	for rows.Next() {
		var endpoint models.WebhookEndpoint
		err := rows.Scan(
			&endpoint.ID,
			&endpoint.URL,
			&endpoint.Secret,
			pq.Array(&endpoint.Events),
			&endpoint.IsActive,
			&endpoint.MaxRetries,
			&endpoint.CreatedAt,
			&endpoint.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan webhook endpoint: %w", err)
		}
		endpoints = append(endpoints, &endpoint)
	}

	return endpoints, nil
}

// UpdateEndpoint updates a webhook endpoint
func (r *WebhookRepository) UpdateEndpoint(ctx context.Context, id int, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}

	// Build dynamic update query
	setClauses := []string{}
	args := []interface{}{id}
	argCount := 2

	for field, value := range updates {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", field, argCount))
		args = append(args, value)
		argCount++
	}

	query := fmt.Sprintf(
		"UPDATE webhook_endpoints SET %s, updated_at = NOW() WHERE id = $1",
		join(setClauses, ", "),
	)

	_, err := r.db.pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to update webhook endpoint: %w", err)
	}
	return nil
}

// join is a helper function to join strings
func join(items []string, sep string) string {
	result := ""
	for i, item := range items {
		if i > 0 {
			result += sep
		}
		result += item
	}
	return result
}

// DeleteEndpoint deletes a webhook endpoint
func (r *WebhookRepository) DeleteEndpoint(ctx context.Context, id int) error {
	query := `DELETE FROM webhook_endpoints WHERE id = $1`
	_, err := r.db.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete webhook endpoint: %w", err)
	}
	return nil
}

// CreateEvent creates a new webhook event in the queue
func (r *WebhookRepository) CreateEvent(ctx context.Context, event *models.WebhookEvent) error {
	payloadJSON, err := json.Marshal(event.Payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	query := `
		INSERT INTO webhook_events (endpoint_id, event_type, payload, status, attempts, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		RETURNING id, created_at`

	err = r.db.pool.QueryRow(ctx, query,
		event.EndpointID,
		event.EventType,
		payloadJSON,
		event.Status,
		event.Attempts,
	).Scan(&event.ID, &event.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create webhook event: %w", err)
	}
	return nil
}

// GetPendingEvents retrieves pending webhook events for processing
func (r *WebhookRepository) GetPendingEvents(ctx context.Context, limit int) ([]*models.WebhookEvent, error) {
	query := `
		SELECT we.id, we.endpoint_id, we.event_type, we.payload, we.status, 
		       we.attempts, we.last_attempt, we.last_error, we.created_at
		FROM webhook_events we
		JOIN webhook_endpoints wep ON we.endpoint_id = wep.id
		WHERE we.status = 'pending' 
			AND we.attempts < wep.max_retries
			AND (we.last_attempt IS NULL OR we.last_attempt < NOW() - INTERVAL '1 minute' * POW(2, we.attempts))
		ORDER BY we.created_at
		LIMIT $1`

	rows, err := r.db.pool.Query(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending webhook events: %w", err)
	}
	defer rows.Close()

	var events []*models.WebhookEvent
	for rows.Next() {
		var event models.WebhookEvent
		var payloadJSON []byte
		err := rows.Scan(
			&event.ID,
			&event.EndpointID,
			&event.EventType,
			&payloadJSON,
			&event.Status,
			&event.Attempts,
			&event.LastAttempt,
			&event.LastError,
			&event.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan webhook event: %w", err)
		}

		if err := json.Unmarshal(payloadJSON, &event.Payload); err != nil {
			return nil, fmt.Errorf("failed to unmarshal payload: %w", err)
		}

		events = append(events, &event)
	}

	return events, nil
}

// UpdateEventStatus updates the status of a webhook event
func (r *WebhookRepository) UpdateEventStatus(ctx context.Context, eventID int, status string, attempts int, lastError *string) error {
	query := `
		UPDATE webhook_events 
		SET status = $2, attempts = $3, last_attempt = NOW(), last_error = $4
		WHERE id = $1`

	_, err := r.db.pool.Exec(ctx, query, eventID, status, attempts, lastError)
	if err != nil {
		return fmt.Errorf("failed to update webhook event status: %w", err)
	}
	return nil
}

// ExecuteRaw executes a raw SQL query with formatting
func (r *WebhookRepository) ExecuteRaw(ctx context.Context, query string, args ...interface{}) error {
	formattedQuery := fmt.Sprintf(query, args...)
	_, err := r.db.pool.Exec(ctx, formattedQuery)
	if err != nil {
		return fmt.Errorf("failed to execute raw query: %w", err)
	}
	return nil
}