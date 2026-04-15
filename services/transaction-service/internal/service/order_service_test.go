package service

import (
	"testing"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/dto"
)

// ---------------------------------------------------------------------------
// isAdminRole
// ---------------------------------------------------------------------------

func TestIsAdminRole(t *testing.T) {
	tests := []struct {
		role string
		want bool
	}{
		{"admin", true},
		{"super_admin", true},
		{"superadmin", true},
		{"Admin", true},
		{"SUPER_ADMIN", true},
		{" admin ", true},
		{"customer", false},
		{"vendor", false},
		{"", false},
		{"administrator", false},
	}
	for _, tc := range tests {
		t.Run(tc.role, func(t *testing.T) {
			if got := isAdminRole(tc.role); got != tc.want {
				t.Errorf("isAdminRole(%q) = %v, want %v", tc.role, got, tc.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// parseUserUUID
// ---------------------------------------------------------------------------

func TestParseUserUUID(t *testing.T) {
	validID := uuid.New().String()

	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"valid UUID", validID, false},
		{"valid with spaces", "  " + validID + "  ", false},
		{"empty string", "", true},
		{"invalid format", "not-a-uuid", true},
		{"partial UUID", "550e8400-e29b-41d4", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseUserUUID(tc.input)
			if (err != nil) != tc.wantErr {
				t.Errorf("parseUserUUID(%q) error = %v, wantErr %v", tc.input, err, tc.wantErr)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// matchCartLines
// ---------------------------------------------------------------------------

func TestMatchCartLines_HappyPath(t *testing.T) {
	pid1 := uuid.New()
	pid2 := uuid.New()
	vid1 := uuid.New()

	cartItems := []domain.CartItem{
		{ProductID: pid1, VariantID: nil, Quantity: 2, ProductName: "Product A"},
		{ProductID: pid2, VariantID: &vid1, Quantity: 1, ProductName: "Product B"},
	}

	want := []dto.CreateOrderItemLine{
		{ProductID: pid1, VariantID: nil, Quantity: 2},
		{ProductID: pid2, VariantID: &vid1, Quantity: 1},
	}

	matched, err := matchCartLines(cartItems, want)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(matched) != 2 {
		t.Errorf("expected 2 matched items, got %d", len(matched))
	}
}

func TestMatchCartLines_ProductNotInCart(t *testing.T) {
	cartItems := []domain.CartItem{
		{ProductID: uuid.New(), Quantity: 1},
	}
	want := []dto.CreateOrderItemLine{
		{ProductID: uuid.New(), Quantity: 1}, // Different product ID.
	}

	_, err := matchCartLines(cartItems, want)
	if err == nil {
		t.Fatal("expected error for product not in cart")
	}
}

func TestMatchCartLines_QuantityMismatch(t *testing.T) {
	pid := uuid.New()
	cartItems := []domain.CartItem{
		{ProductID: pid, Quantity: 3},
	}
	want := []dto.CreateOrderItemLine{
		{ProductID: pid, Quantity: 5}, // Quantity doesn't match cart.
	}

	_, err := matchCartLines(cartItems, want)
	if err == nil {
		t.Fatal("expected error for quantity mismatch")
	}
}

func TestMatchCartLines_VariantMismatch(t *testing.T) {
	pid := uuid.New()
	vid := uuid.New()
	otherVid := uuid.New()

	cartItems := []domain.CartItem{
		{ProductID: pid, VariantID: &vid, Quantity: 1},
	}
	want := []dto.CreateOrderItemLine{
		{ProductID: pid, VariantID: &otherVid, Quantity: 1}, // Wrong variant.
	}

	_, err := matchCartLines(cartItems, want)
	if err == nil {
		t.Fatal("expected error for variant mismatch")
	}
}

// ---------------------------------------------------------------------------
// validateOrderTransition (via orderService method)
// ---------------------------------------------------------------------------

func TestValidateOrderTransition(t *testing.T) {
	// We need an orderService instance to call the method.
	// Pass nil for all deps since validateOrderTransition doesn't use them.
	svc := &orderService{}

	validStatuses := []domain.OrderStatus{
		domain.OrderStatusPending,
		domain.OrderStatusConfirmed,
		domain.OrderStatusProcessing,
		domain.OrderStatusShipped,
		domain.OrderStatusDelivered,
		domain.OrderStatusCompleted,
		domain.OrderStatusCancelled,
	}
	for _, status := range validStatuses {
		t.Run("valid_"+string(status), func(t *testing.T) {
			if err := svc.validateOrderTransition(domain.OrderStatusPending, status); err != nil {
				t.Errorf("expected valid transition to %s, got error: %v", status, err)
			}
		})
	}

	invalidStatuses := []domain.OrderStatus{
		"invalid_status",
		"",
		"PENDING", // Case-sensitive: only lowercase allowed.
	}
	for _, status := range invalidStatuses {
		t.Run("invalid_"+string(status), func(t *testing.T) {
			if err := svc.validateOrderTransition(domain.OrderStatusPending, status); err == nil {
				t.Errorf("expected error for transition to %q", status)
			}
		})
	}
}
