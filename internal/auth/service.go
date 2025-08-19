package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gomailbox/gomailbox/internal/models"
	"github.com/gomailbox/gomailbox/internal/storage"
	"golang.org/x/crypto/argon2"
)

type Service struct {
	userRepo  *storage.UserRepository
	jwtSecret []byte
}

func NewService(userRepo *storage.UserRepository, jwtSecret string) *Service {
	return &Service{
		userRepo:  userRepo,
		jwtSecret: []byte(jwtSecret),
	}
}

type Claims struct {
	UserID    int    `json:"user_id"`
	Email     string `json:"email"`
	jwt.RegisteredClaims
}

func (s *Service) Login(ctx context.Context, email, password string) (*models.LoginResponse, error) {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	if !user.IsActive {
		return nil, fmt.Errorf("account is disabled")
	}

	if !s.verifyPassword(password, user.PasswordHash) {
		return nil, fmt.Errorf("invalid credentials")
	}

	token, expiresIn, err := s.generateToken(user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return &models.LoginResponse{
		Token:     token,
		ExpiresIn: expiresIn,
		User:      user,
	}, nil
}

func (s *Service) generateToken(user *models.User) (string, int, error) {
	expirationTime := time.Now().Add(24 * time.Hour)
	claims := &Claims{
		UserID: user.ID,
		Email:  user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", 0, err
	}

	return tokenString, int(24 * time.Hour / time.Second), nil
}

func (s *Service) ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return s.jwtSecret, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}

func (s *Service) RefreshToken(ctx context.Context, tokenString string) (*models.LoginResponse, error) {
	// Validate the existing token
	claims, err := s.ValidateToken(tokenString)
	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	// Get the user to ensure they still exist and are active
	user, err := s.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	if !user.IsActive {
		return nil, fmt.Errorf("account is disabled")
	}

	// Generate a new token
	token, expiresIn, err := s.generateToken(user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return &models.LoginResponse{
		Token:     token,
		ExpiresIn: expiresIn,
		User:      user,
	}, nil
}

func (s *Service) HashPassword(password string) (string, error) {
	// Use Argon2id with Dovecot-compatible settings
	salt := make([]byte, 16)
	// Generate cryptographically secure random salt
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("failed to generate salt: %w", err)
	}
	
	hash := argon2.IDKey([]byte(password), salt, 3, 64*1024, 4, 32)
	
	// Format as Dovecot-compatible ARGON2ID hash
	// Format: {ARGON2ID}$argon2id$v=19$m=65536,t=3,p=4$base64(salt)$base64(hash)
	saltB64 := base64.RawStdEncoding.EncodeToString(salt)
	hashB64 := base64.RawStdEncoding.EncodeToString(hash)
	
	return fmt.Sprintf("{ARGON2ID}$argon2id$v=19$m=65536,t=3,p=4$%s$%s", saltB64, hashB64), nil
}

func (s *Service) verifyPassword(password, hash string) bool {
	// Parse Dovecot-format Argon2id hash
	if !strings.HasPrefix(hash, "{ARGON2ID}") {
		return false
	}
	
	parts := strings.Split(strings.TrimPrefix(hash, "{ARGON2ID}"), "$")
	if len(parts) < 6 {
		return false
	}
	
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false
	}
	
	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false
	}
	
	// Re-hash the password with the same salt
	computedHash := argon2.IDKey([]byte(password), salt, 3, 64*1024, 4, 32)
	
	// Constant-time comparison
	return subtle.ConstantTimeCompare(computedHash, expectedHash) == 1
}