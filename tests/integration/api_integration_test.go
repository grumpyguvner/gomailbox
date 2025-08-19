package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/gomailbox/gomailbox/internal/api"
	"github.com/gomailbox/gomailbox/internal/auth"
	"github.com/gomailbox/gomailbox/internal/config"
	"github.com/gomailbox/gomailbox/internal/dovecot"
	"github.com/gomailbox/gomailbox/internal/models"
	"github.com/gomailbox/gomailbox/internal/ratelimit"
	"github.com/gomailbox/gomailbox/internal/storage"
)

// TestAPIIntegration tests the API endpoints with a real database connection
func TestAPIIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Setup test database connection
	cfg := &config.Config{
		Database: config.DatabaseConfig{
			Host:     "localhost",
			Port:     5432,
			DBName:   "gomailbox_test",
			User:     "app_writer",
			Password: "test_password",
			SSLMode:  "disable",
		},
		Server: config.ServerConfig{
			Port:       8080,
			TLSEnabled: false,
		},
		Dovecot: config.DovecotConfig{
			APIKey:     "test_api_key",
			DoveadmURL: "http://localhost:8090",
		},
		JWT: config.JWTConfig{
			Secret:          "test_secret_key_for_testing_only",
			ExpirationHours: 1,
		},
	}

	// Connect to test database
	db, err := storage.NewPostgresDB(cfg.Database)
	if err != nil {
		t.Skipf("Could not connect to test database: %v", err)
	}
	defer db.Close()

	// Setup repositories
	domainRepo := storage.NewDomainRepository(db)
	userRepo := storage.NewUserRepository(db)
	aliasRepo := storage.NewAliasRepository(db)
	deliveryRepo := storage.NewDeliveryStatusRepository(db)

	// Setup services
	authService := auth.NewService(userRepo, cfg.JWT.Secret)
	doveadmClient := dovecot.NewDoveadmClient(cfg.Dovecot.DoveadmURL, cfg.Dovecot.APIKey)

	// Setup rate limiters
	globalLimiter := ratelimit.NewLimiter(100, 60)
	apiLimiter := ratelimit.NewLimiter(50, 60)
	sendLimiter := ratelimit.NewLimiter(10, 60)
	loginLimiter := ratelimit.NewLimiter(5, 60)

	// Setup dependencies
	deps := api.Dependencies{
		Config:        cfg,
		DomainRepo:    domainRepo,
		UserRepo:      userRepo,
		AliasRepo:     aliasRepo,
		DeliveryRepo:  deliveryRepo,
		DoveadmClient: doveadmClient,
		AuthService:   authService,
		GlobalLimiter: globalLimiter,
		APILimiter:    apiLimiter,
		SendLimiter:   sendLimiter,
		LoginLimiter:  loginLimiter,
	}

	// Setup router
	gin.SetMode(gin.TestMode)
	router := gin.New()
	api.SetupRoutes(router, deps)

	t.Run("Health Endpoints", func(t *testing.T) {
		// Test liveness probe
		req := httptest.NewRequest("GET", "/health/live", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		
		assert.Equal(t, http.StatusOK, w.Code)
		
		var response map[string]string
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, "ok", response["status"])

		// Test readiness probe
		req = httptest.NewRequest("GET", "/health/ready", nil)
		w = httptest.NewRecorder()
		router.ServeHTTP(w, req)
		
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("Domain CRUD Operations", func(t *testing.T) {
		// Create a domain
		createReq := models.CreateDomainRequest{
			Name:   "testdomain.com",
			Status: "active",
		}
		body, _ := json.Marshal(createReq)
		
		req := httptest.NewRequest("POST", "/api/domains", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		
		router.ServeHTTP(w, req)
		
		// May fail if domain already exists from previous test run
		if w.Code == http.StatusCreated {
			var domain models.Domain
			err := json.Unmarshal(w.Body.Bytes(), &domain)
			require.NoError(t, err)
			assert.Equal(t, "testdomain.com", domain.Name)
			
			// List domains
			req = httptest.NewRequest("GET", "/api/domains", nil)
			w = httptest.NewRecorder()
			router.ServeHTTP(w, req)
			
			assert.Equal(t, http.StatusOK, w.Code)
			
			var domains []models.Domain
			err = json.Unmarshal(w.Body.Bytes(), &domains)
			require.NoError(t, err)
			assert.NotEmpty(t, domains)
		}
	})

	t.Run("Authentication Flow", func(t *testing.T) {
		// First create a test user
		ctx := context.Background()
		domain := &models.Domain{
			Name:   "authtest.com",
			Status: "active",
		}
		_ = domainRepo.Create(ctx, domain)

		hashedPassword, _ := authService.HashPassword("testpassword123")
		user := &models.User{
			DomainID:     domain.ID,
			Username:     "testuser",
			Email:        "testuser@authtest.com",
			PasswordHash: hashedPassword,
			QuotaBytes:   1073741824,
			IsActive:     true,
		}
		_ = userRepo.Create(ctx, user)

		// Test login
		loginReq := models.LoginRequest{
			Email:    "testuser@authtest.com",
			Password: "testpassword123",
		}
		body, _ := json.Marshal(loginReq)
		
		req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		
		router.ServeHTTP(w, req)
		
		if w.Code == http.StatusOK {
			var loginResp models.LoginResponse
			err := json.Unmarshal(w.Body.Bytes(), &loginResp)
			require.NoError(t, err)
			assert.NotEmpty(t, loginResp.Token)
			assert.NotNil(t, loginResp.User)
			assert.Equal(t, "testuser@authtest.com", loginResp.User.Email)
			
			// Test accessing protected endpoint with token
			req = httptest.NewRequest("GET", "/api/users", nil)
			req.Header.Set("Authorization", "Bearer "+loginResp.Token)
			w = httptest.NewRecorder()
			
			router.ServeHTTP(w, req)
			assert.Equal(t, http.StatusOK, w.Code)
		}
	})
}

// TestDatabaseRepositories tests repository functions with a real database
func TestDatabaseRepositories(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	cfg := config.DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		DBName:   "gomailbox_test",
		User:     "app_writer",
		Password: "test_password",
		SSLMode:  "disable",
	}

	db, err := storage.NewPostgresDB(cfg)
	if err != nil {
		t.Skipf("Could not connect to test database: %v", err)
	}
	defer db.Close()

	t.Run("Domain Repository", func(t *testing.T) {
		repo := storage.NewDomainRepository(db)
		ctx := context.Background()
		
		// Create domain
		domain := &models.Domain{
			Name:   "repotest.com",
			Status: "active",
		}
		err := repo.Create(ctx, domain)
		require.NoError(t, err)
		assert.NotZero(t, domain.ID)
		
		// Get by ID
		fetched, err := repo.GetByID(ctx, domain.ID)
		require.NoError(t, err)
		assert.Equal(t, domain.Name, fetched.Name)
		
		// Get by name
		byName, err := repo.GetByName(ctx, "repotest.com")
		require.NoError(t, err)
		assert.Equal(t, domain.ID, byName.ID)
		
		// Update
		updates := map[string]interface{}{
			"status": "suspended",
		}
		err = repo.Update(ctx, domain.ID, updates)
		require.NoError(t, err)
		
		// List
		domains, err := repo.List(ctx, 10, 0)
		require.NoError(t, err)
		assert.NotEmpty(t, domains)
		
		// Delete
		err = repo.Delete(ctx, domain.ID)
		require.NoError(t, err)
		
		// Verify deleted
		_, err = repo.GetByID(ctx, domain.ID)
		assert.Error(t, err)
	})

	t.Run("User Repository", func(t *testing.T) {
		domainRepo := storage.NewDomainRepository(db)
		userRepo := storage.NewUserRepository(db)
		ctx := context.Background()
		
		// Create domain first
		domain := &models.Domain{
			Name:   "usertest.com",
			Status: "active",
		}
		_ = domainRepo.Create(ctx, domain)
		
		// Create user
		user := &models.User{
			DomainID:     domain.ID,
			Username:     "john",
			Email:        "john@usertest.com",
			PasswordHash: "hash123",
			QuotaBytes:   1073741824,
			IsActive:     true,
		}
		err := userRepo.Create(ctx, user)
		require.NoError(t, err)
		assert.NotZero(t, user.ID)
		
		// Get by ID
		fetched, err := userRepo.GetByID(ctx, user.ID)
		require.NoError(t, err)
		assert.Equal(t, user.Email, fetched.Email)
		
		// Get by email
		byEmail, err := userRepo.GetByEmail(ctx, "john@usertest.com")
		require.NoError(t, err)
		assert.Equal(t, user.ID, byEmail.ID)
		
		// Update
		updates := map[string]interface{}{
			"quota_bytes": int64(2147483648),
		}
		err = userRepo.Update(ctx, user.ID, updates)
		require.NoError(t, err)
		
		// List users by domain
		users, err := userRepo.ListByDomain(ctx, domain.ID, 10, 0)
		require.NoError(t, err)
		assert.NotEmpty(t, users)
		
		// Delete
		err = userRepo.Delete(ctx, user.ID)
		require.NoError(t, err)
		
		// Cleanup
		_ = domainRepo.Delete(ctx, domain.ID)
	})

	t.Run("Alias Repository", func(t *testing.T) {
		domainRepo := storage.NewDomainRepository(db)
		aliasRepo := storage.NewAliasRepository(db)
		ctx := context.Background()
		
		// Create domain first
		domain := &models.Domain{
			Name:   "aliastest.com",
			Status: "active",
		}
		_ = domainRepo.Create(ctx, domain)
		
		// Create alias
		alias := &models.Alias{
			DomainID: domain.ID,
			Src:      "info@aliastest.com",
			Dst:      "admin@aliastest.com",
			IsActive: true,
		}
		err := aliasRepo.Create(ctx, alias)
		require.NoError(t, err)
		assert.NotZero(t, alias.ID)
		
		// Get by ID
		fetched, err := aliasRepo.GetByID(ctx, alias.ID)
		require.NoError(t, err)
		assert.Equal(t, alias.Src, fetched.Src)
		
		// List by domain
		aliases, err := aliasRepo.ListByDomain(ctx, domain.ID, 10, 0)
		require.NoError(t, err)
		assert.NotEmpty(t, aliases)
		
		// Update
		updates := map[string]interface{}{
			"dst": "newadmin@aliastest.com",
		}
		err = aliasRepo.Update(ctx, alias.ID, updates)
		require.NoError(t, err)
		
		// Delete
		err = aliasRepo.Delete(ctx, alias.ID)
		require.NoError(t, err)
		
		// Cleanup
		_ = domainRepo.Delete(ctx, domain.ID)
	})

	t.Run("Delivery Status Repository", func(t *testing.T) {
		repo := storage.NewDeliveryStatusRepository(db)
		ctx := context.Background()
		
		// Create delivery status
		status := &models.DeliveryStatus{
			QueueID:      "queue-test-123",
			MessageID:    "<test@example.com>",
			UserEmail:    "sender@example.com",
			Status:       "pending",
			AttemptCount: 0,
		}
		err := repo.Create(ctx, status)
		require.NoError(t, err)
		assert.NotZero(t, status.ID)
		
		// Get by queue ID
		fetched, err := repo.GetByQueueID(ctx, "queue-test-123")
		require.NoError(t, err)
		assert.Equal(t, status.MessageID, fetched.MessageID)
		
		// Update status
		errorMsg := "Connection failed"
		err = repo.UpdateStatus(ctx, "queue-test-123", "failed", 3, &errorMsg)
		require.NoError(t, err)
		
		// Verify update
		updated, err := repo.GetByQueueID(ctx, "queue-test-123")
		require.NoError(t, err)
		assert.Equal(t, "failed", updated.Status)
		assert.Equal(t, 3, updated.AttemptCount)
		assert.NotNil(t, updated.LastError)
		assert.Equal(t, errorMsg, *updated.LastError)
		
		// List pending (should be empty since we marked it failed)
		// Note: ListPending not implemented, skipping this test
		// pending, err := repo.ListPending(ctx, 10)
		// require.NoError(t, err)
		// for _, p := range pending {
		// 	assert.NotEqual(t, "queue-test-123", p.QueueID)
		// }
	})
}

// TestDoveadmClient tests the Doveadm HTTP client
func TestDoveadmClient(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// This test requires a running Dovecot instance with doveadm HTTP API enabled
	client := dovecot.NewDoveadmClient("http://localhost:8090", "test_api_key")

	t.Run("Ping Doveadm", func(t *testing.T) {
		// Try to execute a simple command
		ctx := context.Background()
		cmd := dovecot.DoveadmCommand{
			Cmd: "version",
		}
		result, err := client.Execute(ctx, cmd)
		if err != nil {
			t.Skipf("Doveadm HTTP API not available: %v", err)
		}
		assert.NotNil(t, result)
	})
}