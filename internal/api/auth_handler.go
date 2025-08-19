package api

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gomailbox/gomailbox/internal/metrics"
	"github.com/gomailbox/gomailbox/internal/models"
)

func loginHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		response, err := deps.AuthService.Login(c.Request.Context(), req.Email, req.Password)
		if err != nil {
			metrics.RecordAuthentication("failed")
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}

		// Set JWT as httpOnly cookie
		secure := !deps.Config.IsDevelopment() // Secure only in production
		sameSite := http.SameSiteStrictMode
		if deps.Config.IsDevelopment() {
			sameSite = http.SameSiteLaxMode // More lenient for development
		}
		
		c.SetSameSite(sameSite)
		c.SetCookie(
			"jwt_token",           // cookie name
			response.Token,        // JWT token value
			86400,                 // max age: 24 hours
			"/",                   // path
			"",                    // domain (let browser handle)
			secure,                // secure flag (HTTPS only in production)
			true,                  // httpOnly - prevents JS access
		)

		metrics.RecordAuthentication("success")
		// Don't send token in response body anymore
		c.JSON(http.StatusOK, gin.H{
			"message": "Login successful",
			"email": req.Email,
		})
	}
}

func refreshTokenHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the token from the Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "authorization header required"})
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header format"})
			return
		}

		response, err := deps.AuthService.RefreshToken(c.Request.Context(), parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, response)
	}
}

func logoutHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Clear the JWT cookie
		c.SetCookie(
			"jwt_token",    // cookie name
			"",             // empty value
			-1,             // max age -1 = delete cookie
			"/",            // path
			"",             // domain
			false,          // secure
			true,           // httpOnly
		)
		
		// Get user info from context (set by auth middleware)
		userEmail := c.GetString("user_email")
		if userEmail != "" {
			metrics.RecordAuthentication("logout")
		}
		
		c.JSON(http.StatusOK, gin.H{
			"message": "Successfully logged out",
		})
	}
}