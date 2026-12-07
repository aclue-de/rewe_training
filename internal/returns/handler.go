package returns

import (
	"encoding/json"
	"net/http"

	"github.com/aclue-de/rewe_training/internal/apierror"
	"github.com/aclue-de/rewe_training/internal/catalog"
	"github.com/aclue-de/rewe_training/internal/deposit"
)

// Handler serves the deposit return.
//
// The endpoint exists, the logic does not. That is the exercise — see
// README.md.
type Handler struct {
	products   *catalog.Repository
	calculator *deposit.Calculator
}

// NewHandler returns a handler that resolves products and prices their
// deposit with the given collaborators.
func NewHandler(products *catalog.Repository, calculator *deposit.Calculator) *Handler {
	return &Handler{products: products, calculator: calculator}
}

// Register adds the return route to mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/returns", h.calculateReturn)
}

func (h *Handler) calculateReturn(w http.ResponseWriter, r *http.Request) {
	var request Request
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		apierror.Write(w, http.StatusBadRequest, "Malformed request body")
		return
	}
	if err := request.Validate(); err != nil {
		apierror.Write(w, http.StatusBadRequest, err.Error())
		return
	}

	apierror.Write(w, http.StatusNotImplemented, "Deposit return is not implemented yet")
}
