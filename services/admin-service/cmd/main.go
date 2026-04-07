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
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/handler"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/repository"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/service"
	"github.com/iqmalr/iqmalr-pedia/admin-service/pkg/jwt"
	"github.com/iqmalr/iqmalr-pedia/admin-service/pkg/migrate"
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

	// 7. Construct services + handlers
	jwtMgr := jwt.NewManager(cfg.JWT.Secret, time.Duration(cfg.JWT.ExpiryHours)*time.Hour)
	authSvc := service.NewAuthService(adminRepo, jwtMgr)
	authHandler := handler.NewAuthHandler(authSvc)

	// 8. Build gin engine and register routes
	router := gin.New()
	router.Use(gin.Recovery())

	dbPing := func() bool {
		return sqlDB.PingContext(ctx) == nil
	}

	handler.RegisterRoutes(router, authHandler, adminRepo, auditRepo, []byte(cfg.JWT.Secret), dbPing)

	// 9. Start HTTP server with graceful shutdown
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
	zl.Info("admin-service stopped")
}
