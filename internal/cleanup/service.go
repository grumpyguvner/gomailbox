package cleanup

import (
	"context"
	"time"

	"github.com/gomailbox/gomailbox/internal/storage"
	"github.com/rs/zerolog"
)

type Service struct {
	deliveryRepo   *storage.DeliveryStatusRepository
	webhookRepo    *storage.WebhookRepository
	retentionDays  int
	logger         zerolog.Logger
}

func NewService(deliveryRepo *storage.DeliveryStatusRepository, webhookRepo *storage.WebhookRepository, retentionDays int, logger zerolog.Logger) *Service {
	return &Service{
		deliveryRepo:   deliveryRepo,
		webhookRepo:    webhookRepo,
		retentionDays:  retentionDays,
		logger:         logger,
	}
}

// RunCleanup performs cleanup of old records
func (s *Service) RunCleanup(ctx context.Context) error {
	// Clean up old delivery status records
	if err := s.deliveryRepo.CleanupOld(ctx, s.retentionDays); err != nil {
		s.logger.Error().Err(err).Msg("Failed to cleanup old delivery records")
		return err
	}
	s.logger.Info().Int("retention_days", s.retentionDays).Msg("Cleaned up old delivery records")

	// Clean up old webhook events
	if err := s.cleanupOldWebhookEvents(ctx); err != nil {
		s.logger.Error().Err(err).Msg("Failed to cleanup old webhook events")
		return err
	}
	s.logger.Info().Int("retention_days", s.retentionDays).Msg("Cleaned up old webhook events")

	return nil
}

// cleanupOldWebhookEvents removes old webhook events
func (s *Service) cleanupOldWebhookEvents(ctx context.Context) error {
	query := `
		DELETE FROM webhook_events
		WHERE created_at < NOW() - INTERVAL '%d days'
		AND status IN ('delivered', 'failed')
	`
	
	// For webhook events, we'll use the same retention period
	return s.webhookRepo.ExecuteRaw(ctx, query, s.retentionDays)
}

// StartScheduler starts the cleanup scheduler
func (s *Service) StartScheduler(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		// Run cleanup immediately on startup
		if err := s.RunCleanup(ctx); err != nil {
			s.logger.Error().Err(err).Msg("Initial cleanup failed")
		}

		for {
			select {
			case <-ctx.Done():
				ticker.Stop()
				return
			case <-ticker.C:
				if err := s.RunCleanup(ctx); err != nil {
					s.logger.Error().Err(err).Msg("Scheduled cleanup failed")
				}
			}
		}
	}()
	s.logger.Info().Dur("interval", interval).Msg("Cleanup scheduler started")
}