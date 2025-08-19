package storage

import (
	"context"
	"fmt"

	"github.com/gomailbox/gomailbox/internal/models"
	"github.com/jackc/pgx/v5"
)

type UserRepository struct {
	db *PostgresDB
}

func NewUserRepository(db *PostgresDB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user *models.User) error {
	query := `
		INSERT INTO users (domain_id, username, password_hash, quota_bytes, is_active)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, email, created_at, updated_at
	`
	
	err := r.db.pool.QueryRow(ctx, query, 
		user.DomainID,
		user.Username,
		user.PasswordHash,
		user.QuotaBytes,
		user.IsActive,
	).Scan(
		&user.ID,
		&user.Email,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	
	return nil
}

func (r *UserRepository) GetByID(ctx context.Context, id int) (*models.User, error) {
	query := `
		SELECT id, domain_id, username, email, password_hash, quota_bytes, is_active, created_at, updated_at
		FROM users
		WHERE id = $1
	`
	
	var user models.User
	err := r.db.pool.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.DomainID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.QuotaBytes,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	
	return &user, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `
		SELECT id, domain_id, username, email, password_hash, quota_bytes, is_active, created_at, updated_at
		FROM users_view
		WHERE email = $1
	`
	
	var user models.User
	err := r.db.pool.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.DomainID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.QuotaBytes,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	
	return &user, nil
}

func (r *UserRepository) ListByDomain(ctx context.Context, domainID int, limit, offset int) ([]*models.User, error) {
	query := `
		SELECT id, domain_id, username, email, password_hash, quota_bytes, is_active, created_at, updated_at
		FROM users
		WHERE domain_id = $1
		ORDER BY username
		LIMIT $2 OFFSET $3
	`
	
	rows, err := r.db.pool.Query(ctx, query, domainID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	defer rows.Close()
	
	var users []*models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(
			&user.ID,
			&user.DomainID,
			&user.Username,
			&user.Email,
			&user.PasswordHash,
			&user.QuotaBytes,
			&user.IsActive,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, &user)
	}
	
	return users, nil
}

func (r *UserRepository) Update(ctx context.Context, id int, updates map[string]interface{}) error {
	query := `
		UPDATE users
		SET 
			password_hash = COALESCE($2, password_hash),
			quota_bytes = COALESCE($3, quota_bytes),
			is_active = COALESCE($4, is_active),
			updated_at = NOW()
		WHERE id = $1
	`
	
	passwordHash, _ := updates["password_hash"].(string)
	quotaBytes, _ := updates["quota_bytes"].(int64)
	isActive, _ := updates["is_active"].(bool)
	
	_, err := r.db.pool.Exec(ctx, query, id, passwordHash, quotaBytes, isActive)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	
	return nil
}

func (r *UserRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM users WHERE id = $1`
	
	result, err := r.db.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	
	if result.RowsAffected() == 0 {
		return fmt.Errorf("user not found")
	}
	
	return nil
}