package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Server      ServerConfig
	Database    DatabaseConfig
	Dovecot     DovecotConfig
	JWT         JWTConfig
	Mail        MailConfig
	Cleanup     CleanupConfig
	APIKeys     []APIKeyConfig
	CORS        CORSConfig
	Environment string // "development" or "production"
}

// IsDevelopment returns true if running in development mode
func (c *Config) IsDevelopment() bool {
	return c.Environment == "development"
}

type ServerConfig struct {
	Port         int
	TLSEnabled   bool
	TLSCertPath  string
	TLSKeyPath   string
	RateLimit    int
	MaxFileSize  int64
}

type CORSConfig struct {
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
	AllowCredentials bool
	MaxAge           int
}

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type DovecotConfig struct {
	DoveadmURL     string
	APIKey         string
	SubmissionHost string
	SubmissionPort int
	LMTPHost       string
	LMTPPort       int
}

type JWTConfig struct {
	Secret          string
	ExpirationHours int
}

type MailConfig struct {
	DefaultQuota    int64
	MaxMessageSize  int64
	MaxRecipients   int
	RetryAttempts   int
	RetryDelay      int
}

type CleanupConfig struct {
	RetentionDays int
	RunInterval   int // Hours between cleanup runs
}

type APIKeyConfig struct {
	Key         string
	Name        string
	Permissions []string
}

func (d *DatabaseConfig) ConnectionString() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		d.Host, d.Port, d.User, d.Password, d.DBName, d.SSLMode)
}

func Load() (*Config, error) {
	// Check for development environment first
	env := os.Getenv("GOMAILBOX_ENV")
	if env == "" {
		env = os.Getenv("GO_ENV")
	}
	
	// Set config name based on environment
	if env == "development" || env == "dev" {
		viper.SetConfigName("config.dev")
	} else {
		viper.SetConfigName("config")
	}
	
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./configs")
	viper.AddConfigPath(".")

	// Environment variable overrides - set this first for security
	viper.SetEnvPrefix("GOMAILBOX")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	// Set defaults
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.tlsEnabled", false)
	viper.SetDefault("server.rateLimit", 100)
	viper.SetDefault("server.maxFileSize", 52428800) // 50MB

	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", 5432)
	viper.SetDefault("database.user", "app_writer")
	// No default password for security
	viper.SetDefault("database.dbname", "maildb")
	viper.SetDefault("database.sslmode", "require") // Default to secure

	viper.SetDefault("dovecot.doveadmURL", "http://localhost:9900")
	viper.SetDefault("dovecot.submissionHost", "localhost")
	viper.SetDefault("dovecot.submissionPort", 587)
	viper.SetDefault("dovecot.lmtpHost", "localhost")
	viper.SetDefault("dovecot.lmtpPort", 24)

	viper.SetDefault("jwt.expirationHours", 24)

	viper.SetDefault("mail.defaultQuota", 10737418240) // 10GB
	viper.SetDefault("mail.maxMessageSize", 52428800)  // 50MB
	viper.SetDefault("mail.maxRecipients", 100)
	viper.SetDefault("mail.retryAttempts", 3)
	viper.SetDefault("mail.retryDelay", 60)

	viper.SetDefault("cleanup.retentionDays", 30)  // Keep records for 30 days
	viper.SetDefault("cleanup.runInterval", 24)     // Run cleanup every 24 hours

	// CORS defaults - restrictive by default
	viper.SetDefault("cors.allowedOrigins", []string{})
	viper.SetDefault("cors.allowedMethods", []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"})
	viper.SetDefault("cors.allowedHeaders", []string{"Content-Type", "Authorization", "X-CSRF-Token"})
	viper.SetDefault("cors.allowCredentials", true)
	viper.SetDefault("cors.maxAge", 86400) // 24 hours

	// Read config file if it exists
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unable to decode config: %w", err)
	}

	// Development mode detection
	isDevelopment := viper.GetBool("development_mode") || 
		viper.GetString("environment") == "development" || 
		viper.GetString("GOMAILBOX_ENV") == "development"

	// Set environment in config
	if isDevelopment {
		cfg.Environment = "development"
	} else {
		cfg.Environment = "production"
	}

	// In development, use defaults if secrets not provided
	if isDevelopment {
		if cfg.JWT.Secret == "" {
			cfg.JWT.Secret = "development-jwt-secret-do-not-use-in-production-minimum-32-chars"
		}
		if cfg.Dovecot.APIKey == "" {
			cfg.Dovecot.APIKey = "development-dovecot-api-key"
		}
		if cfg.Database.Password == "" {
			cfg.Database.Password = "app_pass"
		}
		// Warning for development mode
		fmt.Println("⚠️  WARNING: Running in development mode with default secrets. DO NOT use in production!")
	} else {
		// Production mode - require all secrets
		if cfg.JWT.Secret == "" {
			return nil, fmt.Errorf("JWT_SECRET environment variable is required")
		}
		if cfg.Dovecot.APIKey == "" {
			return nil, fmt.Errorf("DOVECOT_API_KEY environment variable is required")
		}
		if cfg.Database.Password == "" {
			return nil, fmt.Errorf("DATABASE_PASSWORD environment variable is required")
		}

		// Validate JWT secret strength in production
		if len(cfg.JWT.Secret) < 32 {
			return nil, fmt.Errorf("JWT_SECRET must be at least 32 characters long")
		}
	}

	// Validate CORS configuration for production only
	if !isDevelopment {
		if cfg.Server.TLSEnabled && len(cfg.CORS.AllowedOrigins) == 0 {
			return nil, fmt.Errorf("CORS allowed origins must be configured for production (TLS enabled)")
		}

		// Ensure no wildcard origins in production
		for _, origin := range cfg.CORS.AllowedOrigins {
			if origin == "*" && cfg.Server.TLSEnabled {
				return nil, fmt.Errorf("wildcard (*) CORS origin not allowed in production (TLS enabled)")
			}
		}
	}

	return &cfg, nil
}