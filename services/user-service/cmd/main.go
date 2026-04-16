// @title           User Service API
// @version         1.0
// @description     Layanan manajemen profil pengguna untuk iqmalr-pedia. Mengelola profil dan alamat pengguna.
// @termsOfService  http://swagger.io/terms/

// @contact.name   iqmalr
// @contact.url    https://github.com/iqmalr

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8000
// @BasePath  /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Masukkan token dalam format: Bearer {token}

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
	"github.com/iqmalr/iqmalr-pedia/user-service/config"
	_ "github.com/iqmalr/iqmalr-pedia/user-service/docs"
	"github.com/iqmalr/iqmalr-pedia/user-service/internal/handler"
	"github.com/iqmalr/iqmalr-pedia/user-service/internal/repository"
	"github.com/iqmalr/iqmalr-pedia/user-service/internal/server"
	"github.com/iqmalr/iqmalr-pedia/user-service/internal/service"
	"github.com/iqmalr/iqmalr-pedia/user-service/pkg/metrics"
	"github.com/iqmalr/iqmalr-pedia/user-service/pkg/database"
	"github.com/iqmalr/iqmalr-pedia/user-service/pkg/migrate"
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

	// Run database migrations (golang-migrate library)
	if err := migrate.Up(cfg.Database.DSN(), "file://migrations"); err != nil {
		zl.Fatal("migrate up", zap.Error(err))
	}

	ctx := context.Background()
	db, err := database.Connect(ctx, cfg.Database)
	if err != nil {
		zl.Fatal("database connect", zap.Error(err))
	}
	defer func() { _ = database.Close(db) }()

	profileRepo := repository.NewProfileRepository(db)
	addressRepo := repository.NewAddressRepository(db)
	wishRepo := repository.NewWishlistRepository(db)
	prefRepo := repository.NewPreferenceRepository(db)
	svc := service.NewUserService(profileRepo, addressRepo, wishRepo, prefRepo)
	uh := handler.NewUserHandler(svc, cfg.JWT.AccessSecret)
	uih := handler.NewUserInternalHandler(profileRepo)

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(metrics.GinMiddleware())
	handler.RegisterRoutes(router, uh, cfg.Internal.ServiceSecret, cfg.Internal.APIToken, uih)

	srv := server.New(router, ":"+cfg.Server.Port)

	go func() {
		zl.Info("user-service listening", zap.String("addr", srv.Addr))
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
