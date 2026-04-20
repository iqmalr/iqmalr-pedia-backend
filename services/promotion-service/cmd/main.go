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
	"github.com/iqmalr/iqmalr-pedia/promotion-service/config"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/cache"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/event"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/handler"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/repository"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/server"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/service"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/pkg/metrics"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/pkg/database"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/pkg/migrate"
	pkgredis "github.com/iqmalr/iqmalr-pedia/promotion-service/pkg/redis"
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

	// --- Database ---
	if err := migrate.Up(cfg.Database.DSN(), "file://migrations"); err != nil {
		zl.Fatal("migrate up", zap.Error(err))
	}

	ctx := context.Background()
	db, err := database.Connect(ctx, cfg.Database)
	if err != nil {
		zl.Fatal("database connect", zap.Error(err))
	}
	defer func() { _ = database.Close(db) }()

	// --- Redis ---
	var appCache cache.Cache
	rdb, err := pkgredis.New(cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)
	if err != nil {
		zl.Warn("redis unavailable, using noop cache", zap.Error(err))
		appCache = cache.NoopCache{}
	} else {
		appCache = cache.NewRedisCache(rdb)
		zl.Info("redis connected", zap.String("addr", cfg.Redis.Addr))
		defer func() { _ = rdb.Close() }()
	}

	// --- RabbitMQ ---
	var pub event.Publisher
	if cfg.RabbitMQ.Enabled() {
		rmqPub, err := event.NewRabbitMQPublisher(cfg.RabbitMQ.URL, zl)
		if err != nil {
			zl.Warn("rabbitmq unavailable, using noop publisher", zap.Error(err))
			pub = &event.NoopPublisher{Logger: zl}
		} else {
			pub = rmqPub
			zl.Info("rabbitmq connected")
			defer func() { _ = rmqPub.Close() }()
		}
	} else {
		pub = &event.NoopPublisher{Logger: zl}
		zl.Warn("RABBITMQ_URL not set, using noop publisher")
	}

	// --- Repositories ---
	couponRepo := repository.NewCouponRepository(db)
	couponUsageRepo := repository.NewCouponUsageRepository(db)
	flashSaleRepo := repository.NewFlashSaleRepository(db)
	promotionRepo := repository.NewPromotionRepository(db)
	bannerRepo := repository.NewBannerRepository(db)
	voucherRepo := repository.NewVoucherRepository(db)
	loyaltyRepo := repository.NewLoyaltyRepository(db)
	vendorVoucherRepo := repository.NewVendorVoucherRepository(db)
	vendorVoucherUsageRepo := repository.NewVendorVoucherUsageRepository(db)

	// --- Services ---
	couponSvc := service.NewCouponService(couponRepo, couponUsageRepo, pub, zl)
	flashSaleSvc := service.NewFlashSaleService(flashSaleRepo, pub, zl)
	voucherSvc := service.NewVoucherService(voucherRepo, pub, zl)
	loyaltySvc := service.NewLoyaltyService(loyaltyRepo, pub, zl)
	bannerSvc := service.NewBannerService(bannerRepo, zl)
	vendorVoucherSvc := service.NewVendorVoucherService(vendorVoucherRepo, vendorVoucherUsageRepo, couponRepo, pub, zl)
	_ = promotionRepo // campaign CRUD wired when promotion_handler is needed

	// --- Handlers ---
	couponH := handler.NewCouponHandler(couponSvc, appCache)
	flashSaleH := handler.NewFlashSaleHandler(flashSaleSvc, appCache)
	voucherH := handler.NewVoucherHandler(voucherSvc, appCache)
	loyaltyH := handler.NewLoyaltyHandler(loyaltySvc, appCache)
	bannerH := handler.NewBannerHandler(bannerSvc)
	vendorVoucherH := handler.NewVendorVoucherHandler(vendorVoucherSvc, appCache)

	// --- Router ---
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(metrics.GinMiddleware())

	handler.RegisterRoutes(router, handler.RouteConfig{
		CouponHandler:        couponH,
		FlashSaleHandler:     flashSaleH,
		VoucherHandler:       voucherH,
		LoyaltyHandler:       loyaltyH,
		BannerHandler:        bannerH,
		VendorVoucherHandler: vendorVoucherH,
		JWTSecret:            cfg.JWT.AccessSecret,
		InternalToken:        cfg.Internal.APIToken,
	})

	// --- Server ---
	srv := server.New(router, ":"+cfg.Server.Port)

	go func() {
		zl.Info("promotion-service listening", zap.String("addr", srv.Addr))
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
