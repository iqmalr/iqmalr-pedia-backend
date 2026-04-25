package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/iqmalr/iqmalr-pedia/admin-service/config"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/cache"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/client"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/event"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/handler"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/repository"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/service"
	"github.com/iqmalr/iqmalr-pedia/admin-service/pkg/metrics"
	"github.com/iqmalr/iqmalr-pedia/admin-service/pkg/jwt"
	"github.com/iqmalr/iqmalr-pedia/admin-service/pkg/migrate"
	pkgredis "github.com/iqmalr/iqmalr-pedia/admin-service/pkg/redis"
)

func main() {
	// 1. Load config
	cfg, err := config.Load()
	if err != nil {
		// zap not yet available — fall back to stdlib
		panic("load config: " + err.Error())
	}

	// 2. Init zap logger
	var zl *zap.Logger
	if cfg.Server.Env == "production" {
		zl, err = zap.NewProduction()
		gin.SetMode(gin.ReleaseMode)
	} else {
		zl, err = zap.NewDevelopment()
	}
	if err != nil {
		panic("zap init: " + err.Error())
	}
	defer func() { _ = zl.Sync() }()

	// 3. Run database migrations (golang-migrate)
	if err := migrate.Up(cfg.Database.MigrateDSN(), "file://migrations"); err != nil {
		zl.Fatal("migrate up", zap.Error(err))
	}

	// 4. Open DB (GORM — used only for repository queries, not schema management)
	db, err := gorm.Open(postgres.Open(cfg.Database.DSN()), &gorm.Config{})
	if err != nil {
		zl.Fatal("gorm open", zap.Error(err))
	}
	sqlDB, err := db.DB()
	if err != nil {
		zl.Fatal("sql db", zap.Error(err))
	}

	// 5. Construct repos
	adminRepo := repository.NewAdminUserRepository(db)
	roleRepo := repository.NewAdminRoleRepository(db)
	auditRepo := repository.NewAdminAuditLogRepository(db)

	// 6. Seed super_admin user — roles are already seeded by SQL migration.
	//    SeedSuperAdmin is idempotent and uses bcrypt, so it must stay in Go.
	ctx := context.Background()
	seedSvc := service.NewSeedService(adminRepo, roleRepo)
	if err := seedSvc.SeedSuperAdmin(ctx, cfg.Admin.SeedAdminEmail, cfg.Admin.SeedAdminPassword); err != nil {
		zl.Fatal("seed super_admin", zap.Error(err))
	}

	// 7. Redis — optional; fall back to noop cache if unavailable.
	var appCache cache.Cache
	redisClient, redisErr := pkgredis.New(cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)
	if redisErr != nil {
		zl.Warn("Redis unavailable — dashboard cache disabled", zap.Error(redisErr))
		appCache = cache.NewNoopCache()
	} else {
		zl.Info("Redis connected", zap.String("addr", cfg.Redis.Addr))
		appCache = cache.NewRedisCache(redisClient)
	}

	// 8. Internal HTTP client for upstream services.
	internalClient := client.New(
		cfg.Services.TransactionServiceURL,
		cfg.Services.UserServiceURL,
		cfg.Services.VendorServiceURL,
		cfg.Services.ProductServiceURL,
		cfg.Admin.InternalAPIToken,
	)

	// 9. Construct services + handlers
	jwtMgr := jwt.NewManager(cfg.JWT.Secret, time.Duration(cfg.JWT.ExpiryHours)*time.Hour)
	authSvc := service.NewAuthService(adminRepo, jwtMgr)
	authHandler := handler.NewAuthHandler(authSvc)

	dashboardSvc := service.NewDashboardService(internalClient, appCache, zl)
	dashboardHandler := handler.NewDashboardHandler(dashboardSvc)

	userAdminSvc := service.NewUserAdminService(internalClient, auditRepo, zl)
	userAdminHandler := handler.NewUserAdminHandler(userAdminSvc)

	// RabbitMQ publishers — use real broker when RABBITMQ_URL is set, Noop otherwise.
	var vendorPublisher service.VendorEventPublisher
	var productPublisher service.ProductEventPublisher
	var vendorRMQPub *event.RabbitMQVendorPublisher
	var productRMQPub *event.RabbitMQProductPublisher

	if cfg.RabbitMQ.Enabled() {
		var vpErr error
		vendorRMQPub, vpErr = event.NewRabbitMQVendorPublisher(cfg.RabbitMQ.URL, zl)
		if vpErr != nil {
			zl.Warn("RabbitMQ vendor publisher unavailable — using noop", zap.Error(vpErr))
			vendorPublisher = service.NoopVendorEventPublisher{}
		} else {
			zl.Info("RabbitMQ vendor publisher connected")
			vendorPublisher = vendorRMQPub
		}

		var ppErr error
		productRMQPub, ppErr = event.NewRabbitMQProductPublisher(cfg.RabbitMQ.URL, zl)
		if ppErr != nil {
			zl.Warn("RabbitMQ product publisher unavailable — using noop", zap.Error(ppErr))
			productPublisher = service.NoopProductEventPublisher{}
		} else {
			zl.Info("RabbitMQ product publisher connected")
			productPublisher = productRMQPub
		}
	} else {
		zl.Warn("RABBITMQ_URL not set — using noop event publishers")
		vendorPublisher = service.NoopVendorEventPublisher{}
		productPublisher = service.NoopProductEventPublisher{}
	}

	vendorAdminSvc := service.NewVendorAdminService(internalClient, auditRepo, appCache, vendorPublisher, zl)
	vendorAdminHandler := handler.NewVendorAdminHandler(vendorAdminSvc)

	productAdminSvc := service.NewProductAdminService(internalClient, auditRepo, productPublisher, zl)
	productAdminHandler := handler.NewProductAdminHandler(productAdminSvc)

	orderAdminSvc := service.NewOrderAdminService(internalClient, auditRepo, zl)
	orderAdminHandler := handler.NewOrderAdminHandler(orderAdminSvc)

	disputeAdminSvc := service.NewDisputeAdminService(internalClient, auditRepo, zl)
	disputeAdminHandler := handler.NewDisputeAdminHandler(disputeAdminSvc)

	reportSvc := service.NewReportService(internalClient, auditRepo, appCache, zl)
	exportSvc := service.NewExportService(reportSvc, auditRepo, zl)
	reportHandler := handler.NewReportHandler(reportSvc, exportSvc)

	adminUserSvc := service.NewAdminUserService(adminRepo, roleRepo, auditRepo, zl)
	adminUserHandler := handler.NewAdminUserHandler(adminUserSvc)
	adminRoleHandler := handler.NewAdminRoleHandler(roleRepo)

	seedResetSvc := service.NewSeedResetService(
		cfg.Database.Host, cfg.Database.Port,
		cfg.Database.User, cfg.Database.Password,
		cfg.Database.SSLMode, zl,
	)
	seedHandler := handler.NewSeedHandler(seedResetSvc)

	// 10. Build gin engine and register routes
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(metrics.GinMiddleware())

	dbPing := func() bool {
		return sqlDB.PingContext(ctx) == nil
	}

	handler.RegisterRoutes(router, authHandler, dashboardHandler, userAdminHandler, vendorAdminHandler, productAdminHandler, orderAdminHandler, disputeAdminHandler, reportHandler, adminUserHandler, adminRoleHandler, seedHandler, adminRepo, auditRepo, []byte(cfg.JWT.Secret), dbPing)

	// 11. Start HTTP server with graceful shutdown
	srv := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: router,
	}

	go func() {
		zl.Info("admin-service listening", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			zl.Fatal("listen", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		zl.Warn("server shutdown", zap.Error(err))
	}
	_ = sqlDB.Close()
	if redisClient != nil {
		_ = redisClient.Close()
	}
	if vendorRMQPub != nil {
		vendorRMQPub.Close()
	}
	if productRMQPub != nil {
		productRMQPub.Close()
	}
	zl.Info("admin-service stopped")
}
