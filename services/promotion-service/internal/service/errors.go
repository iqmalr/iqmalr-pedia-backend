package service

import "fmt"

// PromoError is a typed promotion-service error that carries a machine-readable
// code, a human-readable message, and optional structured details.
type PromoError struct {
	Code    string
	Message string
	Details map[string]any
}

func (e *PromoError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// Promotion-domain error codes (PROMO_001 – PROMO_015).
const (
	ErrCodeCouponNotFound        = "PROMO_001"
	ErrCodeCouponInactive        = "PROMO_002"
	ErrCodeCouponExpired         = "PROMO_003"
	ErrCodeCouponNotStarted      = "PROMO_004"
	ErrCodeUsageLimitReached     = "PROMO_005"
	ErrCodeUserLimitReached      = "PROMO_006"
	ErrCodeMinPurchaseNotMet     = "PROMO_007"
	ErrCodeProductNotApplicable  = "PROMO_008"
	ErrCodeSegmentNotEligible    = "PROMO_009"
	ErrCodeFirstPurchaseRequired = "PROMO_010"
	ErrCodePaymentMethodInvalid  = "PROMO_011"
	ErrCodeNotStackable          = "PROMO_012"
	ErrCodeInsufficientStock     = "PROMO_013"
	ErrCodeFlashSaleUserLimit    = "PROMO_014"
	ErrCodeInsufficientPoints    = "PROMO_015"
)

func newPromoError(code, message string, details ...map[string]any) *PromoError {
	var d map[string]any
	if len(details) > 0 {
		d = details[0]
	}
	return &PromoError{Code: code, Message: message, Details: d}
}
