package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server     ServerConfig
	Database   DatabaseConfig
	JWT        JWTConfig
	Cloudinary CloudinaryConfig
	Storage    StorageConfig
	SMTP       SMTPConfig
	App        AppConfig
	Stripe     StripeConfig
	UserSvc    UserServiceConfig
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
}

// UserServiceConfig: HTTP integration for internal lookups (team invitations).
type UserServiceConfig struct {
	BaseURL        string
	Timeout        time.Duration
	InternalSecret string // X-Internal-Secret; must match user-service INTERNAL_SERVICE_SECRET when set
}

// StripeConfig: secret key used to validate bank tokens (tok_*) and external accounts (ba_*) server-side.
type StripeConfig struct {
	SecretKey string
}

func (c StripeConfig) Enabled() bool {
	return strings.TrimSpace(c.SecretKey) != ""
}

type SMTPConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	From     string
}

func (c SMTPConfig) Enabled() bool {
	return strings.TrimSpace(c.User) != "" && strings.TrimSpace(c.Password) != ""
}

type AppConfig struct {
	PublicURL string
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

type StorageConfig struct {
	Root          string
	PublicBaseURL string
}

type JWTConfig struct {
	AccessSecret string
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

func Load() (*Config, error) {
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		viper.AddConfigPath(exeDir)
		viper.AddConfigPath(filepath.Join(exeDir, ".."))
	}
	viper.AddConfigPath(".")
	viper.AddConfigPath("./..")
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	cfg := &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8083"),
			Env:  getEnv("SERVER_ENV", "development"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnvInt("DB_PORT", 5432),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "iqmalr"),
			DBName:   getEnv("DB_NAME", "vendor_db"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		JWT: JWTConfig{
			AccessSecret: getEnv("JWT_ACCESS_SECRET", "change-me-access-secret-min-32-chars"),
		},
		Cloudinary: CloudinaryConfig{
			URL:       getEnv("CLOUDINARY_URL", ""),
			CloudName: getEnv("CLOUDINARY_CLOUD_NAME", ""),
			APIKey:    getEnv("CLOUDINARY_API_KEY", ""),
			APISecret: getEnv("CLOUDINARY_API_SECRET", ""),
		},
		Storage: StorageConfig{
			Root:          getEnv("STORAGE_ROOT", "./storage"),
			PublicBaseURL: strings.TrimRight(getEnv("MEDIA_PUBLIC_BASE_URL", "http://localhost:8083/uploads"), "/"),
		},
		SMTP: SMTPConfig{
			Host:     getEnv("SMTP_HOST", "sandbox.smtp.mailtrap.io"),
			Port:     getEnvInt("SMTP_PORT", 2525),
			User:     getEnv("SMTP_USER", ""),
			Password: getEnv("SMTP_PASS", ""),
			From:     getEnv("SMTP_FROM", "no-reply@iqmalrpedia.com"),
		},
		App: AppConfig{
			PublicURL: strings.TrimRight(getEnv("APP_URL", "http://localhost:3000"), "/"),
		},
		Stripe: StripeConfig{
			SecretKey: getEnv("STRIPE_SECRET_KEY", ""),
		},
		UserSvc: UserServiceConfig{
			BaseURL:        strings.TrimRight(getEnv("USER_SERVICE_URL", "http://localhost:8082"), "/"),
			Timeout:        userServiceTimeout(),
			InternalSecret: getEnv("INTERNAL_SERVICE_SECRET", ""),
		},
		Internal: InternalConfig{
			APIToken: getEnv("INTERNAL_API_TOKEN", ""),
		},
		RabbitMQ: RabbitMQConfig{
			URL: getEnv("RABBITMQ_URL", ""),
		},
	}
	return cfg, nil
}

func userServiceTimeout() time.Duration {
	sec := getEnvInt("USER_SERVICE_TIMEOUT_SECONDS", 5)
	if sec < 1 {
		sec = 5
	}
	return time.Duration(sec) * time.Second
}

func getEnv(key, fallback string) string {
	viper.SetDefault(key, fallback)
	return viper.GetString(key)
}

func getEnvInt(key string, fallback int) int {
	viper.SetDefault(key, fallback)
	return viper.GetInt(key)
}
