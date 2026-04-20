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

	// Vendor Voucher error codes (VVCH_001 – VVCH_012).
	ErrCodeVVInvalidRequest      = "VVCH_001"
	ErrCodeVVCodeExists          = "VVCH_002"
	ErrCodeVVProductsRequired    = "VVCH_003"
	ErrCodeVVProductNotOwned     = "VVCH_004"
	ErrCodeVVPercentageRange     = "VVCH_005"
	ErrCodeVVMaxDiscountRequired = "VVCH_006"
	ErrCodeVVInvalidDates        = "VVCH_007"
	ErrCodeVVNotOwner            = "VVCH_008"
	ErrCodeVVNotFound            = "VVCH_009"
	ErrCodeVVCannotUpdate        = "VVCH_010"
	ErrCodeVVImmutableField      = "VVCH_011"
	ErrCodeVVEndDatePast         = "VVCH_012"
	ErrCodeVVUsageLimit          = "VVCH_013"
	ErrCodeVVUserLimit           = "VVCH_014"
	ErrCodeVVMinOrderNotMet      = "VVCH_015"
	ErrCodeVVNoApplicableItems   = "VVCH_016"
	ErrCodeVVExpired             = "VVCH_017"
	ErrCodeVVDisabled            = "VVCH_018"
	ErrCodeVVNotStarted          = "VVCH_019"
)

func newPromoError(code, message string, details ...map[string]any) *PromoError {
	var d map[string]any
	if len(details) > 0 {
		d = details[0]
	}
	return &PromoError{Code: code, Message: message, Details: d}
}
