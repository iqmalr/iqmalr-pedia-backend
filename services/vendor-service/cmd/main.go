// @title           Vendor Service API
// @version         1.0
// @description     Layanan toko vendor, tim, rekening payout (token), pengaturan, dan dashboard untuk iqmalr-pedia.
// @termsOfService  http://swagger.io/terms/

// @contact.name   iqmalr
// @contact.url    https://github.com/iqmalr

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8083
// @BasePath  /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Masukkan access token: Bearer {token}

package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	stripe "github.com/stripe/stripe-go/v81"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/config"
	_ "github.com/iqmalr/iqmalr-pedia/vendor-service/docs"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/client"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/event"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/handler"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/media"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/payout"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/repository"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/server"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/service"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/pkg/database"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/pkg/email"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/pkg/migrate"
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

	var cld *media.Cloudinary
	if cfg.Cloudinary.Enabled() {
		var err error
		if strings.TrimSpace(cfg.Cloudinary.URL) != "" {
			cld, err = media.NewCloudinaryFromURL(cfg.Cloudinary.URL)
		} else {
			cld, err = media.NewCloudinaryFromKeys(cfg.Cloudinary.CloudName, cfg.Cloudinary.APIKey, cfg.Cloudinary.APISecret)
		}
		if err != nil {
			zl.Fatal("cloudinary init", zap.Error(err))
		}
		zl.Info("vendor media: Cloudinary enabled")
	}

	var storageRoot string
	if cld == nil {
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
		zl.Info("vendor media: local storage", zap.String("path", storageRoot))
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

	vendorRepo := repository.NewVendorRepository(db)
	teamRepo := repository.NewTeamRepository(db)
	bankRepo := repository.NewBankRepository(db)
	settingsRepo := repository.NewSettingsRepository(db)

	var payoutSvc payout.PayoutService = payout.NewNoopService()
	if cfg.Stripe.Enabled() {
		stripe.Key = cfg.Stripe.SecretKey
		payoutSvc = payout.NewStripeService()
		zl.Info("payout: Stripe token validation enabled")
	} else {
		zl.Warn("payout: STRIPE_SECRET_KEY not set; bank token validation uses noop (development only)")
	}

	supportSvc := service.NewVendorSupportService(vendorRepo, bankRepo, settingsRepo, payoutSvc)

	var notifier service.NotificationService
	if cfg.SMTP.Enabled() {
		smtpClient := email.NewSmtpClient(cfg.SMTP)
		notifier = &email.InvitationNotifier{
			Client:     smtpClient,
			AppBaseURL: cfg.App.PublicURL,
		}
		zl.Info("notifications: SMTP enabled")
	} else {
		notifier = service.MockNotificationService{}
		zl.Warn("notifications: SMTP_USER/SMTP_PASS not set, using mock (development only)")
	}

	userClient := client.NewUserClient(cfg.UserSvc.BaseURL, cfg.UserSvc.InternalSecret, cfg.UserSvc.Timeout)
	zl.Info("user-service client configured", zap.String("base_url", cfg.UserSvc.BaseURL), zap.Duration("timeout", cfg.UserSvc.Timeout))

	teamSvc := service.NewTeamService(vendorRepo, teamRepo, notifier, userClient)
	vendorSvc := service.NewVendorService(vendorRepo, cld, storageRoot, cfg.Storage.PublicBaseURL, eventPub)
	vh := handler.NewVendorHandler(vendorSvc, teamSvc, supportSvc, cfg.JWT.AccessSecret)
	vih := handler.NewVendorInternalHandler(vendorRepo)

	router := gin.New()
	router.Use(gin.Recovery())
	handler.RegisterRoutes(router, vh, storageRoot, vih, cfg.Internal.APIToken)

	srv := server.New(router, ":"+cfg.Server.Port)

	go func() {
		zl.Info("vendor-service listening", zap.String("addr", srv.Addr))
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
