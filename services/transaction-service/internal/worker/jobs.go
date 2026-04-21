package worker

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/repository"
)

// Scheduler wraps the cron instance and all dependencies needed by background jobs.
type Scheduler struct {
	cron            *cron.Cron
	log             *zap.Logger
	db              *gorm.DB
	checkoutRepo    repository.CheckoutRepository
	stockResRepo    repository.StockReservationRepository
	paymentRepo     repository.PaymentRepository
	orderRepo       repository.OrderRepository
	orderHistRepo   repository.OrderStatusHistoryRepository
	couponUsageRepo repository.CouponUsageRepository
	couponRepo      *repository.CouponRepository
	cartRepo        *repository.CartRepository
}

// NewScheduler constructs a Scheduler. Jobs are registered separately via RegisterJobs.
func NewScheduler(log *zap.Logger) *Scheduler {
	return &Scheduler{
		cron: cron.New(cron.WithLocation(time.UTC)),
		log:  log,
	}
}

// RegisterJobs wires all repository dependencies and registers cron entries.
// Call this once before Start().
func (s *Scheduler) RegisterJobs(
	db *gorm.DB,
	checkoutRepo repository.CheckoutRepository,
	stockResRepo repository.StockReservationRepository,
	paymentRepo repository.PaymentRepository,
	orderRepo repository.OrderRepository,
	orderHistRepo repository.OrderStatusHistoryRepository,
	couponUsageRepo repository.CouponUsageRepository,
	couponRepo *repository.CouponRepository,
	cartRepo *repository.CartRepository,
) {
	s.db = db
	s.checkoutRepo = checkoutRepo
	s.stockResRepo = stockResRepo
	s.paymentRepo = paymentRepo
	s.orderRepo = orderRepo
	s.orderHistRepo = orderHistRepo
	s.couponUsageRepo = couponUsageRepo
	s.couponRepo = couponRepo
	s.cartRepo = cartRepo

	_, _ = s.cron.AddFunc("@every 1m", s.expireCheckoutSessions)
	_, _ = s.cron.AddFunc("@every 5m", s.expirePendingPayments)
	_, _ = s.cron.AddFunc("0 3 * * *", s.cleanupAbandonedCarts)
}

// Start begins cron scheduling. Non-blocking.
func (s *Scheduler) Start() {
	s.cron.Start()
	s.log.Info("worker scheduler started")
}

// Stop gracefully drains the cron scheduler, waiting for running jobs to finish.
func (s *Scheduler) Stop() {
	ctx := s.cron.Stop()
	<-ctx.Done()
	s.log.Info("worker scheduler stopped")
}

// ─── Job: expire checkout sessions ───────────────────────────────────────────

// expireCheckoutSessions runs every minute. It finds all active checkout sessions
// past their expires_at and, within a single DB transaction, marks each as expired
// and releases its stock reservations.
func (s *Scheduler) expireCheckoutSessions() {
	defer func() {
		if r := recover(); r != nil {
			s.log.Error("panic in expireCheckoutSessions", zap.Any("panic", r))
		}
	}()

	ctx := context.Background()

	sessions, err := s.checkoutRepo.FindExpiredActive(ctx)
	if err != nil {
		s.log.Error("expireCheckoutSessions: find expired active", zap.Error(err))
		return
	}
	if len(sessions) == 0 {
		return
	}

	processed := 0
	for _, sess := range sessions {
		sessID := sess.ID.String()
		txErr := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := s.checkoutRepo.MarkAsExpired(ctx, sessID); err != nil {
				return err
			}
			return s.stockResRepo.ReleaseBySessionID(ctx, sessID)
		})
		if txErr != nil {
			s.log.Error("expireCheckoutSessions: transaction failed",
				zap.String("session_id", sessID),
				zap.Error(txErr),
			)
			continue
		}
		processed++
	}

	s.log.Info("expireCheckoutSessions: done",
		zap.Int("processed", processed),
		zap.Int("total", len(sessions)),
	)
}

// ─── Job: expire pending payments ────────────────────────────────────────────

