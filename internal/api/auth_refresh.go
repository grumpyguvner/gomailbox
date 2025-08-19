package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/gomailbox/gomailbox/internal/metrics"
)

// refreshHandler validates existing JWT and issues a new one
func refreshHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get token from cookie
		tokenString, err := c.Cookie("jwt_token")
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "No token found"})
			return
		}

		// Parse and validate token (even if expired, we check signature)
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(deps.Config.JWT.Secret), nil
		})

		if err != nil && err.Error() != "token is expired" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token claims"})
			return
		}

		// Check if token is not too old (e.g., within 7 days even if expired)
		if exp, ok := claims["exp"].(float64); ok {
			expTime := time.Unix(int64(exp), 0)
			if time.Since(expTime) > 7*24*time.Hour {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Token too old, please login again"})
				return
			}
		}

		// Extract user info from claims
		userID, _ := claims["user_id"].(float64)
		email, _ := claims["email"].(string)

		// Generate new token
		newToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id": int(userID),
			"email":   email,
			"exp":     time.Now().Add(time.Duration(deps.Config.JWT.ExpirationHours) * time.Hour).Unix(),
			"iat":     time.Now().Unix(),
		})

		newTokenString, err := newToken.SignedString([]byte(deps.Config.JWT.Secret))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
			return
		}

		// Set new JWT as httpOnly cookie
		secure := !deps.Config.IsDevelopment()
		sameSite := http.SameSiteStrictMode
		if deps.Config.IsDevelopment() {
			sameSite = http.SameSiteLaxMode
		}

		c.SetSameSite(sameSite)
		c.SetCookie(
			"jwt_token",
			newTokenString,
			deps.Config.JWT.ExpirationHours * 3600, // Convert hours to seconds
			"/",
			"",
			secure,
			true,
		)

		metrics.RecordAuthentication("refresh")
		c.JSON(http.StatusOK, gin.H{
			"message": "Token refreshed successfully",
			"expires_in": deps.Config.JWT.ExpirationHours * 3600,
		})
	}
}

// checkSessionHandler returns current session status
func checkSessionHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user from context (set by auth middleware)
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"authenticated": false})
			return
		}

		email, _ := c.Get("email")
		
		// Get token to check expiry
		tokenString, _ := c.Cookie("jwt_token")
		token, _ := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(deps.Config.JWT.Secret), nil
		})

		var expiresIn int64
		if token != nil {
			if claims, ok := token.Claims.(jwt.MapClaims); ok {
				if exp, ok := claims["exp"].(float64); ok {
					expiresIn = int64(exp) - time.Now().Unix()
				}
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"authenticated": true,
			"user_id": userID,
			"email": email,
			"expires_in": expiresIn,
		})
	}
}