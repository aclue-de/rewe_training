package returns

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aclue-de/rewe_training/internal/catalog"
	"github.com/aclue-de/rewe_training/internal/deposit"
)

// These tests describe today's behaviour: the endpoint is reachable but has no
// logic. The first one goes away once the endpoint is implemented — then new
// tests describe what it should do.

func postReturn(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	NewHandler(catalog.NewRepository(), deposit.NewCalculator()).Register(mux)
	req := httptest.NewRequest(http.MethodPost, "/api/returns", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

// POST /api/returns returns 501 while the logic is missing.
func TestCalculateReturn_withoutImplementation_returns501(t *testing.T) {
	rec := postReturn(t, `{ "items": [ { "productId": "P-1001", "quantity": 6 } ] }`)

	if rec.Code != http.StatusNotImplemented {
		t.Errorf("status = %d, want 501", rec.Code)
	}
}

// POST /api/returns rejects an empty return.
func TestCalculateReturn_emptyItemList_returns400(t *testing.T) {
	rec := postReturn(t, `{ "items": [] }`)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}
