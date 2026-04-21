package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/iqmalr/iqmalr-pedia/search-service/config"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/cache"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/handler"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/repository"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/repository/elasticsearch"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/repository/memory"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/server"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/service"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/worker"
	"github.com/iqmalr/iqmalr-pedia/search-service/pkg/metrics"
	"github.com/iqmalr/iqmalr-pedia/search-service/pkg/database"
	"github.com/iqmalr/iqmalr-pedia/search-service/pkg/migrate"
	pkgredis "github.com/iqmalr/iqmalr-pedia/search-service/pkg/redis"
	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	var zl *zap.Logger
	if cfg.Server.Env == "production" {
		zl, err = zap.NewProduction()
	} else {
		zl, err = zap.NewDevelopment()
	}
	if err != nil {
		log.Fatalf("init logger: %v", err)
	}
	defer func() { _ = zl.Sync() }()

	if cfg.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	if err := migrate.Up(cfg.Database.DSN(), "file://migrations"); err != nil {
		zl.Fatal("migrate up", zap.Error(err))
	}

	ctx := context.Background()
	pool, err := database.ConnectPool(ctx, cfg.Database)
	if err != nil {
		zl.Fatal("database connect", zap.Error(err))
	}
	defer pool.Close()

	esClient, err := elasticsearch.New(cfg.Elasticsearch.URLs, elasticsearch.Indices{
		Products:   cfg.Search.Products,
		Vendors:    cfg.Search.Vendors,
		Categories: cfg.Search.Categories,
	})
	if err != nil {
		zl.Fatal("elasticsearch init", zap.Error(err))
	}

	// Redis — graceful degradation: if Redis is unavailable, fall back to NoopCache.
	var appCache cache.Cache
	redisClient, err := pkgredis.New(cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)
	if err != nil {
		zl.Warn("redis unavailable, using noop cache", zap.Error(err))
		appCache = cache.NewNoopCache()
	} else {
		zl.Info("redis connected", zap.String("addr", cfg.Redis.Addr))
		appCache = cache.NewRedisCache(redisClient)
	}

	recentRepo := repository.NewRecentSearchRepository(pool)
	analyticsRepo := repository.NewAnalyticsRepository(pool)
	configRepo := repository.NewSearchConfigRepository(pool)
	popTracker := memory.NewPopularTracker()
	searchSvc := service.NewSearchService(esClient, recentRepo, popTracker, analyticsRepo, configRepo, appCache)
	searchHandler := handler.NewSearchHandler(searchSvc)
	adminHandler := handler.NewAdminSearchHandler(searchSvc)

	jwtSecret := []byte(cfg.JWT.AccessSecret)
	pgReady := func() bool {
		return pool.Ping(context.Background()) == nil
	}

	// RabbitMQ index event consumer — optional, gracefully skipped when unconfigured.
	consumerCtx, cancelConsumer := context.WithCancel(context.Background())
	defer cancelConsumer()

	var indexConsumer *worker.IndexEventConsumer
	if cfg.RabbitMQ.Enabled() {
		c, err := worker.NewIndexEventConsumer(
			cfg.RabbitMQ.URL,
			esClient,
			cfg.Search.Products,
			zl,
		)
		if err != nil {
			zl.Warn("rabbitmq consumer init failed, indexing disabled", zap.Error(err))
		} else {
			indexConsumer = c
			go func() {
				if err := indexConsumer.Start(consumerCtx); err != nil {
					zl.Error("index event consumer exited", zap.Error(err))
				}
			}()
		}
	} else {
		zl.Warn("RABBITMQ_URL not configured — search index will not be updated from product events")
	}

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(metrics.GinMiddleware())
	handler.RegisterRoutes(router, searchHandler, adminHandler, jwtSecret, esClient, pgReady)

	srv := server.New(router, ":"+cfg.Server.Port)

	go func() {
		zl.Info("search-service listening", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			zl.Fatal("listen", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	zl.Info("shutting down server")

	cancelConsumer()
	if indexConsumer != nil {
		if err := indexConsumer.Close(); err != nil {
			zl.Error("index consumer close", zap.Error(err))
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		zl.Error("server shutdown", zap.Error(err))
	}
	zl.Info("server stopped")
}
