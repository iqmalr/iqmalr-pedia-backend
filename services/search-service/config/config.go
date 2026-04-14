package config

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Server        ServerConfig
	Database      DatabaseConfig
	Elasticsearch ElasticsearchConfig
	JWT           JWTConfig
	Search        SearchIndexConfig
	Redis         RedisConfig
	RabbitMQ      RabbitMQConfig
}

// RabbitMQConfig holds the AMQP connection URL.
type RabbitMQConfig struct {
	URL string
}

// Enabled returns true when a non-empty URL is configured.
func (r RabbitMQConfig) Enabled() bool { return strings.TrimSpace(r.URL) != "" }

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

type ElasticsearchConfig struct {
	URLs []string
}

type JWTConfig struct {
	AccessSecret string
}

type SearchIndexConfig struct {
	Products   string
	Vendors    string
	Categories string
}

// RedisConfig defines Redis connection parameters.
type RedisConfig struct {
	Addr     string
	Password string
	DB       int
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

	urls := splitCSV(getEnv("ELASTICSEARCH_URLS", "http://localhost:9200"))

	cfg := &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8085"),
			Env:  getEnv("SERVER_ENV", "development"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnvInt("DB_PORT", 5432),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", ""),
			DBName:   getEnv("DB_NAME", "search_db"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Elasticsearch: ElasticsearchConfig{URLs: urls},
		JWT: JWTConfig{
			AccessSecret: getEnv("JWT_ACCESS_SECRET", "change-me-access-secret-min-32-chars"),
		},
		Search: SearchIndexConfig{
			Products:   getEnv("ES_INDEX_PRODUCTS", "products"),
			Vendors:    getEnv("ES_INDEX_VENDORS", "vendors"),
			Categories: getEnv("ES_INDEX_CATEGORIES", "categories"),
		},
		Redis: RedisConfig{
			Addr:     getEnv("REDIS_ADDR", "redis:6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvInt("REDIS_DB", 0),
		},
		RabbitMQ: RabbitMQConfig{
			URL: getEnv("RABBITMQ_URL", ""),
		},
	}
	return cfg, nil
}

func splitCSV(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return []string{"http://localhost:9200"}
	}
	return out
}

func getEnv(key, fallback string) string {
	viper.SetDefault(key, fallback)
	return viper.GetString(key)
}

func getEnvInt(key string, fallback int) int {
	viper.SetDefault(key, fallback)
	return viper.GetInt(key)
}
