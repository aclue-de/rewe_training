// Package catalog is what the store sells.
package catalog

// PackagingType is how a product is packaged. It determines whether a deposit
// applies.
type PackagingType string

const (
	SingleUse       PackagingType = "SINGLE_USE"
	ReusableGlass   PackagingType = "REUSABLE_GLASS"
	ReusablePlastic PackagingType = "REUSABLE_PLASTIC"
	Crate           PackagingType = "CRATE"
	NoDeposit       PackagingType = "NO_DEPOSIT"
)

// Product is a product in the assortment.
type Product struct {
	// ID is the article number, for example "P-1001".
	ID string `json:"id"`
	// Name is the label as printed on the receipt.
	Name string `json:"name"`
	// PriceCents is the sales price in cents, deposit not included.
	PriceCents int `json:"priceCents"`
	// Packaging determines the deposit rate.
	Packaging PackagingType `json:"packaging"`
}
