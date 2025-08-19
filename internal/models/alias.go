package models

import (
	"time"
)

type Alias struct {
	ID        int       `json:"id" db:"id"`
	DomainID  int       `json:"domain_id" db:"domain_id"`
	Src       string    `json:"src" db:"src"`
	Dst       string    `json:"dst" db:"dst"`
	IsActive  bool      `json:"is_active" db:"is_active"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type CreateAliasRequest struct {
	Domain string `json:"domain" binding:"required,hostname"`
	Src    string `json:"src" binding:"required"`
	Dst    string `json:"dst" binding:"required"`
}

type UpdateAliasRequest struct {
	Dst      *string `json:"dst,omitempty"`
	IsActive *bool   `json:"is_active,omitempty"`
}