package api

import (
	"github.com/gin-gonic/gin"
	"github.com/gomailbox/gomailbox/internal/auth"
	"github.com/gomailbox/gomailbox/internal/config"
	"github.com/gomailbox/gomailbox/internal/dovecot"
	"github.com/gomailbox/gomailbox/internal/ratelimit"
	"github.com/gomailbox/gomailbox/internal/sse"
	"github.com/gomailbox/gomailbox/internal/storage"
	"github.com/gomailbox/gomailbox/internal/webhook"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog/log"
)

type Dependencies struct {
	Config          *config.Config
	DomainRepo      *storage.DomainRepository
	UserRepo        *storage.UserRepository
	AliasRepo       *storage.AliasRepository
	DeliveryRepo    *storage.DeliveryStatusRepository
	WebhookRepo     *storage.WebhookRepository
	DoveadmClient   *dovecot.DoveadmClient
	AuthService     *auth.Service
	WebhookService  *webhook.Service
	SSEHub          *sse.Hub
	GlobalLimiter   *ratelimit.Limiter
	APILimiter      *ratelimit.Limiter
	SendLimiter     *ratelimit.Limiter
	LoginLimiter    *ratelimit.Limiter
	APIKeys         []APIKey
}

func SetupRoutes(router *gin.Engine, deps Dependencies) {
	// Apply security middleware
	router.Use(securityHeadersMiddleware())
	
	// Apply HTTPS redirect if TLS is enabled
	if deps.Config.Server.TLSEnabled {
		router.Use(httpsRedirectMiddleware())
	}
	
	// Apply CORS middleware with configuration
	router.Use(corsMiddleware(
		deps.Config.CORS.AllowedOrigins,
		deps.Config.CORS.AllowedMethods,
		deps.Config.CORS.AllowedHeaders,
		deps.Config.CORS.AllowCredentials,
		deps.Config.CORS.MaxAge,
	))
	
	// Apply Prometheus metrics middleware
	router.Use(prometheusMiddleware())
	
	// Apply global rate limiting
	router.Use(rateLimitMiddleware(deps.GlobalLimiter))

	// CSRF protection removed - using SameSite cookies instead

	// Health check endpoints
	router.GET("/health/live", healthLive)
	router.GET("/health/ready", healthReady)
	
	// Prometheus metrics endpoint
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// API v1 routes
	v1 := router.Group("/api/v1")
	v1.Use(apiRateLimitMiddleware(deps.APILimiter))
	{
		// Public endpoints with login rate limiting
		v1.POST("/login", loginRateLimitMiddleware(deps.LoginLimiter), loginHandler(deps))
		
		// Refresh endpoint - doesn't need full auth, just valid (possibly expired) token
		v1.POST("/refresh", refreshHandler(deps))
		v1.GET("/session", checkSessionHandler(deps))

		// Protected endpoints (require authentication)
		protected := v1.Group("/")
		protected.Use(authMiddleware(deps.AuthService))
		{
			// Auth operations
			protected.POST("/logout", logoutHandler(deps))
			
			// Domain management
			protected.POST("/domains", createDomainHandler(deps))
			protected.GET("/domains", listDomainsHandler(deps))
			protected.GET("/domains/:id", getDomainHandler(deps))
			protected.PUT("/domains/:id", updateDomainHandler(deps))
			protected.DELETE("/domains/:id", deleteDomainHandler(deps))

			// User management
			protected.POST("/users", createUserHandler(deps))
			protected.GET("/users", listUsersHandler(deps))
			protected.GET("/users/:id", getUserHandler(deps))
			protected.PUT("/users/:id", updateUserHandler(deps))
			protected.DELETE("/users/:id", deleteUserHandler(deps))

			// Alias management
			protected.POST("/aliases", createAliasHandler(deps))
			protected.GET("/aliases", listAliasesHandler(deps))
			protected.GET("/aliases/:id", getAliasHandler(deps))
			protected.PUT("/aliases/:id", updateAliasHandler(deps))
			protected.DELETE("/aliases/:id", deleteAliasHandler(deps))

			// Mail operations
			protected.POST("/send", sendRateLimitMiddleware(deps.SendLimiter), sendMessageHandler(deps))
			protected.GET("/send/status/:queue_id", getDeliveryStatusHandler(deps))

			// Mailbox management
			protected.POST("/mailboxes", createMailboxHandler(deps))
			protected.GET("/mailboxes", listMailboxesHandler(deps))
			protected.DELETE("/mailboxes", deleteMailboxHandler(deps))

			// Search
			protected.GET("/messages/search", searchMessagesHandler(deps))
			protected.GET("/messages/:uid", getMessageHandler(deps))
			protected.GET("/messages/:uid/raw", getRawMessageHandler(deps))

			// Quota
			protected.GET("/quota/:user", getQuotaHandler(deps))
			protected.POST("/quota/recalc", recalcQuotaHandler(deps))

			// Webhook management
			webhookDeps := WebhookDependencies{
				WebhookRepo:    deps.WebhookRepo,
				WebhookService: deps.WebhookService,
			}
			protected.POST("/webhooks", createWebhookHandler(webhookDeps))
			protected.GET("/webhooks", listWebhooksHandler(webhookDeps))
			protected.GET("/webhooks/:id", getWebhookHandler(webhookDeps))
			protected.PUT("/webhooks/:id", updateWebhookHandler(webhookDeps))
			protected.DELETE("/webhooks/:id", deleteWebhookHandler(webhookDeps))
			protected.POST("/webhooks/:id/test", testWebhookHandler(webhookDeps))

			// SSE endpoint for real-time updates
			if deps.SSEHub != nil {
				sseHandler := sse.NewHandler(deps.SSEHub, log.Logger)
				protected.GET("/events", sseHandler.HandleSSE)
				protected.GET("/events/status", sseHandler.HandleStatus)
			}
		}

		// Admin endpoints (require API key authentication)
		admin := v1.Group("/admin")
		if len(deps.APIKeys) > 0 {
			admin.Use(apiKeyAuthMiddleware(deps.APIKeys))
			{
				// System health and metrics
				admin.GET("/health", requirePermission("health"), adminHealthHandler(deps))
				admin.GET("/metrics", requirePermission("metrics"), adminMetricsHandler(deps))
				
				// User management (admin)
				admin.GET("/users", requirePermission("users:read"), listAllUsersHandler(deps))
				admin.POST("/users", requirePermission("users:write"), adminCreateUserHandler(deps))
				admin.DELETE("/users/:id", requirePermission("users:delete"), adminDeleteUserHandler(deps))
				admin.PUT("/users/:id/quota", requirePermission("users:write"), adminUpdateQuotaHandler(deps))
				
				// Domain management (admin)
				admin.GET("/domains", requirePermission("domains:read"), listAllDomainsHandler(deps))
				admin.POST("/domains", requirePermission("domains:write"), adminCreateDomainHandler(deps))
				admin.DELETE("/domains/:id", requirePermission("domains:delete"), adminDeleteDomainHandler(deps))
				
				// Webhook management (admin)
				admin.GET("/webhooks", requirePermission("webhooks:read"), adminListWebhooksHandler(deps))
				admin.DELETE("/webhooks/:id", requirePermission("webhooks:delete"), adminDeleteWebhookHandler(deps))
				
				// Delivery status (admin)
				admin.GET("/delivery/status", requirePermission("delivery:read"), adminDeliveryStatusHandler(deps))
				admin.POST("/delivery/retry/:queue_id", requirePermission("delivery:write"), adminRetryDeliveryHandler(deps))
				
				// System operations
				admin.POST("/quota/recalc-all", requirePermission("system:write"), adminRecalcAllQuotasHandler(deps))
				admin.POST("/cleanup/run", requirePermission("system:write"), adminRunCleanupHandler(deps))
			}
		}
	}
}