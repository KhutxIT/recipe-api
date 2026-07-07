package config

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

// Config holds all runtime configuration, loaded from environment variables
// (optionally seeded from a .env file for local development).
type Config struct {
	Port string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBTLS      string // go-sql-driver tls mode: "false"/"true"/"skip-verify"/"custom"

	JWTSecret string
	JWTTTL    time.Duration

	AdminUsername string
	AdminPassword string
}

// Load reads configuration from the environment. A missing .env file is not
// an error; explicit environment variables always take precedence.
func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		Port:          getEnv("PORT", "8080"),
		DBHost:        getEnv("DB_HOST", "127.0.0.1"),
		DBPort:        getEnv("DB_PORT", "3306"),
		DBUser:        getEnv("DB_USER", "recipe"),
		DBPassword:    getEnv("DB_PASSWORD", "recipe_secret"),
		DBName:        getEnv("DB_NAME", "recipe_db"),
		DBTLS:         getEnv("DB_TLS", "false"),
		JWTSecret:     getEnv("JWT_SECRET", ""),
		AdminUsername: getEnv("ADMIN_USERNAME", "admin"),
		AdminPassword: getEnv("ADMIN_PASSWORD", ""),
	}

	// A managed MySQL (e.g. Aiven) uses its own CA. If its PEM is provided,
	// register it as a "custom" TLS config so the driver can verify the
	// server certificate instead of skipping verification.
	if caPEM := os.Getenv("DB_TLS_CA_PEM"); caPEM != "" {
		if err := registerCustomTLS(caPEM); err != nil {
			return nil, err
		}
		cfg.DBTLS = "custom"
	}

	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}

	ttlMinutes, err := strconv.Atoi(getEnv("JWT_TTL_MINUTES", "60"))
	if err != nil || ttlMinutes <= 0 {
		return nil, fmt.Errorf("JWT_TTL_MINUTES must be a positive integer")
	}
	cfg.JWTTTL = time.Duration(ttlMinutes) * time.Minute

	return cfg, nil
}

// DSN returns the MySQL data source name for the configured database.
func (c *Config) DSN() string {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&collation=utf8mb4_unicode_ci",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName)
	if c.DBTLS != "" && c.DBTLS != "false" {
		dsn += "&tls=" + c.DBTLS
	}
	return dsn
}

// registerCustomTLS registers a driver-level TLS config named "custom" that
// trusts the given CA certificate PEM.
func registerCustomTLS(caPEM string) error {
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM([]byte(caPEM)) {
		return fmt.Errorf("DB_TLS_CA_PEM: failed to parse CA certificate")
	}
	return mysql.RegisterTLSConfig("custom", &tls.Config{
		RootCAs:    pool,
		MinVersion: tls.VersionTLS12,
	})
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
