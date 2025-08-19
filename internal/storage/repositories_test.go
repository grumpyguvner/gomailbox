package storage

import (
	"context"
	"testing"
	"time"

	"github.com/gomailbox/gomailbox/internal/config"
	"github.com/gomailbox/gomailbox/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// getTestDB returns a test database connection
// Skip test if database is not available
func getTestDB(t *testing.T) *PostgresDB {
	if testing.Short() {
		t.Skip("Skipping database test in short mode")
	}

	cfg := config.DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		DBName:   "gomailbox_test",
		User:     "app_writer",
		Password: "test_password",
		SSLMode:  "disable",
	}

	db, err := NewPostgresDB(cfg)
	if err != nil {
		t.Skipf("Could not connect to test database: %v", err)
	}

	return db
}

func TestDomainRepository(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	repo := NewDomainRepository(db)
	ctx := context.Background()

	// Clean up any existing test data
	testDomainName := "test-domain-" + time.Now().Format("20060102150405") + ".com"

	t.Run("Create and Get Domain", func(t *testing.T) {
		domain := &models.Domain{
			Name:   testDomainName,
			Status: "active",
		}

		// Create domain
		err := repo.Create(ctx, domain)
		require.NoError(t, err)
		assert.NotZero(t, domain.ID)
		assert.NotZero(t, domain.CreatedAt)
		assert.NotZero(t, domain.UpdatedAt)

		// Get by ID
		fetched, err := repo.GetByID(ctx, domain.ID)
		require.NoError(t, err)
		assert.Equal(t, domain.Name, fetched.Name)
		assert.Equal(t, domain.Status, fetched.Status)

		// Get by name
		byName, err := repo.GetByName(ctx, testDomainName)
		require.NoError(t, err)
		assert.Equal(t, domain.ID, byName.ID)

		// Cleanup
		_ = repo.Delete(ctx, domain.ID)
	})

	t.Run("List Domains", func(t *testing.T) {
		// Create test domains
		domain1 := &models.Domain{
			Name:   "list-test-1-" + time.Now().Format("20060102150405") + ".com",
			Status: "active",
		}
		domain2 := &models.Domain{
			Name:   "list-test-2-" + time.Now().Format("20060102150405") + ".com",
			Status: "active",
		}

		_ = repo.Create(ctx, domain1)
		_ = repo.Create(ctx, domain2)

		// List domains
		domains, err := repo.List(ctx, 100, 0)
		require.NoError(t, err)
		assert.NotEmpty(t, domains)

		// Cleanup
		_ = repo.Delete(ctx, domain1.ID)
		_ = repo.Delete(ctx, domain2.ID)
	})

	t.Run("Update Domain", func(t *testing.T) {
		domain := &models.Domain{
			Name:   "update-test-" + time.Now().Format("20060102150405") + ".com",
			Status: "active",
		}

		_ = repo.Create(ctx, domain)

		// Update status
		updates := map[string]interface{}{
			"status": "suspended",
		}
		err := repo.Update(ctx, domain.ID, updates)
		require.NoError(t, err)

		// Verify update
		updated, _ := repo.GetByID(ctx, domain.ID)
		assert.Equal(t, "suspended", updated.Status)

		// Cleanup
		_ = repo.Delete(ctx, domain.ID)
	})

	t.Run("Delete Domain", func(t *testing.T) {
		domain := &models.Domain{
			Name:   "delete-test-" + time.Now().Format("20060102150405") + ".com",
			Status: "active",
		}

		_ = repo.Create(ctx, domain)

		// Delete domain
		err := repo.Delete(ctx, domain.ID)
		require.NoError(t, err)

		// Verify deletion
		_, err = repo.GetByID(ctx, domain.ID)
		assert.Error(t, err)
	})
}

