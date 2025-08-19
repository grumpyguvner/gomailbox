package models

import (
	"time"
)

type User struct {
	ID           int       `json:"id" db:"id"`
	DomainID     int       `json:"domain_id" db:"domain_id"`
	Username     string    `json:"username" db:"username"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"-" db:"password_hash"`
	QuotaBytes   int64     `json:"quota_bytes" db:"quota_bytes"`
	IsActive     bool      `json:"is_active" db:"is_active"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

type CreateUserRequest struct {
	Domain     string `json:"domain" binding:"required,hostname"`
	Username   string `json:"username" binding:"required,alphanum,min=1,max=64"`
	Password   string `json:"password" binding:"required,min=8"`
	QuotaBytes int64  `json:"quota_bytes,omitempty"`
}

type UpdateUserRequest struct {
	Password   *string `json:"password,omitempty" binding:"omitempty,min=8"`
	QuotaBytes *int64  `json:"quota_bytes,omitempty"`
	IsActive   *bool   `json:"is_active,omitempty"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token     string `json:"token"`
	ExpiresIn int    `json:"expires_in"`
	User      *User  `json:"user"`
}