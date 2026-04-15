package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	cldclient "github.com/iqmalr/iqmalr-pedia/media-service/internal/cloudinary"
	"github.com/iqmalr/iqmalr-pedia/media-service/config"
	"github.com/iqmalr/iqmalr-pedia/media-service/internal/event"
	"github.com/iqmalr/iqmalr-pedia/media-service/internal/handler"
	"github.com/iqmalr/iqmalr-pedia/media-service/internal/repository"
	"github.com/iqmalr/iqmalr-pedia/media-service/internal/server"
	"github.com/iqmalr/iqmalr-pedia/media-service/internal/service"
	"github.com/iqmalr/iqmalr-pedia/media-service/pkg/metrics"
	"github.com/iqmalr/iqmalr-pedia/media-service/pkg/database"
	"github.com/iqmalr/iqmalr-pedia/media-service/pkg/migrate"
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

	// --- Migrations ---
	if err := migrate.Up(cfg.Database.DSN(), "file://migrations"); err != nil {
		zl.Fatal("migrate up", zap.Error(err))
	}

	// --- Database ---
	ctx := context.Background()
	db, err := database.Connect(ctx, cfg.Database)
	if err != nil {
		zl.Fatal("database connect", zap.Error(err))
	}
	defer func() { _ = database.Close(db) }()

	// --- Cloudinary ---
	var cld *cldclient.Client
	if cfg.Cloudinary.URL != "" {
		cld, err = cldclient.NewFromURL(cfg.Cloudinary.URL)
	} else if cfg.Cloudinary.CloudName != "" {
		cld, err = cldclient.NewFromKeys(cfg.Cloudinary.CloudName, cfg.Cloudinary.APIKey, cfg.Cloudinary.APISecret)
	} else {
		err = fmt.Errorf("cloudinary credentials not configured: set CLOUDINARY_URL or CLOUDINARY_CLOUD_NAME + CLOUDINARY_API_KEY + CLOUDINARY_API_SECRET")
	}
	if err != nil {
		zl.Fatal("cloudinary init", zap.Error(err))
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

	// --- Wire dependencies ---
	mediaRepo := repository.NewMediaRepository(db)
	mediaSvc := service.NewMediaService(mediaRepo, cld, eventPub, zl)
	mediaH := handler.NewMediaHandler(mediaSvc, zl)

	// --- Router ---
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(metrics.GinMiddleware())

	handler.RegisterRoutes(router, handler.RouteConfig{
		MediaHandler:  mediaH,
		JWTSecret:     cfg.JWT.AccessSecret,
		InternalToken: cfg.Internal.APIToken,
	})

	// --- HTTP Server ---
	srv := server.New(router, ":"+cfg.Server.Port)

	go func() {
		zl.Info("media-service listening", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			zl.Fatal("listen", zap.Error(err))
		}
	}()

	// --- Graceful shutdown ---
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
