package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gomailbox/gomailbox/internal/api"
	"github.com/gomailbox/gomailbox/internal/auth"
	"github.com/gomailbox/gomailbox/internal/cleanup"
	"github.com/gomailbox/gomailbox/internal/config"
	"github.com/gomailbox/gomailbox/internal/dovecot"
	"github.com/gomailbox/gomailbox/internal/ratelimit"
	"github.com/gomailbox/gomailbox/internal/sse"
	"github.com/gomailbox/gomailbox/internal/storage"
	"github.com/gomailbox/gomailbox/internal/webhook"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	// Initialize logger
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	// Initialize database connection
	db, err := storage.NewPostgresDB(cfg.Database)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer db.Close()

	// Migrations are handled by PostgreSQL container on startup
	// if err := storage.RunMigrations(cfg.Database.ConnectionString()); err != nil {
	// 	log.Fatal().Err(err).Msg("Failed to run migrations")
	// }

	// Initialize Dovecot client
	doveadmClient := dovecot.NewDoveadmClient(cfg.Dovecot.DoveadmURL, cfg.Dovecot.APIKey)

	// Initialize repositories
	domainRepo := storage.NewDomainRepository(db)
	userRepo := storage.NewUserRepository(db)
	aliasRepo := storage.NewAliasRepository(db)
	deliveryRepo := storage.NewDeliveryStatusRepository(db)
	webhookRepo := storage.NewWebhookRepository(db)

	// Initialize auth service
	authService := auth.NewService(userRepo, cfg.JWT.Secret)

	// Initialize webhook service
	webhookService := webhook.NewService(webhookRepo, log.Logger)
	// Start webhook processor in background
	ctx := context.Background()
	webhookService.StartProcessor(ctx, 10*time.Second)

	// Initialize cleanup service
	cleanupService := cleanup.NewService(deliveryRepo, webhookRepo, cfg.Cleanup.RetentionDays, log.Logger)
	// Start cleanup scheduler
	cleanupInterval := time.Duration(cfg.Cleanup.RunInterval) * time.Hour
	cleanupService.StartScheduler(ctx, cleanupInterval)

	// Initialize SSE hub
	sseHub := sse.NewHub(log.Logger)
	// Start SSE hub
	go sseHub.Run(ctx)

	// Initialize rate limiters
	globalLimiter := ratelimit.NewLimiter(cfg.Server.RateLimit, cfg.Server.RateLimit/10)    // 100 requests/10 per second
	apiLimiter := ratelimit.NewLimiter(cfg.Server.RateLimit/2, cfg.Server.RateLimit/20)     // 50 requests/5 per second
	sendLimiter := ratelimit.NewLimiter(10, 1)                                              // 10 sends/1 per second per user
	loginLimiter := ratelimit.NewLimiter(5, 1)                                              // 5 logins/1 per second per IP

	// Setup Gin router
	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// Convert API keys from config to internal format
	var apiKeys []api.APIKey
	for _, key := range cfg.APIKeys {
		apiKeys = append(apiKeys, api.APIKey{
			Key:         key.Key,
			Name:        key.Name,
			Permissions: key.Permissions,
		})
	}

	// Setup page routes first (must be before API routes for proper routing)
	api.SetupPageRoutes(router)

	// Setup API routes
	api.SetupRoutes(router, api.Dependencies{
		Config:         cfg,
		DomainRepo:     domainRepo,
		UserRepo:       userRepo,
		AliasRepo:      aliasRepo,
		DeliveryRepo:   deliveryRepo,
		WebhookRepo:    webhookRepo,
		DoveadmClient:  doveadmClient,
		AuthService:    authService,
		WebhookService: webhookService,
		SSEHub:         sseHub,
		GlobalLimiter:  globalLimiter,
		APILimiter:     apiLimiter,
		SendLimiter:    sendLimiter,
		LoginLimiter:   loginLimiter,
		APIKeys:        apiKeys,
	})

	// Create HTTP server
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		if cfg.Server.TLSEnabled {
			if cfg.Server.TLSCertPath == "" || cfg.Server.TLSKeyPath == "" {
				log.Fatal().Msg("TLS enabled but certificate or key path not configured")
			}
			log.Info().
				Int("port", cfg.Server.Port).
				Str("cert", cfg.Server.TLSCertPath).
				Str("key", cfg.Server.TLSKeyPath).
				Msg("Starting HTTPS server")
			if err := srv.ListenAndServeTLS(cfg.Server.TLSCertPath, cfg.Server.TLSKeyPath); err != nil && err != http.ErrServerClosed {
				log.Fatal().Err(err).Msg("Failed to start HTTPS server")
			}
		} else {
			log.Info().Int("port", cfg.Server.Port).Msg("Starting HTTP server")
			if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatal().Err(err).Msg("Failed to start HTTP server")
			}
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal().Err(err).Msg("Server forced to shutdown")
	}

	log.Info().Msg("Server exited")
}