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
	"github.com/iqmalr/iqmalr-pedia/shipping-service/config"
	"github.com/iqmalr/iqmalr-pedia/shipping-service/internal/handler"
	"github.com/iqmalr/iqmalr-pedia/shipping-service/internal/repository"
	"github.com/iqmalr/iqmalr-pedia/shipping-service/internal/server"
	"github.com/iqmalr/iqmalr-pedia/shipping-service/internal/service"
	"github.com/iqmalr/iqmalr-pedia/shipping-service/pkg/database"
	"github.com/iqmalr/iqmalr-pedia/shipping-service/pkg/migrate"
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

	// --- Dependency chain: repository → service → handler ---
	shippingRepo := repository.NewShippingRepository(db)
	shippingSvc := service.NewShippingService(shippingRepo, zl)
	shippingH := handler.NewShippingHandler(shippingSvc, zl)

	// --- Router ---
	router := gin.New()
	router.Use(gin.Recovery())

	handler.RegisterRoutes(router, handler.RouteConfig{
		ShippingHandler: shippingH,
		JWTSecret:       cfg.JWT.AccessSecret,
		InternalToken:   cfg.Internal.APIToken,
	})

	// --- HTTP Server ---
	srv := server.New(router, ":"+cfg.Server.Port)

	go func() {
		zl.Info("shipping-service listening", zap.String("addr", srv.Addr))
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
