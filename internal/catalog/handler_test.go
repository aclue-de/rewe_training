package catalog

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func serve(t *testing.T, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	NewHandler(NewRepository()).Register(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

// GET /api/products returns the whole assortment.
func TestFindAll_noFilter_returnsAllProducts(t *testing.T) {
	rec := serve(t, http.MethodGet, "/api/products")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var products []Product
	if err := json.Unmarshal(rec.Body.Bytes(), &products); err != nil {
		t.Fatalf("body is not a product list: %v", err)
	}
	if len(products) != 8 {
		t.Errorf("got %d products, want 8", len(products))
	}
	if products[0].ID != "P-1001" {
		t.Errorf("first product = %q, want P-1001", products[0].ID)
	}
}

// GET /api/products/{id} returns the matching product.
func TestFindByID_knownID_returnsProduct(t *testing.T) {
	rec := serve(t, http.MethodGet, "/api/products/P-1003")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var product Product
	if err := json.Unmarshal(rec.Body.Bytes(), &product); err != nil {
		t.Fatalf("body is not a product: %v", err)
	}
	want := Product{ID: "P-1003", Name: "Lager 0.5 l", PriceCents: 99, Packaging: ReusableGlass}
	if product != want {
		t.Errorf("got %+v, want %+v", product, want)
	}
}

// GET /api/products/{id} returns 404 for an unknown id.
func TestFindByID_unknownID_returns404(t *testing.T) {
	rec := serve(t, http.MethodGet, "/api/products/P-9999")

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}
