package catalog

import (
	"encoding/json"
	"net/http"

	"github.com/aclue-de/rewe_training/internal/apierror"
)

// Handler serves the product endpoints.
type Handler struct {
	products *Repository
}

// NewHandler returns a handler that reads from products.
func NewHandler(products *Repository) *Handler {
	return &Handler{products: products}
}

// Register adds the product routes to mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/products", h.findAll)
	mux.HandleFunc("GET /api/products/{id}", h.findByID)
}

func (h *Handler) findAll(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, h.products.FindAll())
}

func (h *Handler) findByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	product, ok := h.products.FindByID(id)
	if !ok {
		apierror.Write(w, http.StatusNotFound, "No product with id "+id)
		return
	}
	writeJSON(w, product)
}

func writeJSON(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(body)
}
