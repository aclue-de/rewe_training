package catalog

import "slices"

// Repository gives access to the assortment.
//
// In-memory on purpose: this project is about the workflow, not about
// persistence. Swap the seed for a database and the rest of the code stays as
// it is.
type Repository struct {
	products []Product
}

// NewRepository returns a repository holding the seed assortment.
func NewRepository() *Repository {
	return &Repository{products: []Product{
		{ID: "P-1001", Name: "Sparkling water 0.5 l", PriceCents: 79, Packaging: SingleUse},
		{ID: "P-1002", Name: "Apple spritzer 1.0 l", PriceCents: 149, Packaging: ReusablePlastic},
		{ID: "P-1003", Name: "Lager 0.5 l", PriceCents: 99, Packaging: ReusableGlass},
		{ID: "P-1004", Name: "Lager crate 20 x 0.5 l", PriceCents: 1799, Packaging: Crate},
		{ID: "P-1005", Name: "Whole milk 1 l", PriceCents: 129, Packaging: NoDeposit},
		{ID: "P-1006", Name: "Cola 1.5 l", PriceCents: 189, Packaging: SingleUse},
		{ID: "P-1007", Name: "Yoghurt 500 g", PriceCents: 99, Packaging: NoDeposit},
		{ID: "P-1008", Name: "Orange juice 0.7 l", PriceCents: 229, Packaging: ReusableGlass},
	}}
}

// FindAll returns the whole assortment.
func (r *Repository) FindAll() []Product {
	return slices.Clone(r.products)
}

// FindByID returns the product with this article number. The second result is
// false if there is none.
func (r *Repository) FindByID(id string) (Product, bool) {
	for _, product := range r.products {
		if product.ID == id {
			return product, true
		}
	}
	return Product{}, false
}
