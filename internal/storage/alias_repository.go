package storage

import (
	"context"
	"fmt"

	"github.com/gomailbox/gomailbox/internal/models"
	"github.com/jackc/pgx/v5"
)

type AliasRepository struct {
	db *PostgresDB
}

func NewAliasRepository(db *PostgresDB) *AliasRepository {
	return &AliasRepository{db: db}
}

func (r *AliasRepository) Create(ctx context.Context, alias *models.Alias) error {
	query := `
		INSERT INTO aliases (domain_id, src, dst, is_active)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`
	
	err := r.db.pool.QueryRow(ctx, query,
		alias.DomainID,
		alias.Src,
		alias.Dst,
		alias.IsActive,
	).Scan(
		&alias.ID,
		&alias.CreatedAt,
		&alias.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create alias: %w", err)
	}
	
	return nil
}

func (r *AliasRepository) GetByID(ctx context.Context, id int) (*models.Alias, error) {
	query := `
		SELECT id, domain_id, src, dst, is_active, created_at, updated_at
		FROM aliases
		WHERE id = $1
	`
	
	var alias models.Alias
	err := r.db.pool.QueryRow(ctx, query, id).Scan(
		&alias.ID,
		&alias.DomainID,
		&alias.Src,
		&alias.Dst,
		&alias.IsActive,
		&alias.CreatedAt,
		&alias.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("alias not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get alias: %w", err)
	}
	
	return &alias, nil
}

func (r *AliasRepository) ListByDomain(ctx context.Context, domainID int, limit, offset int) ([]*models.Alias, error) {
	query := `
		SELECT id, domain_id, src, dst, is_active, created_at, updated_at
		FROM aliases
		WHERE domain_id = $1
		ORDER BY src
		LIMIT $2 OFFSET $3
	`
	
	rows, err := r.db.pool.Query(ctx, query, domainID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list aliases: %w", err)
	}
	defer rows.Close()
	
	var aliases []*models.Alias
	for rows.Next() {
		var alias models.Alias
		err := rows.Scan(
			&alias.ID,
			&alias.DomainID,
			&alias.Src,
			&alias.Dst,
			&alias.IsActive,
			&alias.CreatedAt,
			&alias.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan alias: %w", err)
		}
		aliases = append(aliases, &alias)
	}
	
	return aliases, nil
}

func (r *AliasRepository) Update(ctx context.Context, id int, updates map[string]interface{}) error {
	query := `
		UPDATE aliases
		SET 
			dst = COALESCE($2, dst),
			is_active = COALESCE($3, is_active),
			updated_at = NOW()
		WHERE id = $1
	`
	
	dst, _ := updates["dst"].(string)
	isActive, _ := updates["is_active"].(bool)
	
	_, err := r.db.pool.Exec(ctx, query, id, dst, isActive)
	if err != nil {
		return fmt.Errorf("failed to update alias: %w", err)
	}
	
	return nil
}

func (r *AliasRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM aliases WHERE id = $1`
	
	result, err := r.db.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete alias: %w", err)
	}
	
	if result.RowsAffected() == 0 {
		return fmt.Errorf("alias not found")
	}
	
	return nil
}