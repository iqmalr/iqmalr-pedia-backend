package config

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Server     ServerConfig
	Database   DatabaseConfig
	Cloudinary CloudinaryConfig
	Storage    StorageConfig
	Internal   InternalConfig
	RabbitMQ   RabbitMQConfig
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
	// APIToken: shared secret for X-Internal-Token header (admin-service stats endpoints).
	APIToken string
	// VendorServiceURL: base URL for vendor-service internal calls (no trailing slash).
	VendorServiceURL string
}

type CloudinaryConfig struct {
	URL       string
	CloudName string
	APIKey    string
	APISecret string
}

func (c CloudinaryConfig) Enabled() bool {
	if strings.TrimSpace(c.URL) != "" {
		return true
	}
	return strings.TrimSpace(c.CloudName) != "" &&
		strings.TrimSpace(c.APIKey) != "" &&
		strings.TrimSpace(c.APISecret) != ""
}

// StorageConfig: local files when Cloudinary is off (same env pattern as vendor-service).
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
		return nil, fmt.Errorf("config: gagal membaca .env: %w", err)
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
		Cloudinary: CloudinaryConfig{
			URL:       getEnv("CLOUDINARY_URL", ""),
			CloudName: getEnv("CLOUDINARY_CLOUD_NAME", ""),
			APIKey:    getEnv("CLOUDINARY_API_KEY", ""),
			APISecret: getEnv("CLOUDINARY_API_SECRET", ""),
		},
		Storage: StorageConfig{
			Root:          getEnv("STORAGE_ROOT", "./storage"),
			PublicBaseURL: strings.TrimRight(getEnv("MEDIA_PUBLIC_BASE_URL", "http://localhost:8084/uploads"), "/"),
		},
		Internal: InternalConfig{
			APIToken:         getEnv("INTERNAL_API_TOKEN", ""),
			VendorServiceURL: getEnv("VENDOR_SERVICE_URL", "http://vendor-service:8083"),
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
