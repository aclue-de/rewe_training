package deposit

import (
	"testing"

	"github.com/aclue-de/rewe_training/internal/catalog"
)

func product(packaging catalog.PackagingType) catalog.Product {
	return catalog.Product{ID: "P-0000", Name: "Test product", PriceCents: 100, Packaging: packaging}
}

// A single-use bottle is worth 25 cents.
func TestDepositInCents_singleUseBottle_returns25(t *testing.T) {
	got := NewCalculator().DepositInCents(product(catalog.SingleUse), 1)

	if got != 25 {
		t.Errorf("got %d, want 25", got)
	}
}

// Six single-use bottles are worth 150 cents.
func TestDepositInCents_sixSingleUseBottles_returns150(t *testing.T) {
	got := NewCalculator().DepositInCents(product(catalog.SingleUse), 6)

	if got != 150 {
		t.Errorf("got %d, want 150", got)
	}
}

// A crate is worth 150 cents.
func TestDepositInCents_crate_returns150(t *testing.T) {
	got := NewCalculator().DepositInCents(product(catalog.Crate), 1)

	if got != 150 {
		t.Errorf("got %d, want 150", got)
	}
}
