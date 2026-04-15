package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Server     ServerConfig
	Database   DatabaseConfig
	JWT        JWTConfig
	Internal   InternalConfig
	Redis      RedisConfig
	RajaOngkir RajaOngkirConfig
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

type JWTConfig struct {
	AccessSecret string
}

type InternalConfig struct {
	APIToken string
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type RajaOngkirConfig struct {
	APIKey  string
	BaseURL string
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
			Port: getEnv("SERVER_PORT", "8087"),
			Env:  getEnv("SERVER_ENV", "development"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnvInt("DB_PORT", 5432),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "iqmalr"),
			DBName:   getEnv("DB_NAME", "shipping_db"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		JWT: JWTConfig{
			AccessSecret: getEnv("JWT_ACCESS_SECRET", "change-me-access-secret-min-32-chars"),
		},
		Internal: InternalConfig{
			APIToken: getEnv("INTERNAL_API_TOKEN", ""),
		},
		Redis: RedisConfig{
			Addr:     getEnv("REDIS_ADDR", "localhost:6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvInt("REDIS_DB", 0),
		},
		RajaOngkir: RajaOngkirConfig{
			APIKey:  getEnv("RAJAONGKIR_API_KEY", ""),
			BaseURL: getEnv("RAJAONGKIR_BASE_URL", "https://api.rajaongkir.com/starter"),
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
