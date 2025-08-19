package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gomailbox/gomailbox/internal/auth"
	"github.com/gomailbox/gomailbox/internal/config"
	"github.com/gomailbox/gomailbox/internal/models"
	"github.com/gomailbox/gomailbox/internal/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Simple E2E test that focuses on database operations without Dovecot

func setupSimpleTest(t *testing.T) (*gin.Engine, *storage.PostgresDB, func()) {
	if testing.Short() {
		t.Skip("Skipping e2e test in short mode")
	}

	// Initialize database
	dbConfig := config.DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		DBName:   "gomailbox_test",
		User:     "app_writer",
		Password: "test_password",
		SSLMode:  "disable",
	}

	db, err := storage.NewPostgresDB(dbConfig)
	if err != nil {
		t.Skipf("Could not connect to test database: %v", err)
	}

	// Initialize repositories
	domainRepo := storage.NewDomainRepository(db)
	userRepo := storage.NewUserRepository(db)
	aliasRepo := storage.NewAliasRepository(db)
	deliveryRepo := storage.NewDeliveryStatusRepository(db)

	// Initialize auth service
	authService := auth.NewService(userRepo, "test-secret-key")

	// Setup Gin router
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(gin.Recovery())

	// API routes
	api := router.Group("/api")

	// Login endpoint
	api.POST("/login", func(c *gin.Context) {
		var req models.LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		resp, err := authService.Login(c.Request.Context(), req.Email, req.Password)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, resp)
	})

	// Simple auth middleware
	authMiddleware := func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			c.Abort()
			return
		}

		// Remove "Bearer " prefix
		if len(token) > 7 && token[:7] == "Bearer " {
			token = token[7:]
		}

		claims, err := authService.ValidateToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("email", claims.Email)
		c.Next()
	}

	// Protected routes
	protected := api.Group("/")
	protected.Use(authMiddleware)

	// Domain endpoints
	protected.POST("/domains", func(c *gin.Context) {
		var req models.CreateDomainRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		domain := &models.Domain{
			Name:   req.Name,
			Status: req.Status,
		}

		if err := domainRepo.Create(c.Request.Context(), domain); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, domain)
	})

	protected.GET("/domains", func(c *gin.Context) {
		domains, err := domainRepo.List(c.Request.Context(), 100, 0)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, domains)
	})

	// User endpoints
	protected.POST("/users", func(c *gin.Context) {
		var req struct {
			DomainID   int    `json:"domain_id" binding:"required"`
			Username   string `json:"username" binding:"required"`
			Email      string `json:"email" binding:"required,email"`
			Password   string `json:"password" binding:"required,min=8"`
			QuotaBytes int64  `json:"quota_bytes"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Hash password
		passwordHash, err := authService.HashPassword(req.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		user := &models.User{
			DomainID:     req.DomainID,
			Username:     req.Username,
			Email:        req.Email,
			PasswordHash: passwordHash,
			QuotaBytes:   req.QuotaBytes,
			IsActive:     true,
		}

		if err := userRepo.Create(c.Request.Context(), user); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, user)
	})

	protected.GET("/users/:domain_id", func(c *gin.Context) {
		domainID, err := strconv.Atoi(c.Param("domain_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid domain_id"})
			return
		}
		users, err := userRepo.ListByDomain(c.Request.Context(), domainID, 100, 0)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, users)
	})

	// Alias endpoints
	protected.POST("/aliases", func(c *gin.Context) {
		var req struct {
			DomainID int    `json:"domain_id" binding:"required"`
			Src      string `json:"src" binding:"required,email"`
			Dst      string `json:"dst" binding:"required,email"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		alias := &models.Alias{
			DomainID: req.DomainID,
			Src:      req.Src,
			Dst:      req.Dst,
			IsActive: true,
		}

		if err := aliasRepo.Create(c.Request.Context(), alias); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, alias)
	})

	// Delivery status endpoint
	protected.POST("/delivery-status", func(c *gin.Context) {
		var status models.DeliveryStatus
		if err := c.ShouldBindJSON(&status); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := deliveryRepo.Create(c.Request.Context(), &status); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, status)
	})

	protected.GET("/delivery-status/:queue_id", func(c *gin.Context) {
		queueID := c.Param("queue_id")
		status, err := deliveryRepo.GetByQueueID(c.Request.Context(), queueID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, status)
	})

	// Cleanup function
	cleanup := func() {
		db.Close()
	}

	return router, db, cleanup
}

