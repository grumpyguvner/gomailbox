package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gomailbox/gomailbox/internal/models"
	"github.com/gomailbox/gomailbox/internal/storage"
	"github.com/gomailbox/gomailbox/internal/webhook"
)

// WebhookDependencies contains webhook-related dependencies
type WebhookDependencies struct {
	WebhookRepo    *storage.WebhookRepository
	WebhookService *webhook.Service
}

func createWebhookHandler(deps WebhookDependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.CreateWebhookRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		endpoint := &models.WebhookEndpoint{
			URL:        req.URL,
			Secret:     req.Secret,
			Events:     req.Events,
			IsActive:   true,
			MaxRetries: req.MaxRetries,
		}

		if endpoint.MaxRetries == 0 {
			endpoint.MaxRetries = 3 // Default to 3 retries
		}

		if err := deps.WebhookRepo.CreateEndpoint(c.Request.Context(), endpoint); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create webhook"})
			return
		}

		c.JSON(http.StatusCreated, endpoint)
	}
}

func listWebhooksHandler(deps WebhookDependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		eventType := c.Query("event_type")
		if eventType == "" {
			eventType = "delivery.status" // Default event type
		}

		endpoints, err := deps.WebhookRepo.ListActiveEndpoints(c.Request.Context(), eventType)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list webhooks"})
			return
		}

		c.JSON(http.StatusOK, endpoints)
	}
}

func getWebhookHandler(deps WebhookDependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid webhook ID"})
			return
		}

		endpoint, err := deps.WebhookRepo.GetEndpointByID(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Webhook not found"})
			return
		}

		c.JSON(http.StatusOK, endpoint)
	}
}

func updateWebhookHandler(deps WebhookDependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid webhook ID"})
			return
		}

		var req models.UpdateWebhookRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		updates := make(map[string]interface{})
		if req.URL != nil {
			updates["url"] = *req.URL
		}
		if req.Secret != nil {
			updates["secret"] = *req.Secret
		}
		if req.Events != nil {
			updates["events"] = req.Events
		}
		if req.IsActive != nil {
			updates["is_active"] = *req.IsActive
		}
		if req.MaxRetries != nil {
			updates["max_retries"] = *req.MaxRetries
		}

		if err := deps.WebhookRepo.UpdateEndpoint(c.Request.Context(), id, updates); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update webhook"})
			return
		}

		// Get updated endpoint
		endpoint, err := deps.WebhookRepo.GetEndpointByID(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve updated webhook"})
			return
		}

		c.JSON(http.StatusOK, endpoint)
	}
}

func deleteWebhookHandler(deps WebhookDependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid webhook ID"})
			return
		}

		if err := deps.WebhookRepo.DeleteEndpoint(c.Request.Context(), id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete webhook"})
			return
		}

		c.JSON(http.StatusNoContent, nil)
	}
}

func testWebhookHandler(deps WebhookDependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid webhook ID"})
			return
		}

		// Get the endpoint
		endpoint, err := deps.WebhookRepo.GetEndpointByID(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Webhook not found"})
			return
		}

		// Send a test webhook
		testPayload := map[string]interface{}{
			"test":    true,
			"message": "This is a test webhook",
		}

		event := &models.WebhookEvent{
			EndpointID: endpoint.ID,
			EventType:  "test",
			Payload:    testPayload,
			Status:     "pending",
			Attempts:   0,
		}

		if err := deps.WebhookRepo.CreateEvent(c.Request.Context(), event); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to queue test webhook"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Test webhook queued successfully",
			"event_id": event.ID,
		})
	}
}