func TestUserRepository(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	domainRepo := NewDomainRepository(db)
	userRepo := NewUserRepository(db)
	ctx := context.Background()

	// Create test domain
	domain := &models.Domain{
		Name:   "user-test-domain-" + time.Now().Format("20060102150405") + ".com",
		Status: "active",
	}
	_ = domainRepo.Create(ctx, domain)
	defer domainRepo.Delete(ctx, domain.ID)

	t.Run("Create and Get User", func(t *testing.T) {
		user := &models.User{
			DomainID:     domain.ID,
			Username:     "testuser",
			Email:        "testuser@" + domain.Name,
			PasswordHash: "hash123",
			QuotaBytes:   1073741824,
			IsActive:     true,
		}

		// Create user
		err := userRepo.Create(ctx, user)
		require.NoError(t, err)
		assert.NotZero(t, user.ID)

		// Get by ID
		fetched, err := userRepo.GetByID(ctx, user.ID)
		require.NoError(t, err)
		assert.Equal(t, user.Email, fetched.Email)

		// Get by email
		byEmail, err := userRepo.GetByEmail(ctx, user.Email)
		require.NoError(t, err)
		assert.Equal(t, user.ID, byEmail.ID)

		// Cleanup
		_ = userRepo.Delete(ctx, user.ID)
	})

	t.Run("List Users by Domain", func(t *testing.T) {
		user1 := &models.User{
			DomainID:     domain.ID,
			Username:     "listuser1",
			Email:        "listuser1@" + domain.Name,
			PasswordHash: "hash1",
			QuotaBytes:   1073741824,
			IsActive:     true,
		}
		user2 := &models.User{
			DomainID:     domain.ID,
			Username:     "listuser2",
			Email:        "listuser2@" + domain.Name,
			PasswordHash: "hash2",
			QuotaBytes:   1073741824,
			IsActive:     true,
		}

		_ = userRepo.Create(ctx, user1)
		_ = userRepo.Create(ctx, user2)

		// List users by domain
		users, err := userRepo.ListByDomain(ctx, domain.ID, 10, 0)
		require.NoError(t, err)
		assert.Len(t, users, 2)

		// Cleanup
		_ = userRepo.Delete(ctx, user1.ID)
		_ = userRepo.Delete(ctx, user2.ID)
	})

	t.Run("Update User", func(t *testing.T) {
		user := &models.User{
			DomainID:     domain.ID,
			Username:     "updateuser",
			Email:        "updateuser@" + domain.Name,
			PasswordHash: "oldhash",
			QuotaBytes:   1073741824,
			IsActive:     true,
		}

		_ = userRepo.Create(ctx, user)

		// Update password and quota
		updates := map[string]interface{}{
			"password_hash": "newhash",
			"quota_bytes":   int64(2147483648),
		}
		err := userRepo.Update(ctx, user.ID, updates)
		require.NoError(t, err)

		// Verify update
		updated, _ := userRepo.GetByID(ctx, user.ID)
		assert.Equal(t, "newhash", updated.PasswordHash)
		assert.Equal(t, int64(2147483648), updated.QuotaBytes)

		// Cleanup
		_ = userRepo.Delete(ctx, user.ID)
	})
}

func TestAliasRepository(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	domainRepo := NewDomainRepository(db)
	aliasRepo := NewAliasRepository(db)
	ctx := context.Background()

	// Create test domain
	domain := &models.Domain{
		Name:   "alias-test-domain-" + time.Now().Format("20060102150405") + ".com",
		Status: "active",
	}
	_ = domainRepo.Create(ctx, domain)
	defer domainRepo.Delete(ctx, domain.ID)

	t.Run("Create and Get Alias", func(t *testing.T) {
		alias := &models.Alias{
			DomainID: domain.ID,
			Src:      "info@" + domain.Name,
			Dst:      "admin@" + domain.Name,
			IsActive: true,
		}

		// Create alias
		err := aliasRepo.Create(ctx, alias)
		require.NoError(t, err)
		assert.NotZero(t, alias.ID)

		// Get by ID
		fetched, err := aliasRepo.GetByID(ctx, alias.ID)
		require.NoError(t, err)
		assert.Equal(t, alias.Src, fetched.Src)
		assert.Equal(t, alias.Dst, fetched.Dst)

		// Cleanup
		_ = aliasRepo.Delete(ctx, alias.ID)
	})

	t.Run("List Aliases by Domain", func(t *testing.T) {
		alias1 := &models.Alias{
			DomainID: domain.ID,
			Src:      "support@" + domain.Name,
			Dst:      "admin@" + domain.Name,
			IsActive: true,
		}
		alias2 := &models.Alias{
			DomainID: domain.ID,
			Src:      "sales@" + domain.Name,
			Dst:      "admin@" + domain.Name,
			IsActive: true,
		}

		_ = aliasRepo.Create(ctx, alias1)
		_ = aliasRepo.Create(ctx, alias2)

		// List aliases by domain
		aliases, err := aliasRepo.ListByDomain(ctx, domain.ID, 10, 0)
		require.NoError(t, err)
		assert.Len(t, aliases, 2)

		// Cleanup
		_ = aliasRepo.Delete(ctx, alias1.ID)
		_ = aliasRepo.Delete(ctx, alias2.ID)
	})
}

