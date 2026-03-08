package config

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
)

// ====================================================================
// CONFIG STRUCTURE
// ====================================================================
// This structure holds all configuration loaded from .env file
// Why?
//   - Centralized config management
//   - Type-safe (no string-to-string conversions everywhere)
//   - Easy to test with different configs
//   - Can validate config on startup

type Config struct {
	// Database
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	// Server
	ServerPort string
	ServerEnv  string
	CORSOrigin string

	// JWT
	JWTSecret string
	JWTExpiry time.Duration

	// Logging
	LogLevel  string
	LogFormat string

	// Features
	EnableSync   bool
	EnableJobAPI bool
	JobAPIKey    string
}

// LoadConfig reads configuration from .env file
// It loads environment variables into Config struct
func LoadConfig() (*Config, error) {
	// Load .env file if it exists
	// If not in production, .env file is optional for local development
	_ = godotenv.Load()

	cfg := &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBName:     getEnv("DB_NAME", "activity_tracker_db"),
		DBSSLMode:  getEnv("DB_SSL_MODE", "disable"),

		ServerPort: getEnv("SERVER_PORT", "8080"),
		ServerEnv:  getEnv("SERVER_ENV", "development"),
		CORSOrigin: getEnv("CORS_ORIGIN", "http://localhost:3000"),

		JWTSecret: getEnv("JWT_SECRET", "your-secret-key-change-this"),
		LogLevel:  getEnv("LOG_LEVEL", "debug"),
		LogFormat: getEnv("LOG_FORMAT", "json"),

		EnableSync:   getEnvBool("ENABLE_SYNC", true),
		EnableJobAPI: getEnvBool("ENABLE_JOB_API", false),
		JobAPIKey:    getEnv("JOB_API_KEY", ""),
	}

	// Parse JWT expiry duration
	jwtExpiryStr := getEnv("JWT_EXPIRY", "24h")
	jwtExpiry, err := time.ParseDuration(jwtExpiryStr)
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_EXPIRY format: %w", err)
	}
	cfg.JWTExpiry = jwtExpiry

	return cfg, nil
}

// ====================================================================
// HELPER FUNCTIONS
// ====================================================================

// getEnv retrieves environment variable with a default value
// Example: getEnv("DB_HOST", "localhost")
// Returns "localhost" if DB_HOST is not set
func getEnv(key, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}

// getEnvBool retrieves boolean environment variable
// Accepts: "true", "false", "1", "0", "yes", "no"
func getEnvBool(key string, defaultVal bool) bool {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}

	return val == "true" || val == "1" || val == "yes"
}

// GetDSN returns the PostgreSQL connection string (DSN = Data Source Name)
// DSN Format: "postgres://user:password@host:port/dbname"
// Example: "postgres://postgres:secret@localhost:5432/activity_tracker"
// This is used to connect to the database
func (c *Config) GetDSN() string {
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.DBUser,
		c.DBPassword,
		c.DBHost,
		c.DBPort,
		c.DBName,
		c.DBSSLMode,
	)
	return dsn
}

// ====================================================================
// USAGE EXAMPLE
// ====================================================================
/*

In your main.go:

func main() {
    cfg, err := config.LoadConfig()
    if err != nil {
        log.Fatal("Failed to load config:", err)
    }

    // Now you can use cfg throughout your app
    fmt.Printf("Server running on port: %s\n", cfg.ServerPort)
    fmt.Printf("Database: %s\n", cfg.DBName)

    // Connect to database using DSN
    db, err := gorm.Open(postgres.Open(cfg.GetDSN()), &gorm.Config{})
    if err != nil {
        log.Fatal("Failed to connect to database:", err)
    }
}

*/
