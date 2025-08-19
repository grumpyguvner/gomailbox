package storage

import (
	"context"
	"fmt"

	"github.com/gomailbox/gomailbox/internal/models"
	"github.com/jackc/pgx/v5"
)

type DeliveryStatusRepository struct {
	db *PostgresDB
}

func NewDeliveryStatusRepository(db *PostgresDB) *DeliveryStatusRepository {
	return &DeliveryStatusRepository{db: db}
}

func (r *DeliveryStatusRepository) Create(ctx context.Context, status *models.DeliveryStatus) error {
	query := `
		INSERT INTO delivery_status (queue_id, message_id, user_email, status, attempt_count, last_error)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`
	
	err := r.db.pool.QueryRow(ctx, query,
		status.QueueID,
		status.MessageID,
		status.UserEmail,
		status.Status,
		status.AttemptCount,
		status.LastError,
	).Scan(
		&status.ID,
		&status.CreatedAt,
		&status.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create delivery status: %w", err)
	}
	
	return nil
}

func (r *DeliveryStatusRepository) GetByQueueID(ctx context.Context, queueID string) (*models.DeliveryStatus, error) {
	query := `
		SELECT id, queue_id, message_id, user_email, status, attempt_count, last_error, created_at, updated_at
		FROM delivery_status
		WHERE queue_id = $1
	`
	
	var status models.DeliveryStatus
	err := r.db.pool.QueryRow(ctx, query, queueID).Scan(
		&status.ID,
		&status.QueueID,
		&status.MessageID,
		&status.UserEmail,
		&status.Status,
		&status.AttemptCount,
		&status.LastError,
		&status.CreatedAt,
		&status.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("delivery status not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get delivery status: %w", err)
	}
	
	return &status, nil
}

func (r *DeliveryStatusRepository) UpdateStatus(ctx context.Context, queueID string, newStatus string, attemptCount int, lastError *string) error {
	query := `
		UPDATE delivery_status
		SET 
			status = $2,
			attempt_count = $3,
			last_error = $4,
			updated_at = NOW()
		WHERE queue_id = $1
	`
	
	_, err := r.db.pool.Exec(ctx, query, queueID, newStatus, attemptCount, lastError)
	if err != nil {
		return fmt.Errorf("failed to update delivery status: %w", err)
	}
	
	return nil
}

func (r *DeliveryStatusRepository) ListByUser(ctx context.Context, userEmail string, limit, offset int) ([]*models.DeliveryStatus, error) {
	query := `
		SELECT id, queue_id, message_id, user_email, status, attempt_count, last_error, created_at, updated_at
		FROM delivery_status
		WHERE user_email = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	
	rows, err := r.db.pool.Query(ctx, query, userEmail, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list delivery statuses: %w", err)
	}
	defer rows.Close()
	
	var statuses []*models.DeliveryStatus
	for rows.Next() {
		var status models.DeliveryStatus
		err := rows.Scan(
			&status.ID,
			&status.QueueID,
			&status.MessageID,
			&status.UserEmail,
			&status.Status,
			&status.AttemptCount,
			&status.LastError,
			&status.CreatedAt,
			&status.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan delivery status: %w", err)
		}
		statuses = append(statuses, &status)
	}
	
	return statuses, nil
}

func (r *DeliveryStatusRepository) CleanupOld(ctx context.Context, days int) error {
	query := `
		DELETE FROM delivery_status
		WHERE created_at < NOW() - INTERVAL '%d days'
	`
	
	_, err := r.db.pool.Exec(ctx, fmt.Sprintf(query, days))
	if err != nil {
		return fmt.Errorf("failed to cleanup old delivery statuses: %w", err)
	}
	
	return nil
}