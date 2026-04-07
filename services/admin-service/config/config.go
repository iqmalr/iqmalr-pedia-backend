package config

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/viper"
)

// Config holds all application configuration loaded from env / .env file.
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	Admin    AdminConfig
}

// ServerConfig defines HTTP server settings.
type ServerConfig struct {
	Port string
	Env  string
}

// DatabaseConfig defines PostgreSQL connection parameters.
type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// DSN returns a GORM-compatible key=value DSN for pgx/lib-pq.
func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=%s",
		d.Host, d.User, d.Password, d.DBName, d.Port, d.SSLMode,
	)
}

// MigrateDSN returns a postgres:// URL for golang-migrate.
func (d DatabaseConfig) MigrateDSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		d.User, d.Password, d.Host, d.Port, d.DBName, d.SSLMode,
	)
}

// JWTConfig holds the admin JWT secret and token expiry.
// ADMIN_JWT_SECRET is intentionally separate from the auth-service JWT secret.
type JWTConfig struct {
	Secret      string
	ExpiryHours int
}

// AdminConfig holds operational secrets and seeding configuration.
type AdminConfig struct {
	InternalAPIToken  string
	SeedAdminEmail    string
	SeedAdminPassword string
}

func serviceRoot() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Dir(filepath.Dir(filename))
}

// Load reads config from .env (optional) and then from real environment variables.
// Real environment variables always take precedence.
func Load() (*Config, error) {
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(serviceRoot())
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// .env is optional — containers supply env vars directly.
	_ = viper.ReadInConfig()

	cfg := &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8090"),
			Env:  getEnv("SERVER_ENV", "development"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnvInt("DB_PORT", 5432),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", ""),
			DBName:   getEnv("DB_NAME", "admin_db"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		JWT: JWTConfig{
			Secret:      getEnv("ADMIN_JWT_SECRET", "change-me-admin-jwt-secret-min-32-chars"),
			ExpiryHours: getEnvInt("ADMIN_JWT_EXPIRY_HOURS", 8),
		},
		Admin: AdminConfig{
			InternalAPIToken:  getEnv("INTERNAL_API_TOKEN", ""),
			SeedAdminEmail:    getEnv("SEED_ADMIN_EMAIL", ""),
			SeedAdminPassword: getEnv("SEED_ADMIN_PASSWORD", ""),
		},
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	viper.SetDefault(key, fallback)
	return viper.GetString(key)
}

func getEnvInt(key string, fallback int) int {
	viper.SetDefault(key, fallback)
	return viper.GetInt(key)
}