func makeSimpleRequest(router *gin.Engine, method, path string, body interface{}, token string) *httptest.ResponseRecorder {
	var reqBody io.Reader
	if body != nil {
		jsonBody, _ := json.Marshal(body)
		reqBody = bytes.NewBuffer(jsonBody)
	}

	req, _ := http.NewRequest(method, path, reqBody)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func TestSimpleE2E_DomainUserFlow(t *testing.T) {
	router, db, cleanup := setupSimpleTest(t)
	defer cleanup()

	ctx := context.Background()

	// Create test domain for authentication
	domainRepo := storage.NewDomainRepository(db)
	testDomain := &models.Domain{
		Name:   fmt.Sprintf("auth-test-%d.com", time.Now().Unix()),
		Status: "active",
	}
	err := domainRepo.Create(ctx, testDomain)
	require.NoError(t, err)
	defer domainRepo.Delete(ctx, testDomain.ID)

	// Create test user for authentication
	userRepo := storage.NewUserRepository(db)
	authService := auth.NewService(userRepo, "test-secret-key")
	passwordHash, err := authService.HashPassword("testpass123")
	require.NoError(t, err)

	testUser := &models.User{
		DomainID:     testDomain.ID,
		Username:     "testuser",
		Email:        fmt.Sprintf("testuser@%s", testDomain.Name),
		PasswordHash: passwordHash,
		QuotaBytes:   1073741824,
		IsActive:     true,
	}
	err = userRepo.Create(ctx, testUser)
	require.NoError(t, err)
	defer userRepo.Delete(ctx, testUser.ID)

	// Login to get token
	loginReq := map[string]interface{}{
		"email":    testUser.Email,
		"password": "testpass123",
	}
	resp := makeSimpleRequest(router, "POST", "/api/login", loginReq, "")
	assert.Equal(t, http.StatusOK, resp.Code)

	var loginResp map[string]interface{}
	err = json.Unmarshal(resp.Body.Bytes(), &loginResp)
	require.NoError(t, err)
	token := loginResp["token"].(string)

	t.Run("Create and List Domains", func(t *testing.T) {
		// Create domain
		domainReq := map[string]interface{}{
			"name":   fmt.Sprintf("test-%d.com", time.Now().Unix()),
			"status": "active",
		}
		resp := makeSimpleRequest(router, "POST", "/api/domains", domainReq, token)
		assert.Equal(t, http.StatusCreated, resp.Code)

		var domain map[string]interface{}
		err := json.Unmarshal(resp.Body.Bytes(), &domain)
		require.NoError(t, err)
		domainID := int(domain["id"].(float64))

		// List domains
		resp = makeSimpleRequest(router, "GET", "/api/domains", nil, token)
		assert.Equal(t, http.StatusOK, resp.Code)

		var domains []map[string]interface{}
		err = json.Unmarshal(resp.Body.Bytes(), &domains)
		require.NoError(t, err)
		assert.NotEmpty(t, domains)

		// Cleanup
		domainRepo.Delete(ctx, domainID)
	})

	t.Run("Create and List Users", func(t *testing.T) {
		// Create domain first
		newDomain := &models.Domain{
			Name:   fmt.Sprintf("user-test-%d.com", time.Now().Unix()),
			Status: "active",
		}
		err := domainRepo.Create(ctx, newDomain)
		require.NoError(t, err)
		defer domainRepo.Delete(ctx, newDomain.ID)

		// Create user
		userReq := map[string]interface{}{
			"domain_id":    newDomain.ID,
			"username":     "newuser",
			"email":        fmt.Sprintf("newuser@%s", newDomain.Name),
			"password":     "password123",
			"quota_bytes":  536870912,
		}
		resp := makeSimpleRequest(router, "POST", "/api/users", userReq, token)
		assert.Equal(t, http.StatusCreated, resp.Code)

		var user map[string]interface{}
		err = json.Unmarshal(resp.Body.Bytes(), &user)
		require.NoError(t, err)
		userID := int(user["id"].(float64))

		// List users by domain
		resp = makeSimpleRequest(router, "GET", fmt.Sprintf("/api/users/%d", newDomain.ID), nil, token)
		assert.Equal(t, http.StatusOK, resp.Code)

		var users []map[string]interface{}
		err = json.Unmarshal(resp.Body.Bytes(), &users)
		require.NoError(t, err)
		assert.NotEmpty(t, users)

		// Cleanup
		userRepo.Delete(ctx, userID)
	})

	t.Run("Create Alias", func(t *testing.T) {
		// Use existing test domain
		aliasReq := map[string]interface{}{
			"domain_id": testDomain.ID,
			"src":       fmt.Sprintf("info@%s", testDomain.Name),
			"dst":       testUser.Email,
		}
		resp := makeSimpleRequest(router, "POST", "/api/aliases", aliasReq, token)
		assert.Equal(t, http.StatusCreated, resp.Code)

		var alias map[string]interface{}
		err := json.Unmarshal(resp.Body.Bytes(), &alias)
		require.NoError(t, err)
		aliasID := int(alias["id"].(float64))

		// Cleanup
		aliasRepo := storage.NewAliasRepository(db)
		aliasRepo.Delete(ctx, aliasID)
	})

	t.Run("Track Delivery Status", func(t *testing.T) {
		// Create delivery status
		statusReq := map[string]interface{}{
			"queue_id":      fmt.Sprintf("queue-%d", time.Now().Unix()),
			"message_id":    "<test@example.com>",
			"user_email":    testUser.Email,
			"status":        "pending",
			"attempt_count": 0,
		}
		resp := makeSimpleRequest(router, "POST", "/api/delivery-status", statusReq, token)
		assert.Equal(t, http.StatusCreated, resp.Code)

		var status map[string]interface{}
		err := json.Unmarshal(resp.Body.Bytes(), &status)
		require.NoError(t, err)
		queueID := status["queue_id"].(string)

		// Get delivery status
		resp = makeSimpleRequest(router, "GET", "/api/delivery-status/"+queueID, nil, token)
		assert.Equal(t, http.StatusOK, resp.Code)

		var fetchedStatus map[string]interface{}
		err = json.Unmarshal(resp.Body.Bytes(), &fetchedStatus)
		require.NoError(t, err)
		assert.Equal(t, queueID, fetchedStatus["queue_id"])
	})
}

func TestSimpleE2E_Authentication(t *testing.T) {
	router, db, cleanup := setupSimpleTest(t)
	defer cleanup()

	ctx := context.Background()

	// Setup test data
	domainRepo := storage.NewDomainRepository(db)
	userRepo := storage.NewUserRepository(db)
	authService := auth.NewService(userRepo, "test-secret-key")

	testDomain := &models.Domain{
		Name:   fmt.Sprintf("auth-test-%d.com", time.Now().Unix()),
		Status: "active",
	}
	err := domainRepo.Create(ctx, testDomain)
	require.NoError(t, err)
	defer domainRepo.Delete(ctx, testDomain.ID)

	passwordHash, err := authService.HashPassword("correctpass")
	require.NoError(t, err)

	testUser := &models.User{
		DomainID:     testDomain.ID,
		Username:     "authtest",
		Email:        fmt.Sprintf("authtest@%s", testDomain.Name),
		PasswordHash: passwordHash,
		QuotaBytes:   1073741824,
		IsActive:     true,
	}
	err = userRepo.Create(ctx, testUser)
	require.NoError(t, err)
	defer userRepo.Delete(ctx, testUser.ID)

	t.Run("Successful Login", func(t *testing.T) {
		loginReq := map[string]interface{}{
			"email":    testUser.Email,
			"password": "correctpass",
		}
		resp := makeSimpleRequest(router, "POST", "/api/login", loginReq, "")
		assert.Equal(t, http.StatusOK, resp.Code)

		var loginResp map[string]interface{}
		err := json.Unmarshal(resp.Body.Bytes(), &loginResp)
		require.NoError(t, err)
		assert.NotEmpty(t, loginResp["token"])
	})

	t.Run("Failed Login - Wrong Password", func(t *testing.T) {
		loginReq := map[string]interface{}{
			"email":    testUser.Email,
			"password": "wrongpass",
		}
		resp := makeSimpleRequest(router, "POST", "/api/login", loginReq, "")
		assert.Equal(t, http.StatusUnauthorized, resp.Code)
	})

	t.Run("Failed Login - Non-existent User", func(t *testing.T) {
		loginReq := map[string]interface{}{
			"email":    "nonexistent@example.com",
			"password": "anypass",
		}
		resp := makeSimpleRequest(router, "POST", "/api/login", loginReq, "")
		assert.Equal(t, http.StatusUnauthorized, resp.Code)
	})

	t.Run("Access Protected Route Without Token", func(t *testing.T) {
		resp := makeSimpleRequest(router, "GET", "/api/domains", nil, "")
		assert.Equal(t, http.StatusUnauthorized, resp.Code)
	})

	t.Run("Access Protected Route With Invalid Token", func(t *testing.T) {
		resp := makeSimpleRequest(router, "GET", "/api/domains", nil, "invalid-token")
		assert.Equal(t, http.StatusUnauthorized, resp.Code)
	})

	t.Run("Access Protected Route With Valid Token", func(t *testing.T) {
		// Get valid token
		loginReq := map[string]interface{}{
			"email":    testUser.Email,
			"password": "correctpass",
		}
		resp := makeSimpleRequest(router, "POST", "/api/login", loginReq, "")
		require.Equal(t, http.StatusOK, resp.Code)

		var loginResp map[string]interface{}
		err := json.Unmarshal(resp.Body.Bytes(), &loginResp)
		require.NoError(t, err)
		token := loginResp["token"].(string)

		// Access protected route
		resp = makeSimpleRequest(router, "GET", "/api/domains", nil, token)
		assert.Equal(t, http.StatusOK, resp.Code)
	})
}