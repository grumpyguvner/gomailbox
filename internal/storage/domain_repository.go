package storage

import (
	"context"
	"fmt"

	"github.com/gomailbox/gomailbox/internal/models"
	"github.com/jackc/pgx/v5"
)

type DomainRepository struct {
	db *PostgresDB
}

func NewDomainRepository(db *PostgresDB) *DomainRepository {
	return &DomainRepository{db: db}
}

func (r *DomainRepository) Create(ctx context.Context, domain *models.Domain) error {
	query := `
		INSERT INTO domains (name, status)
		VALUES ($1, $2)
		RETURNING id, created_at, updated_at
	`
	
	err := r.db.pool.QueryRow(ctx, query, domain.Name, domain.Status).Scan(
		&domain.ID,
		&domain.CreatedAt,
		&domain.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create domain: %w", err)
	}
	
	return nil
}

func (r *DomainRepository) GetByID(ctx context.Context, id int) (*models.Domain, error) {
	query := `
		SELECT id, name, status, created_at, updated_at
		FROM domains
		WHERE id = $1
	`
	
	var domain models.Domain
	err := r.db.pool.QueryRow(ctx, query, id).Scan(
		&domain.ID,
		&domain.Name,
		&domain.Status,
		&domain.CreatedAt,
		&domain.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("domain not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get domain: %w", err)
	}
	
	return &domain, nil
}

func (r *DomainRepository) GetByName(ctx context.Context, name string) (*models.Domain, error) {
	query := `
		SELECT id, name, status, created_at, updated_at
		FROM domains
		WHERE name = $1
	`
	
	var domain models.Domain
	err := r.db.pool.QueryRow(ctx, query, name).Scan(
		&domain.ID,
		&domain.Name,
		&domain.Status,
		&domain.CreatedAt,
		&domain.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("domain not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get domain: %w", err)
	}
	
	return &domain, nil
}

func (r *DomainRepository) List(ctx context.Context, limit, offset int) ([]*models.Domain, error) {
	query := `
		SELECT id, name, status, created_at, updated_at
		FROM domains
		ORDER BY name
		LIMIT $1 OFFSET $2
	`
	
	rows, err := r.db.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list domains: %w", err)
	}
	defer rows.Close()
	
	var domains []*models.Domain
	for rows.Next() {
		var domain models.Domain
		err := rows.Scan(
			&domain.ID,
			&domain.Name,
			&domain.Status,
			&domain.CreatedAt,
			&domain.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan domain: %w", err)
		}
		domains = append(domains, &domain)
	}
	
	return domains, nil
}

func (r *DomainRepository) Update(ctx context.Context, id int, updates map[string]interface{}) error {
	query := `
		UPDATE domains
		SET status = COALESCE($2, status), updated_at = NOW()
		WHERE id = $1
	`
	
	status, _ := updates["status"].(string)
	
	_, err := r.db.pool.Exec(ctx, query, id, status)
	if err != nil {
		return fmt.Errorf("failed to update domain: %w", err)
	}
	
	return nil
}

func (r *DomainRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM domains WHERE id = $1`
	
	result, err := r.db.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete domain: %w", err)
	}
	
	if result.RowsAffected() == 0 {
		return fmt.Errorf("domain not found")
	}
	
	return nil
}