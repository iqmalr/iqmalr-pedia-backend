package service

import (
	"context"
	"fmt"
	"strings"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// SeedResetService handles wiping seed data across all databases.
// It reuses the admin-service DB credentials (same postgres host) and
// opens temporary connections to each database.
type SeedResetService struct {
	host     string
	port     int
	user     string
	password string
	sslMode  string
	logger   *zap.Logger
}

// NewSeedResetService creates a SeedResetService using the shared postgres credentials.
func NewSeedResetService(host string, port int, user, password, sslMode string, logger *zap.Logger) *SeedResetService {
	return &SeedResetService{
		host:     host,
		port:     port,
		user:     user,
		password: password,
		sslMode:  sslMode,
		logger:   logger,
	}
}

// dbDSN returns a GORM-compatible DSN for the given database name.
func (s *SeedResetService) dbDSN(dbName string) string {
	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=%s",
		s.host, s.user, s.password, dbName, s.port, s.sslMode,
	)
}

// openDB opens a temporary GORM connection to the specified database.
func (s *SeedResetService) openDB(dbName string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(s.dbDSN(dbName)), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", dbName, err)
	}
	return db, nil
}

// truncateTables runs TRUNCATE CASCADE on the given tables within a single DB connection.
func (s *SeedResetService) truncateTables(ctx context.Context, db *gorm.DB, dbName string, tables []string) error {
	if len(tables) == 0 {
		return nil
	}
	sql := fmt.Sprintf("TRUNCATE TABLE %s CASCADE", strings.Join(tables, ", "))
	if err := db.WithContext(ctx).Exec(sql).Error; err != nil {
		s.logger.Error("truncate failed", zap.String("db", dbName), zap.Error(err))
		return fmt.Errorf("truncate %s: %w", dbName, err)
	}
	s.logger.Info("truncated tables", zap.String("db", dbName), zap.Strings("tables", tables))
	return nil
}

// databaseTables defines which tables to truncate per database.
// Migration-seeded reference data (admin_roles, shipping_providers, etc.) is excluded.
var databaseTables = map[string][]string{
	"auth_db": {
		"email_verification_tokens",
		"refresh_tokens",
		"users",
	},
	"user_db": {
		"user_wishlists",
		"user_addresses",
		"user_preferences",
		"user_profiles",
	},
	"vendor_db": {
		"vendor_bank_accounts",
		"vendor_users",
		"vendor_settings",
		"vendor_documents",
		"vendor_invitations",
		"vendor_stores",
	},
	"product_db": {
		"product_review_helpful",
		"product_review_images",
		"product_reviews",
		"product_views",
		"product_reports",
		"product_images",
		"product_attributes",
		"product_variants",
		"products",
		"categories",
	},
	"transaction_db": {
		"disputes",
		"transactions",
		"stock_reservations",
		"checkout_sessions",
		"order_status_histories",
		"payments",
		"order_items",
		"orders",
		"cart_items",
		"carts",
		"coupon_usages",
		"coupons",
		"withdrawals",
	},
	"promotion_db": {
		"vendor_voucher_usages",
		"vendor_voucher_products",
		"vendor_vouchers",
		"coupon_usages",
		"coupons",
		"promotion_products",
		"promotions",
		"flash_sale_products",
		"flash_sales",
		"banners",
		"loyalty_transactions",
		"loyalty_accounts",
		"vouchers",
	},
	"notification_db": {
		"push_notification_logs",
		"email_logs",
		"sms_logs",
		"notifications",
		"notification_preferences",
		"device_tokens",
	},
	"search_db": {
		"recent_searches",
		"search_query_logs",
		"search_click_events",
	},
	"media_db": {
		"media_variants",
		"media_files",
	},
	"admin_db": {
		"admin_audit_logs",
		// admin_users and admin_roles are kept — super_admin re-seeded on startup
	},
}

// ResetAll truncates seed data across all service databases.
// Returns a summary of what was cleared and any errors encountered.
func (s *SeedResetService) ResetAll(ctx context.Context) ([]ResetResult, error) {
	var results []ResetResult
	var errs []string

	for dbName, tables := range databaseTables {
		r := ResetResult{Database: dbName, Tables: len(tables)}

		db, err := s.openDB(dbName)
		if err != nil {
			r.Status = "error"
			r.Error = err.Error()
			results = append(results, r)
			errs = append(errs, err.Error())
			continue
		}
		sqlDB, _ := db.DB()

		if err := s.truncateTables(ctx, db, dbName, tables); err != nil {
			r.Status = "error"
			r.Error = err.Error()
			errs = append(errs, err.Error())
		} else {
			r.Status = "cleared"
		}

		results = append(results, r)
		_ = sqlDB.Close()
	}

	if len(errs) > 0 {
		return results, fmt.Errorf("reset errors: %s", strings.Join(errs, "; "))
	}
	return results, nil
}

// ResetResult describes the outcome of resetting a single database.
type ResetResult struct {
	Database string `json:"database"`
	Tables   int    `json:"tables"`
	Status   string `json:"status"`
	Error    string `json:"error,omitempty"`
}
