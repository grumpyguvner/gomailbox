package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gomailbox/gomailbox/internal/auth"
	"github.com/gomailbox/gomailbox/internal/metrics"
	"github.com/gomailbox/gomailbox/internal/ratelimit"
)

func authMiddleware(authService *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		// First try to get JWT from cookie
		token, err := c.Cookie("jwt_token")
		if err != nil || token == "" {
			// Fallback to Authorization header for API clients
			authHeader := c.GetHeader("Authorization")
			if authHeader == "" {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
				c.Abort()
				return
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header format"})
				c.Abort()
				return
			}
			token = parts[1]
		}

		claims, err := authService.ValidateToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			c.Abort()
			return
		}

		// Store user info in context
		c.Set("user_id", claims.UserID)
		c.Set("user_email", claims.Email)
		c.Next()
	}
}

func corsMiddleware(allowedOrigins []string, allowedMethods []string, allowedHeaders []string, allowCredentials bool, maxAge int) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		
		// Check if origin is allowed
		originAllowed := false
		if len(allowedOrigins) == 0 {
			// Development mode - allow localhost origins
			if strings.HasPrefix(origin, "http://localhost") || strings.HasPrefix(origin, "http://127.0.0.1") {
				originAllowed = true
			}
		} else {
			// Production mode - check against allowed list
			for _, allowed := range allowedOrigins {
				if origin == allowed {
					originAllowed = true
					break
				}
			}
		}
		
		if originAllowed {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
		}
		
		if allowCredentials {
			c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		}
		
		if len(allowedHeaders) > 0 {
			c.Writer.Header().Set("Access-Control-Allow-Headers", strings.Join(allowedHeaders, ", "))
		}
		
		if len(allowedMethods) > 0 {
			c.Writer.Header().Set("Access-Control-Allow-Methods", strings.Join(allowedMethods, ", "))
		}
		
		if maxAge > 0 {
			c.Writer.Header().Set("Access-Control-Max-Age", fmt.Sprintf("%d", maxAge))
		}

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

func rateLimitMiddleware(limiter *ratelimit.Limiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get client IP for rate limiting
		clientIP := c.ClientIP()
		key := ratelimit.GetKeyForIP(clientIP)
		
		if !limiter.Allow(key) {
			metrics.RecordRateLimitExceeded("global", c.Request.URL.Path)
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded. Please try again later.",
			})
			c.Abort()
			return
		}
		
		c.Next()
	}
}

func apiRateLimitMiddleware(limiter *ratelimit.Limiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Use a stricter rate limit for API endpoints
		clientIP := c.ClientIP()
		key := ratelimit.GetKeyForIP(clientIP)
		
		if !limiter.Allow(key) {
			metrics.RecordRateLimitExceeded("api", c.Request.URL.Path)
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "API rate limit exceeded. Please try again later.",
			})
			c.Abort()
			return
		}
		
		c.Next()
	}
}

func sendRateLimitMiddleware(limiter *ratelimit.Limiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Special rate limiting for send endpoint
		userID := c.GetString("user_id")
		if userID == "" {
			userID = c.ClientIP() // Fallback to IP if no user
		}
		
		key := ratelimit.GetKeyForEndpoint("send", userID)
		
		if !limiter.Allow(key) {
			metrics.RecordRateLimitExceeded("send", "/api/v1/send")
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Send rate limit exceeded. Please wait before sending more emails.",
			})
			c.Abort()
			return
		}
		
		c.Next()
	}
}

func loginRateLimitMiddleware(limiter *ratelimit.Limiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Rate limit login attempts by IP
		clientIP := c.ClientIP()
		key := ratelimit.GetKeyForEndpoint("login", clientIP)
		
		if !limiter.Allow(key) {
			metrics.RecordRateLimitExceeded("login", "/api/v1/login")
			metrics.RecordAuthentication("rate_limited")
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Too many login attempts. Please try again later.",
			})
			c.Abort()
			return
		}
		
		c.Next()
	}
}

func securityHeadersMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// HTTPS/Security headers
		c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline' https://cdn.tailwindcss.com https://cdnjs.cloudflare.com; style-src 'self' 'unsafe-inline' https://cdn.tailwindcss.com https://cdnjs.cloudflare.com; font-src 'self' https://cdnjs.cloudflare.com; img-src 'self' data:; connect-src 'self';")
		
		c.Next()
	}
}

func httpsRedirectMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetHeader("X-Forwarded-Proto") == "http" {
			httpsURL := "https://" + c.Request.Host + c.Request.RequestURI
			c.Redirect(http.StatusMovedPermanently, httpsURL)
			c.Abort()
			return
		}
		c.Next()
	}
}

func prometheusMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method

		// Process request
		c.Next()

		// Record metrics
		duration := time.Since(start).Seconds()
		status := strconv.Itoa(c.Writer.Status())

		// Record API metrics
		metrics.APIRequestsTotal.WithLabelValues(method, path, status).Inc()
		metrics.APIRequestDuration.WithLabelValues(method, path).Observe(duration)
	}
}