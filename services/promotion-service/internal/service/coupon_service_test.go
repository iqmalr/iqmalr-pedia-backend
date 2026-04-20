package service

import (
	"testing"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/dto"
)

// ---------------------------------------------------------------------------
// calculateDiscount
// ---------------------------------------------------------------------------

func TestCalculateDiscount_Percentage(t *testing.T) {
	c := &domain.Coupon{Type: "percentage", Value: 10} // 10%
	got := calculateDiscount(c, 200000, 0)
	if got != 20000 {
		t.Errorf("expected 20000, got %v", got)
	}
}

func TestCalculateDiscount_Percentage_CappedByMaxDiscount(t *testing.T) {
	max := 15000.0
	c := &domain.Coupon{Type: "percentage", Value: 50, MaxDiscount: &max} // 50% tapi cap 15k
	got := calculateDiscount(c, 200000, 0)
	if got != 15000 {
		t.Errorf("expected 15000 (capped), got %v", got)
	}
}

func TestCalculateDiscount_Fixed(t *testing.T) {
	c := &domain.Coupon{Type: "fixed", Value: 25000}
	got := calculateDiscount(c, 200000, 0)
	if got != 25000 {
		t.Errorf("expected 25000, got %v", got)
	}
}

func TestCalculateDiscount_Fixed_ExceedsSubtotal(t *testing.T) {
	c := &domain.Coupon{Type: "fixed", Value: 50000}
	got := calculateDiscount(c, 30000, 0) // Discount > subtotal
	if got != 30000 {
		t.Errorf("expected 30000 (capped to subtotal), got %v", got)
	}
}

func TestCalculateDiscount_FreeShipping(t *testing.T) {
	c := &domain.Coupon{Type: "shipping"}
	got := calculateDiscount(c, 200000, 18000)
	if got != 18000 {
		t.Errorf("expected 18000 (shipping cost), got %v", got)
	}
}

func TestCalculateDiscount_UnknownType_ReturnsZero(t *testing.T) {
	c := &domain.Coupon{Type: "invalid"}
	got := calculateDiscount(c, 200000, 18000)
	if got != 0 {
		t.Errorf("expected 0 for unknown type, got %v", got)
	}
}

// ---------------------------------------------------------------------------
// isCartApplicable
// ---------------------------------------------------------------------------

func TestIsCartApplicable_NoRestriction(t *testing.T) {
	c := &domain.Coupon{ApplicableIDs: domain.JSON(`[]`)}
	items := []dto.CartItem{{ProductID: uuid.New(), Quantity: 1, Price: 100000}}

	if !isCartApplicable(c, items) {
		t.Error("expected applicable when no restriction configured")
	}
}

func TestIsCartApplicable_EmptyCart(t *testing.T) {
	c := &domain.Coupon{ApplicableIDs: domain.JSON(`[]`)}
	if isCartApplicable(c, nil) {
		t.Error("expected not applicable for empty cart")
	}
}

func TestIsCartApplicable_ProductMatch(t *testing.T) {
	pid := uuid.New()
	c := &domain.Coupon{
		ApplicableType: "products",
		ApplicableIDs:  domain.JSON(`["` + pid.String() + `"]`),
	}
	items := []dto.CartItem{
		{ProductID: pid, Quantity: 1, Price: 100000},
	}

	if !isCartApplicable(c, items) {
		t.Error("expected applicable when product matches")
	}
}

func TestIsCartApplicable_ProductNoMatch(t *testing.T) {
	c := &domain.Coupon{
		ApplicableType: "products",
		ApplicableIDs:  domain.JSON(`["` + uuid.New().String() + `"]`),
	}
	items := []dto.CartItem{
		{ProductID: uuid.New(), Quantity: 1, Price: 100000}, // Different product.
	}

	if isCartApplicable(c, items) {
		t.Error("expected not applicable when no product matches")
	}
}

func TestIsCartApplicable_CategoryMatch(t *testing.T) {
	catID := uuid.New().String()
	c := &domain.Coupon{
		ApplicableType: "categories",
		ApplicableIDs:  domain.JSON(`["` + catID + `"]`),
	}
	items := []dto.CartItem{
		{ProductID: uuid.New(), CategoryID: catID, Quantity: 1, Price: 50000},
	}

	if !isCartApplicable(c, items) {
		t.Error("expected applicable when category matches")
	}
}

// ---------------------------------------------------------------------------
// buildApplicableItems
// ---------------------------------------------------------------------------

func TestBuildApplicableItems_ProportionalDistribution(t *testing.T) {
	c := &domain.Coupon{Type: "percentage", Value: 10}
	items := []dto.CartItem{
		{ProductID: uuid.New(), Quantity: 1, Price: 100000}, // 100k
		{ProductID: uuid.New(), Quantity: 2, Price: 50000},  // 100k (2×50k)
	}
	// Total subtotal = 200k, discount = 20k
	result := buildApplicableItems(c, items, 20000)

	if len(result) != 2 {
		t.Fatalf("expected 2 items, got %d", len(result))
	}
	// Each item has 50% of subtotal → 50% of discount = 10000 each.
	if result[0].DiscountAmount != 10000 {
		t.Errorf("item 0 discount: expected 10000, got %v", result[0].DiscountAmount)
	}
	if result[1].DiscountAmount != 10000 {
		t.Errorf("item 1 discount: expected 10000, got %v", result[1].DiscountAmount)
	}
}

func TestBuildApplicableItems_EmptyItems_ReturnsNil(t *testing.T) {
	c := &domain.Coupon{}
	if result := buildApplicableItems(c, nil, 10000); result != nil {
		t.Error("expected nil for empty items")
	}
}

func TestBuildApplicableItems_ZeroDiscount_ReturnsNil(t *testing.T) {
	c := &domain.Coupon{}
	items := []dto.CartItem{{ProductID: uuid.New(), Quantity: 1, Price: 100000}}
	if result := buildApplicableItems(c, items, 0); result != nil {
		t.Error("expected nil for zero discount")
	}
}

// ---------------------------------------------------------------------------
// containsString (case-insensitive)
// ---------------------------------------------------------------------------

func TestContainsString(t *testing.T) {
	slice := []string{"abc", "DEF", "GhI"}

	tests := []struct {
		val  string
		want bool
	}{
		{"abc", true},
		{"ABC", true},
		{"def", true},
		{"ghi", true},
		{"xyz", false},
		{"", false},
	}
	for _, tc := range tests {
		if got := containsString(slice, tc.val); got != tc.want {
			t.Errorf("containsString(%v, %q) = %v, want %v", slice, tc.val, got, tc.want)
		}
	}
}

// ---------------------------------------------------------------------------
// couponTypeFromDB / mapSortParam / mapApplicableType
// ---------------------------------------------------------------------------

func TestCouponTypeFromDB(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"percentage", "PERCENTAGE"},
		{"fixed", "FIXED_AMOUNT"},
		{"shipping", "FREE_SHIPPING"},
		{"bogo", "BUY_X_GET_Y"},
		{"unknown", "UNKNOWN"},
	}
	for _, tc := range tests {
		if got := couponTypeFromDB(tc.in); got != tc.want {
			t.Errorf("couponTypeFromDB(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestMapSortParam(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"-createdAt", "created_at DESC"},
		{"createdAt", "created_at ASC"},
		{"-endDate", "end_date DESC"},
		{"endDate", "end_date ASC"},
		{"", "created_at DESC"},
		{"random", "created_at DESC"},
	}
	for _, tc := range tests {
		if got := mapSortParam(tc.in); got != tc.want {
			t.Errorf("mapSortParam(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
