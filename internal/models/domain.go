package models

import (
	"time"
)

type Domain struct {
	ID        int       `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Status    string    `json:"status" db:"status"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type CreateDomainRequest struct {
	Name   string `json:"name" binding:"required,hostname"`
	Status string `json:"status,omitempty"`
}

type UpdateDomainRequest struct {
	Status string `json:"status" binding:"required,oneof=active suspended"`
}