// expirePendingPayments runs every 5 minutes. For each pending payment past its
// expired_at it atomically: marks the payment expired, cancels the linked order
// (if still pending), appends an order status history row, and invalidates any
// coupon usage on that order.
func (s *Scheduler) expirePendingPayments() {
	defer func() {
		if r := recover(); r != nil {
			s.log.Error("panic in expirePendingPayments", zap.Any("panic", r))
		}
	}()

	ctx := context.Background()

	payments, err := s.paymentRepo.FindExpiredPending(ctx, 100)
	if err != nil {
		s.log.Error("expirePendingPayments: find expired pending", zap.Error(err))
		return
	}
	if len(payments) == 0 {
		return
	}

	processed := 0
	for i := range payments {
		p := &payments[i]

		// Idempotency: skip payments already expired.
		if p.Status == domain.PaymentStatusExpired {
			continue
		}

		txErr := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			// 1. Mark payment as expired.
			if err := s.paymentRepo.WithTx(tx).UpdateStatus(ctx, p.ID.String(), domain.PaymentStatusExpired); err != nil {
				return err
			}

			// 2. Load the order; bail out gracefully when it no longer exists.
			order := p.Order
			if order == nil {
				s.log.Warn("expirePendingPayments: payment has nil order",
					zap.String("payment_id", p.ID.String()),
					zap.String("order_id", p.OrderID.String()),
				)
				return nil
			}

			// Only cancel if the order is still in pending state.
			if order.Status != domain.OrderStatusPending {
				return nil
			}

			// 3. Cancel the order.
			systemActorID := uuid.Nil.String()
			reason := "payment_expired"
			if err := s.orderRepo.WithTx(tx).Cancel(ctx, order.ID.String(), reason, systemActorID); err != nil {
				return err
			}

			// 4. Append order status history entry.
			statusFrom := string(order.Status)
			statusTo := string(domain.OrderStatusCancelled)
			changedByType := "system"
			cancelReason := reason
			hist := &domain.OrderStatusHistory{
				OrderID:       order.ID,
				StatusFrom:    &statusFrom,
				StatusTo:      statusTo,
				Reason:        &cancelReason,
				ChangedBy:     nil,
				ChangedByType: changedByType,
			}
			if err := s.orderHistRepo.WithTx(tx).Create(ctx, hist); err != nil {
				// Non-fatal: log and continue; cancellation is already persisted.
				s.log.Warn("expirePendingPayments: history insert failed",
					zap.String("order_id", order.ID.String()),
					zap.Error(err),
				)
			}

			// 5. Coupon invalidation (mirrors order_service.CancelOrder pattern).
			// Coupon usage is only created after a successful payment, so for orders
			// that never paid there is typically no usage row. We still check
			// defensively to handle any edge-case where usage was pre-recorded.
			if order.CouponCode != nil && *order.CouponCode != "" {
				func() {
					usage, err := s.couponUsageRepo.WithTx(tx).FindByOrderID(ctx, order.ID)
					if err != nil {
						s.log.Warn("expirePendingPayments: coupon usage lookup failed",
							zap.String("order_id", order.ID.String()),
							zap.Error(err),
						)
						return
					}
					if usage == nil || !usage.IsValid {
						return
					}

					if err := s.couponUsageRepo.WithTx(tx).Invalidate(ctx, usage.ID, "payment_expired"); err != nil {
						s.log.Warn("expirePendingPayments: coupon usage invalidation failed",
							zap.String("usage_id", usage.ID.String()),
							zap.Error(err),
						)
						return
					}

					if err := tx.WithContext(ctx).
						Model(&domain.Coupon{}).
						Where("id = ?", usage.CouponID).
						Update("used_count", gorm.Expr("GREATEST(used_count - 1, 0)")).Error; err != nil {
						s.log.Warn("expirePendingPayments: coupon used_count decrement failed",
							zap.String("coupon_id", usage.CouponID.String()),
							zap.Error(err),
						)
					}
				}()
			}

			return nil
		})

		if txErr != nil {
			s.log.Error("expirePendingPayments: transaction failed",
				zap.String("payment_id", p.ID.String()),
				zap.String("order_id", p.OrderID.String()),
				zap.Error(txErr),
			)
			continue
		}
		processed++
	}

	s.log.Info("expirePendingPayments: done",
		zap.Int("processed", processed),
		zap.Int("total", len(payments)),
	)
}

// ─── Job: cleanup abandoned carts ────────────────────────────────────────────

// cleanupAbandonedCarts runs daily at 03:00 UTC. It marks as 'abandoned' every
// active cart that has not been updated in the past 30 days.
func (s *Scheduler) cleanupAbandonedCarts() {
	defer func() {
		if r := recover(); r != nil {
			s.log.Error("panic in cleanupAbandonedCarts", zap.Any("panic", r))
		}
	}()

	ctx := context.Background()
	cutoff := time.Now().UTC().AddDate(0, 0, -30)

	rows, err := s.cartRepo.MarkAbandonedBefore(ctx, cutoff)
	if err != nil {
		s.log.Error("cleanupAbandonedCarts: mark abandoned failed", zap.Error(err))
		return
	}

	s.log.Info("cleanupAbandonedCarts: done", zap.Int64("rows_affected", rows))
}
