package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// SetupPageRoutes configures routes for serving web pages
func SetupPageRoutes(router *gin.Engine) {
	// Serve the webmail directory for static files
	router.Static("/webmail", "./web")
	
	// Serve main page - redirect to webmail
	router.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/webmail/index.html")
	})
}

// isAuthenticated checks if the user has a valid JWT token
func isAuthenticated(c *gin.Context) bool {
	token, err := c.Cookie("jwt_token")
	if err != nil || token == "" {
		return false
	}
	
	// We need the auth service to validate, but we don't have it here
	// For now, just check if cookie exists
	// TODO: Properly validate token
	return true
}