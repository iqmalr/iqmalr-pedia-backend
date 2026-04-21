package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/iqmalr/iqmalr-pedia/product-service/config"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/client"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/event"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/handler"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/repository"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/server"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/service"
	"github.com/iqmalr/iqmalr-pedia/product-service/pkg/metrics"
	"github.com/iqmalr/iqmalr-pedia/product-service/pkg/database"
	"github.com/iqmalr/iqmalr-pedia/product-service/pkg/migrate"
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
	db, err := database.Connect(ctx, cfg.Database)
	if err != nil {
		zl.Fatal("database connect", zap.Error(err))
	}
	defer func() { _ = database.Close(db) }()

	categoryRepo := repository.NewCategoryRepository(db)
	productRepo := repository.NewProductRepository(db)
	reviewRepo := repository.NewReviewRepository(db)
	feedRepo := repository.NewFeedRepository(db)
	categorySvc := service.NewCategoryService(categoryRepo, productRepo)

	// --- Media Service Client ---
	var mediaClient *client.MediaClient
	if cfg.Internal.MediaServiceURL != "" {
		mediaClient = client.NewMediaClient(cfg.Internal.MediaServiceURL, cfg.Internal.APIToken)
		zl.Info("product media: media-service client", zap.String("url", cfg.Internal.MediaServiceURL))
	}

	var storageRoot string
	if mediaClient == nil {
		storageRoot = cfg.Storage.Root
		if !filepath.IsAbs(storageRoot) {
			wd, err := os.Getwd()
			if err != nil {
				zl.Fatal("getwd", zap.Error(err))
			}
			storageRoot = filepath.Clean(filepath.Join(wd, storageRoot))
		}
		if err := os.MkdirAll(storageRoot, 0755); err != nil {
			zl.Fatal("storage dir", zap.Error(err))
		}
		zl.Info("product media: local storage (media-service not configured)", zap.String("path", storageRoot))
	}

	// --- RabbitMQ ---
	var eventPub event.Publisher
	if cfg.RabbitMQ.Enabled() {
		rmqPub, rmqErr := event.NewRabbitMQPublisher(cfg.RabbitMQ.URL, zl)
		if rmqErr != nil {
			zl.Warn("rabbitmq unavailable, using noop publisher", zap.Error(rmqErr))
			eventPub = &event.NoopPublisher{Logger: zl}
		} else {
			eventPub = rmqPub
			zl.Info("rabbitmq connected")
			defer func() { _ = rmqPub.Close() }()
		}
	} else {
		eventPub = &event.NoopPublisher{Logger: zl}
		zl.Warn("RABBITMQ_URL not set, using noop publisher")
	}

	vendorClient := client.NewVendorServiceClient(cfg.Internal.VendorServiceURL, cfg.Internal.APIToken)
	productSvc := service.NewProductService(productRepo, categoryRepo, mediaClient, storageRoot, cfg.Storage.PublicBaseURL, vendorClient, eventPub)
	reviewSvc := service.NewReviewService(reviewRepo, productRepo)
	feedSvc := service.NewFeedService(feedRepo)
	categoryHandler := handler.NewCategoryHandler(categorySvc)
	productHandler := handler.NewProductHandler(productSvc)
	productInternalHandler := handler.NewProductInternalHandler(productRepo)
	reviewHandler := handler.NewReviewHandler(reviewSvc)
	feedHandler := handler.NewFeedHandler(feedSvc)

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(metrics.GinMiddleware())
	handler.RegisterRoutes(router, categoryHandler, productHandler, storageRoot, productInternalHandler, cfg.Internal.APIToken, cfg.JWT.AccessSecret, reviewHandler, feedHandler)

	srv := server.New(router, ":"+cfg.Server.Port)

	go func() {
		zl.Info("product-service listening", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			zl.Fatal("listen", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	zl.Info("shutting down server")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		zl.Error("server shutdown", zap.Error(err))
	}
	zl.Info("server stopped")
}
