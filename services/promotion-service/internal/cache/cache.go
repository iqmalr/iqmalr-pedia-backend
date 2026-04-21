package cache

import (
	"context"
	"time"
)

// Cache is a generic key-value cache interface.
type Cache interface {
	Get(ctx context.Context, key string, dest any) (bool, error)
	Set(ctx context.Context, key string, val any, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
}

// TTL constants per API contract caching strategy.
const (
	TTLPromoDetail     = 1 * time.Hour    // promo:{id}
	TTLPromoCode       = 5 * time.Minute  // promo:code:{code}
	TTLFlashSale       = 30 * time.Second // flashsale:{id}:products
	TTLUserVouchers    = 5 * time.Minute  // vouchers:user:{userId}
	TTLLoyaltyBalance  = 1 * time.Minute  // loyalty:{userId}
)

// Key builders.
func KeyPromoDetail(id string) string      { return "promo:" + id }
func KeyPromoCode(code string) string      { return "promo:code:" + code }
func KeyFlashSale(id string) string        { return "flashsale:" + id + ":products" }
func KeyUserVouchers(userID string) string  { return "vouchers:user:" + userID }
func KeyLoyaltyBalance(userID string) string { return "loyalty:" + userID }
