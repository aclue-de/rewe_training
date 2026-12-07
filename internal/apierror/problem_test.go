package apierror

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func decode(t *testing.T, rec *httptest.ResponseRecorder) Problem {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); ct != "application/problem+json" {
		t.Errorf("Content-Type = %q, want application/problem+json", ct)
	}
	var problem Problem
	if err := json.Unmarshal(rec.Body.Bytes(), &problem); err != nil {
		t.Fatalf("body is not a problem detail: %v", err)
	}
	return problem
}

// An unknown path answers with a problem detail, not with plain text.
func TestWrap_unknownPath_returnsProblemDetail(t *testing.T) {
	rec := httptest.NewRecorder()
	Wrap(http.NewServeMux()).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/does-not-exist", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	want := Problem{
		Type:   "about:blank",
		Title:  "Not Found",
		Status: http.StatusNotFound,
		Detail: "Unknown path. The API documentation is at /",
		Path:   "/does-not-exist",
	}
	if got := decode(t, rec); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// A handler that panics falls back to 500.
func TestWrap_handlerPanics_returns500(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /boom", func(http.ResponseWriter, *http.Request) { panic("boom") })

	rec := httptest.NewRecorder()
	Wrap(mux).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/boom", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if got := decode(t, rec).Title; got != "Internal Server Error" {
		t.Errorf("title = %q, want Internal Server Error", got)
	}
}
