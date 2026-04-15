// @title           Auth Service API
// @version         1.0
// @description     Layanan autentikasi untuk iqmalr-pedia. Mengelola registrasi, login, refresh token, dan verifikasi email.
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
	"github.com/iqmalr/iqmalr-pedia/auth-service/config"
	_ "github.com/iqmalr/iqmalr-pedia/auth-service/docs"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/client"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/event"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/handler"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/repository"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/server"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/service"
	"github.com/iqmalr/iqmalr-pedia/auth-service/pkg/metrics"
	"github.com/iqmalr/iqmalr-pedia/auth-service/pkg/database"
	"github.com/iqmalr/iqmalr-pedia/auth-service/pkg/jwt"
	"github.com/iqmalr/iqmalr-pedia/auth-service/pkg/migrate"
	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	if cfg.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Run database migrations (golang-migrate library)
	if err := migrate.Up(cfg.Database.DSN(), "file://migrations"); err != nil {
		log.Fatalf("migrate up: %v", err)
	}

	ctx := context.Background()
	db, err := database.Connect(ctx, cfg.Database)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer func() { _ = database.Close(db) }()

	accessExp, err := jwt.ParseExpiry(cfg.JWT.AccessExpiry)
	if err != nil {
		log.Fatalf("jwt access expiry: %v", err)
	}
	refreshExp, err := jwt.ParseExpiry(cfg.JWT.RefreshExpiry)
	if err != nil {
		log.Fatalf("jwt refresh expiry: %v", err)
	}
	jwtMgr := jwt.NewManager(cfg.JWT.AccessSecret, cfg.JWT.RefreshSecret, accessExp, refreshExp)

	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("init logger: %v", err)
	}
	defer func() { _ = logger.Sync() }()

	userClient := client.NewUserServiceClient(cfg.Services.UserServiceURL, cfg.Services.InternalAPIToken)

	// --- RabbitMQ ---
	var eventPub event.Publisher
	if cfg.RabbitMQ.Enabled() {
		rmqPub, rmqErr := event.NewRabbitMQPublisher(cfg.RabbitMQ.URL, logger)
		if rmqErr != nil {
			logger.Warn("rabbitmq unavailable, using noop publisher", zap.Error(rmqErr))
			eventPub = &event.NoopPublisher{Logger: logger}
		} else {
			eventPub = rmqPub
			logger.Info("rabbitmq connected")
			defer func() { _ = rmqPub.Close() }()
		}
	} else {
		eventPub = &event.NoopPublisher{Logger: logger}
		logger.Warn("RABBITMQ_URL not set, using noop publisher")
	}

	userRepo := repository.NewUserRepository(db)
	refreshRepo := repository.NewRefreshTokenRepository(db)
	evRepo := repository.NewEmailVerificationRepository(db)
	authSvc := service.NewAuthService(userRepo, refreshRepo, evRepo, jwtMgr, userClient, eventPub, logger)
	authHandler := handler.NewAuthHandler(authSvc, cfg)

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(metrics.GinMiddleware())
	handler.RegisterRoutes(router, authHandler)

	srv := server.New(router, ":"+cfg.Server.Port)

	go func() {
		log.Printf("auth-service listening on %s", srv.Addr)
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
