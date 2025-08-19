package main

import (
	"context"
	"fmt"
	"log"
	
	"github.com/gomailbox/gomailbox/internal/auth"
	"github.com/gomailbox/gomailbox/internal/config"
	"github.com/gomailbox/gomailbox/internal/models"
	"github.com/gomailbox/gomailbox/internal/storage"
)

func main() {
	// Create database config
	dbConfig := config.DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "postgres",
		Password: "postgres",
		DBName:   "maildb",
		SSLMode:  "disable",
	}
	
	// Connect to database
	db, err := storage.NewPostgresDB(dbConfig)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()
	
	ctx := context.Background()
	
	// Create repositories
	domainRepo := storage.NewDomainRepository(db)
	userRepo := storage.NewUserRepository(db)
	
	// Create auth service
	authService := auth.NewService(userRepo, "development-jwt-secret-do-not-use-in-production-minimum-32-chars")
	
	// Create test domain
	domain := &models.Domain{
		Name:   "example.com",
		Status: "active",
	}
	
	// Check if domain already exists
	existingDomain, _ := domainRepo.GetByName(ctx, domain.Name)
	if existingDomain == nil {
		err = domainRepo.Create(ctx, domain)
		if err != nil {
			log.Fatal("Failed to create domain:", err)
		}
		fmt.Println("Created domain: example.com")
	} else {
		domain = existingDomain
		fmt.Println("Domain already exists: example.com")
	}
	
	// Create test user
	password := "testpass123"
	passwordHash, err := authService.HashPassword(password)
	if err != nil {
		log.Fatal("Failed to hash password:", err)
	}
	
	user := &models.User{
		DomainID:     domain.ID,
		Username:     "test",
		PasswordHash: passwordHash,
		QuotaBytes:   10737418240, // 10GB
		IsActive:     true,
	}
	
	// Check if user already exists
	existingUser, _ := userRepo.GetByEmail(ctx, "test@example.com")
	if existingUser == nil {
		err = userRepo.Create(ctx, user)
		if err != nil {
			log.Fatal("Failed to create user:", err)
		}
		fmt.Println("Created user: test@example.com")
	} else {
		fmt.Println("User already exists: test@example.com")
	}
	
	fmt.Println("\n✅ Test user created successfully!")
	fmt.Println("Email: test@example.com")
	fmt.Println("Password: testpass123")
	fmt.Println("\nYou can now login with these credentials.")
}