// Package deposit is what a package is worth.
package deposit

import "github.com/aclue-de/rewe_training/internal/catalog"

var ratesInCents = map[catalog.PackagingType]int{
	catalog.SingleUse:       25,
	catalog.ReusableGlass:   8,
	catalog.ReusablePlastic: 15,
	catalog.Crate:           150,
	catalog.NoDeposit:       0,
}

// Calculator calculates the deposit for a product and a given quantity.
type Calculator struct{}

// NewCalculator returns a calculator with the statutory rates.
func NewCalculator() *Calculator {
	return &Calculator{}
}

// RateInCents is the deposit for a single item of this product, in cents.
func (c *Calculator) RateInCents(product catalog.Product) int {
	return ratesInCents[product.Packaging]
}

// DepositInCents is the deposit for the given quantity of this product, in
// cents.
func (c *Calculator) DepositInCents(product catalog.Product, quantity int) int {
	return c.RateInCents(product) * quantity
}
