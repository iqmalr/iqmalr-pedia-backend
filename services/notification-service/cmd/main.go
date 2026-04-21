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
	"github.com/iqmalr/iqmalr-pedia/notification-service/config"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/handler"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/repository"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/server"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/service"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/worker"
	"github.com/iqmalr/iqmalr-pedia/notification-service/pkg/metrics"
	"github.com/iqmalr/iqmalr-pedia/notification-service/pkg/database"
	"github.com/iqmalr/iqmalr-pedia/notification-service/pkg/migrate"
	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	// --- Logger ---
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
	zl.Info("notification-service database connected", zap.String("db", cfg.Database.DBName))

	// --- Repositories ---
	notifRepo := repository.NewNotificationRepository(db)
	tmplRepo := repository.NewTemplateRepository(db)
	prefRepo := repository.NewPreferenceRepository(db)
	deviceRepo := repository.NewDeviceTokenRepository(db)

	// --- Services ---
	notifSvc := service.NewNotificationService(notifRepo, tmplRepo, prefRepo, zl)
	prefSvc := service.NewPreferenceService(prefRepo, zl)
	deviceSvc := service.NewDeviceService(deviceRepo, zl)
	tmplSvc := service.NewTemplateService(tmplRepo, zl)

	// --- Handlers ---
	notifH := handler.NewNotificationHandler(notifSvc, zl)
	prefH := handler.NewPreferenceHandler(prefSvc, zl)
	deviceH := handler.NewDeviceHandler(deviceSvc, zl)
	internalH := handler.NewInternalHandler(notifSvc, zl)
	tmplH := handler.NewTemplateHandler(tmplSvc, zl)

	// --- Router ---
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(metrics.GinMiddleware())

	// Readiness check (liveness is registered inside RegisterRoutes).
	router.GET("/ready", func(c *gin.Context) {
		checks := map[string]string{"database": "ok"}
		sqlDB, sqlErr := db.DB()
		if sqlErr != nil || sqlDB.PingContext(ctx) != nil {
			checks["database"] = "error"
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "degraded", "checks": checks})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready", "checks": checks})
	})

	handler.RegisterRoutes(router, handler.RouteConfig{
		NotificationHandler: notifH,
		PreferenceHandler:   prefH,
		DeviceHandler:       deviceH,
		InternalHandler:     internalH,
		TemplateHandler:     tmplH,
		JWTSecret:           cfg.JWT.AccessSecret,
		InternalToken:       cfg.Internal.APIToken,
	})

	// --- RabbitMQ event consumer ---
	consumerCtx, cancelConsumer := context.WithCancel(context.Background())
	if cfg.RabbitMQ.Enabled() {
		consumer, err := worker.NewEventConsumer(cfg.RabbitMQ.URL, notifSvc, zl)
		if err != nil {
			zl.Warn("rabbitmq consumer init failed, running without event consumer", zap.Error(err))
			cancelConsumer()
		} else {
			defer func() { _ = consumer.Close() }()
			go func() {
				if err := consumer.Start(consumerCtx); err != nil && err != context.Canceled {
					zl.Error("event consumer stopped", zap.Error(err))
				}
			}()
			zl.Info("rabbitmq event consumer started")
		}
	} else {
		zl.Warn("RABBITMQ_URL not set, event consumer disabled")
		cancelConsumer()
	}

	// --- HTTP server ---
	srv := server.New(router, ":"+cfg.Server.Port)

	go func() {
		zl.Info("notification-service listening", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			zl.Fatal("listen", zap.Error(err))
		}
	}()

	// --- Graceful shutdown ---
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	zl.Info("shutting down notification-service")
	cancelConsumer()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		zl.Error("server shutdown", zap.Error(err))
	}
	zl.Info("notification-service stopped")
}
