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
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/handler"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/repository"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/repository/elasticsearch"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/repository/memory"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/server"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/service"
	"github.com/iqmalr/iqmalr-pedia/search-service/pkg/database"
	"github.com/iqmalr/iqmalr-pedia/search-service/pkg/migrate"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	if cfg.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	if err := migrate.Up(cfg.Database.DSN(), "file://migrations"); err != nil {
		log.Fatalf("migrate up: %v", err)
	}

	ctx := context.Background()
	pool, err := database.ConnectPool(ctx, cfg.Database)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()

	esClient, err := elasticsearch.New(cfg.Elasticsearch.URLs, elasticsearch.Indices{
		Products:   cfg.Search.Products,
		Vendors:    cfg.Search.Vendors,
		Categories: cfg.Search.Categories,
	})
	if err != nil {
		log.Fatalf("elasticsearch: %v", err)
	}

	recentRepo := repository.NewRecentSearchRepository(pool)
	analyticsRepo := repository.NewAnalyticsRepository(pool)
	configRepo := repository.NewSearchConfigRepository(pool)
	popTracker := memory.NewPopularTracker()
	searchSvc := service.NewSearchService(esClient, recentRepo, popTracker, analyticsRepo, configRepo)
	searchHandler := handler.NewSearchHandler(searchSvc)
	adminHandler := handler.NewAdminSearchHandler(searchSvc)

	jwtSecret := []byte(cfg.JWT.AccessSecret)
	pgReady := func() bool {
		return pool.Ping(context.Background()) == nil
	}

	router := gin.New()
	router.Use(gin.Recovery())
	handler.RegisterRoutes(router, searchHandler, adminHandler, jwtSecret, esClient, pgReady)

	srv := server.New(router, ":"+cfg.Server.Port)

	go func() {
		log.Printf("search-service listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("server shutdown: %v", err)
	}
	log.Println("server stopped")
}
