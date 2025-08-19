package api

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gomailbox/gomailbox/internal/auth"
)

// APIKey represents an API key with permissions
type APIKey struct {
	Key         string
	Name        string
	Permissions []string
}

// apiKeyAuthMiddleware validates API key authentication for admin endpoints
func apiKeyAuthMiddleware(validAPIKeys []APIKey) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check for API key in Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			// Check for API key in X-API-Key header
			authHeader = c.GetHeader("X-API-Key")
		}
		
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "API key required"})
			c.Abort()
			return
		}

		// Remove "Bearer " prefix if present
		apiKey := strings.TrimPrefix(authHeader, "Bearer ")
		apiKey = strings.TrimSpace(apiKey)

		// Validate API key
		var authenticated bool
		var authenticatedKey *APIKey
		
		for _, validKey := range validAPIKeys {
			// Use constant-time comparison to prevent timing attacks
			if subtle.ConstantTimeCompare([]byte(apiKey), []byte(validKey.Key)) == 1 {
				authenticated = true
				authenticatedKey = &validKey
				break
			}
		}

		if !authenticated {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid API key"})
			c.Abort()
			return
		}

		// Store API key info in context
		c.Set("api_key_name", authenticatedKey.Name)
		c.Set("api_key_permissions", authenticatedKey.Permissions)
		c.Set("is_api_key_auth", true)

		c.Next()
	}
}

// requirePermission checks if the API key has the required permission
func requirePermission(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip permission check if not using API key auth
		isAPIKeyAuth, exists := c.Get("is_api_key_auth")
		if !exists || !isAPIKeyAuth.(bool) {
			c.Next()
			return
		}

		permissions, exists := c.Get("api_key_permissions")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{"error": "No permissions found"})
			c.Abort()
			return
		}

		perms, ok := permissions.([]string)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid permissions format"})
			c.Abort()
			return
		}

		// Check for wildcard permission
		for _, p := range perms {
			if p == "*" || p == permission {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
		c.Abort()
	}
}

// combinedAuthMiddleware allows either JWT or API key authentication
func combinedAuthMiddleware(authService *auth.Service, apiKeys []APIKey) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check for API key first
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			authHeader = c.GetHeader("X-API-Key")
		}

		// If we have an API key header, try API key auth
		if authHeader != "" && !strings.HasPrefix(strings.ToLower(authHeader), "bearer ey") {
			// Looks like an API key, not a JWT
			apiKeyAuthMiddleware(apiKeys)(c)
			if c.IsAborted() {
				return
			}
		} else {
			// Try JWT authentication
			authMiddleware(authService)(c)
			if c.IsAborted() {
				return
			}
		}
	}
}