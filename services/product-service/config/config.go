package config

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	Storage  StorageConfig
	Internal InternalConfig
	RabbitMQ RabbitMQConfig
}

type JWTConfig struct {
	AccessSecret string
}

// RabbitMQConfig holds the AMQP connection URL.
type RabbitMQConfig struct {
	URL string
}

func (r RabbitMQConfig) Enabled() bool {
	return strings.TrimSpace(r.URL) != ""
}

// InternalConfig holds credentials for the internal service-to-service API.
type InternalConfig struct {
	APIToken         string
	VendorServiceURL string
	MediaServiceURL  string
}

// StorageConfig: local files when media-service is unavailable (fallback).
type StorageConfig struct {
	Root          string
	PublicBaseURL string
}

type ServerConfig struct {
	Port string
	Env  string
}

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
}

func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		d.User, d.Password, d.Host, d.Port, d.DBName, d.SSLMode,
	)
}

func serviceRoot() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Dir(filepath.Dir(filename))
}

func Load() (*Config, error) {
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(serviceRoot())
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("config: gagal membaca .env: %w", err)
		}
	}

	cfg := &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8084"),
			Env:  getEnv("SERVER_ENV", "development"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnvInt("DB_PORT", 5432),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", ""),
			DBName:   getEnv("DB_NAME", "product_db"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		JWT: JWTConfig{
			AccessSecret: getEnv("JWT_ACCESS_SECRET", "change-me-access-secret-min-32-chars"),
		},
		Storage: StorageConfig{
			Root:          getEnv("STORAGE_ROOT", "./storage"),
			PublicBaseURL: strings.TrimRight(getEnv("MEDIA_PUBLIC_BASE_URL", "http://localhost:8084/uploads"), "/"),
		},
		Internal: InternalConfig{
			APIToken:         getEnv("INTERNAL_API_TOKEN", ""),
			VendorServiceURL: getEnv("VENDOR_SERVICE_URL", "http://vendor-service:8083"),
			MediaServiceURL:  getEnv("MEDIA_SERVICE_URL", ""),
		},
		RabbitMQ: RabbitMQConfig{
			URL: getEnv("RABBITMQ_URL", ""),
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
