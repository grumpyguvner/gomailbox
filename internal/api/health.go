package api

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gomailbox/gomailbox/internal/storage"
)

func healthLive(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "alive",
	})
}

func makeHealthReadyHandler(db *storage.PostgresDB) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()
		
		// Check database health
		dbHealthy := true
		var dbError string
		if err := db.HealthCheck(ctx); err != nil {
			dbHealthy = false
			dbError = err.Error()
		}
		
		// Get database stats
		stats := db.Stats()
		
		// Overall health status
		healthy := dbHealthy
		
		statusCode := http.StatusOK
		if !healthy {
			statusCode = http.StatusServiceUnavailable
		}
		
		response := gin.H{
			"status": "ready",
			"healthy": healthy,
			"checks": gin.H{
				"database": gin.H{
					"healthy": dbHealthy,
					"error": dbError,
					"stats": gin.H{
						"total_conns": stats.TotalConns(),
						"idle_conns": stats.IdleConns(),
						"acquired_conns": stats.AcquiredConns(),
					},
				},
			},
		}
		
		c.JSON(statusCode, response)
	}
}

func healthReady(c *gin.Context) {
	// Fallback implementation if not properly initialized
	c.JSON(http.StatusOK, gin.H{
		"status": "ready",
	})
}