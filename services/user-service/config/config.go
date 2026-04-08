package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	Internal InternalConfig
}

// InternalConfig secures /internal/* routes (e.g. vendor-service lookups).
type InternalConfig struct {
	// ServiceSecret: if non-empty, requests must send header X-Internal-Secret with this value.
	ServiceSecret string
	// APIToken: shared secret for X-Internal-Token header (admin-service stats endpoints).
	APIToken string
}

type JWTConfig struct {
	AccessSecret string // for validating Bearer token from Auth Service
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
	// Cari .env relatif ke executable (penting saat dijalankan oleh Air: binary di tmp/, .env di service root)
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
			Port: getEnv("SERVER_PORT", "8082"),
			Env:  getEnv("SERVER_ENV", "development"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnvInt("DB_PORT", 5432),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "iqmalr"),
			DBName:   getEnv("DB_NAME", "user_db"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		JWT: JWTConfig{
			AccessSecret: getEnv("JWT_ACCESS_SECRET", "change-me-access-secret-min-32-chars"),
		},
		Internal: InternalConfig{
			ServiceSecret: getEnv("INTERNAL_SERVICE_SECRET", ""),
			APIToken:      getEnv("INTERNAL_API_TOKEN", ""),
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