func TestDeliveryStatusRepository(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	repo := NewDeliveryStatusRepository(db)
	ctx := context.Background()

	t.Run("Create and Get Delivery Status", func(t *testing.T) {
		status := &models.DeliveryStatus{
			QueueID:      "queue-" + time.Now().Format("20060102150405"),
			MessageID:    "<test@example.com>",
			UserEmail:    "sender@example.com",
			Status:       "pending",
			AttemptCount: 0,
		}

		// Create status
		err := repo.Create(ctx, status)
		require.NoError(t, err)
		assert.NotZero(t, status.ID)

		// Get by queue ID
		fetched, err := repo.GetByQueueID(ctx, status.QueueID)
		require.NoError(t, err)
		assert.Equal(t, status.MessageID, fetched.MessageID)
		assert.Equal(t, status.UserEmail, fetched.UserEmail)
	})

	t.Run("Update Delivery Status", func(t *testing.T) {
		status := &models.DeliveryStatus{
			QueueID:      "queue-update-" + time.Now().Format("20060102150405"),
			MessageID:    "<update@example.com>",
			UserEmail:    "updater@example.com",
			Status:       "pending",
			AttemptCount: 0,
		}

		_ = repo.Create(ctx, status)

		// Update status to failed with error
		errorMsg := "Connection timeout"
		err := repo.UpdateStatus(ctx, status.QueueID, "failed", 3, &errorMsg)
		require.NoError(t, err)

		// Verify update
		updated, _ := repo.GetByQueueID(ctx, status.QueueID)
		assert.Equal(t, "failed", updated.Status)
		assert.Equal(t, 3, updated.AttemptCount)
		assert.NotNil(t, updated.LastError)
		assert.Equal(t, errorMsg, *updated.LastError)
	})

	t.Run("List Pending Statuses", func(t *testing.T) {
		// Create pending status
		pendingStatus := &models.DeliveryStatus{
			QueueID:      "queue-pending-" + time.Now().Format("20060102150405"),
			MessageID:    "<pending@example.com>",
			UserEmail:    "pending@example.com",
			Status:       "pending",
			AttemptCount: 0,
		}
		_ = repo.Create(ctx, pendingStatus)

		// Create delivered status (should not appear in pending list)
		deliveredStatus := &models.DeliveryStatus{
			QueueID:      "queue-delivered-" + time.Now().Format("20060102150405"),
			MessageID:    "<delivered@example.com>",
			UserEmail:    "delivered@example.com",
			Status:       "delivered",
			AttemptCount: 1,
		}
		_ = repo.Create(ctx, deliveredStatus)

		// List pending
		// ListPending method needs to be implemented
		// For now, we'll query pending statuses directly
		pending := []*models.DeliveryStatus{}
		query := `SELECT id, queue_id, message_id, user_email, status, attempt_count, last_error, created_at, updated_at FROM delivery_status WHERE status = 'pending' LIMIT $1`
		rows, err := db.pool.Query(ctx, query, 10)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var ds models.DeliveryStatus
				err := rows.Scan(&ds.ID, &ds.QueueID, &ds.MessageID, &ds.UserEmail,
					&ds.Status, &ds.AttemptCount, &ds.LastError,
					&ds.CreatedAt, &ds.UpdatedAt)
				if err == nil {
					pending = append(pending, &ds)
				}
			}
		}
		require.NoError(t, err)
		
		// Check that our pending status is in the list
		found := false
		for _, p := range pending {
			if p.QueueID == pendingStatus.QueueID {
				found = true
				break
			}
			// Make sure delivered status is not in the list
			assert.NotEqual(t, deliveredStatus.QueueID, p.QueueID)
		}
		assert.True(t, found, "Pending status should be in the list")
	})
}