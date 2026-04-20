package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/config"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/event"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/handler"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/repository"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/service"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/worker"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/pkg/client"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/pkg/metrics"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/pkg/migrate"
	stripegw "github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/pkg/stripe"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	var zl *zap.Logger
	if cfg.Server.Env == "production" {
		zl, err = zap.NewProduction()
	} else {
		zl, err = zap.NewDevelopment()
	}
	if err != nil {
		log.Fatalf("zap: %v", err)
	}
	defer func() { _ = zl.Sync() }()

	if cfg.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Run database migrations (golang-migrate). Schema is managed by SQL files
	// in migrations/; GORM is used only for repository queries.
	if err := migrate.Up(cfg.Database.MigrateDSN(), "file://migrations"); err != nil {
		zl.Fatal("migrate up", zap.Error(err))
	}

	db, err := gorm.Open(postgres.Open(cfg.Database.DSN()), &gorm.Config{})
	if err != nil {
		zl.Fatal("gorm open", zap.Error(err))
	}
	if err := service.SeedPaymentMethodsIfEmpty(db); err != nil {
		zl.Fatal("seed payment methods", zap.Error(err))
	}
	sqlDB, err := db.DB()
	if err != nil {
		zl.Fatal("sql db", zap.Error(err))
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	ctx := context.Background()
	if err := rdb.Ping(ctx).Err(); err != nil {
		zl.Fatal("redis ping", zap.Error(err))
	}

	reportRepo := repository.NewReportRepository(db)
	cartRepo := repository.NewCartRepository(db)
	couponRepo := repository.NewCouponRepository(db)
	couponUsageRepo := repository.NewCouponUsageRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	orderItemRepo := repository.NewOrderItemRepository(db)
	orderHistRepo := repository.NewOrderStatusHistoryRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)
	paymentMethodRepo := repository.NewPaymentMethodRepository(db)
	txnRepo := repository.NewTransactionRepository(db)
	withdrawalRepo := repository.NewWithdrawalRepository(db)
	disputeRepo := repository.NewDisputeRepository(db)
	txnSvc := service.NewTransactionService(db, txnRepo, orderRepo, zl)
	withdrawalSvc := service.NewWithdrawalService(db, withdrawalRepo, txnRepo, txnSvc)
	stripeClient := stripegw.NewClient(cfg.Stripe.SecretKey, cfg.Stripe.WebhookSecret)
	paymentSvc := service.NewPaymentService(db, paymentRepo, paymentMethodRepo, orderRepo, orderHistRepo, stripeClient, cfg, txnSvc, couponUsageRepo, couponRepo, zl)
	cartSvc := service.NewCartService(cartRepo, couponRepo, rdb, zl, nil)
	orderSvc := service.NewOrderService(db, orderRepo, orderItemRepo, orderHistRepo, cartRepo, couponUsageRepo, couponRepo, zl)
	checkoutRepo := repository.NewCheckoutRepository(db)
	stockResRepo := repository.NewStockReservationRepository(db)
	var shippingClient client.ShippingClient
	if cfg.Internal.ShippingServiceURL != "" {
		shippingClient = client.NewShippingHTTPClient(cfg.Internal.ShippingServiceURL, cfg.Internal.APIToken)
		zl.Info("shipping: HTTP client", zap.String("url", cfg.Internal.ShippingServiceURL))
	} else {
		shippingClient = client.NewShippingClientStub()
		zl.Warn("SHIPPING_SERVICE_URL not set, using stub")
	}
	promotionClient := client.NewPromotionClientStub()
	checkoutSvc := service.NewCheckoutService(db, checkoutRepo, stockResRepo, cartRepo, orderSvc, paymentSvc, shippingClient, promotionClient, zl)
	scheduler := worker.NewScheduler(zl)
	scheduler.RegisterJobs(db, checkoutRepo, stockResRepo, paymentRepo, orderRepo, orderHistRepo, couponUsageRepo, couponRepo, cartRepo)
	scheduler.Start()

	// --- RabbitMQ ---
	var eventPub event.Publisher
	if cfg.RabbitMQ.Enabled() {
		rmqPub, err := event.NewRabbitMQPublisher(cfg.RabbitMQ.URL, zl)
		if err != nil {
			zl.Warn("rabbitmq unavailable, using noop publisher", zap.Error(err))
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

	cartHandler := handler.NewCartHandler(cartSvc)
	orderHandler := handler.NewOrderHandler(orderSvc)
	paymentHandler := handler.NewPaymentHandler(paymentSvc)
	checkoutHandler := handler.NewCheckoutHandler(checkoutSvc)
	txnHandler := handler.NewTransactionHandler(txnSvc)
	withdrawalHandler := handler.NewWithdrawalHandler(withdrawalSvc)
	internalHandler := handler.NewInternalHandler(orderRepo)
	internalAdminHandler := handler.NewInternalAdminHandler(orderRepo, orderHistRepo, paymentRepo, disputeRepo, stripeClient, db, eventPub)
	internalReportHandler := handler.NewInternalReportHandler(reportRepo)
	internalCohortHandler := handler.NewInternalCohortHandler(reportRepo)

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(metrics.GinMiddleware())
	handler.RegisterRoutes(router, cartHandler, orderHandler, paymentHandler, checkoutHandler, txnHandler, withdrawalHandler, internalHandler, internalAdminHandler, internalReportHandler, internalCohortHandler, []byte(cfg.JWT.AccessSecret), cfg.Internal.APIToken, rdb, func() bool {
		return sqlDB.Ping() == nil
	})

	srv := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: router,
	}

	go func() {
		zl.Info("transaction-service listening", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			zl.Fatal("listen", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	// Drain cron jobs before shutting down HTTP and database connections.
	scheduler.Stop()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		zl.Warn("server shutdown", zap.Error(err))
	}
	_ = sqlDB.Close()
	_ = rdb.Close()
}
