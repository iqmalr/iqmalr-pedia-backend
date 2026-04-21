package service

import (
	"testing"

	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/domain"
	"github.com/shopspring/decimal"
)

// ---------------------------------------------------------------------------
// cartWeightGrams
// ---------------------------------------------------------------------------

func TestCartWeightGrams_WithWeights(t *testing.T) {
	w1 := decimal.NewFromFloat(1.5) // 1.5 kg
	w2 := decimal.NewFromFloat(0.3) // 0.3 kg

	items := []domain.CartItem{
		{Quantity: 2, Weight: &w1}, // 2 × 1.5kg × 1000 = 3000g
		{Quantity: 1, Weight: &w2}, // 1 × 0.3kg × 1000 = 300g
	}

	got := cartWeightGrams(items)
	if got != 3300 {
		t.Errorf("expected 3300g, got %v", got)
	}
}

func TestCartWeightGrams_NoWeight_DefaultsPer100g(t *testing.T) {
	items := []domain.CartItem{
		{Quantity: 3, Weight: nil}, // 3 × 100g = 300g
		{Quantity: 2, Weight: nil}, // 2 × 100g = 200g
	}

	got := cartWeightGrams(items)
	if got != 500 {
		t.Errorf("expected 500g (5 items × 100g default), got %v", got)
	}
}

func TestCartWeightGrams_Empty_ReturnsMinimum500(t *testing.T) {
	got := cartWeightGrams(nil)
	if got != 500 {
		t.Errorf("expected minimum 500g for empty cart, got %v", got)
	}
}
