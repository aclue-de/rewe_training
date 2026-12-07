package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// These tests guard the API documentation — it is the entry point for everyone
// using this project.

type openAPIDocument struct {
	Info  struct{ Title string }                `json:"info"`
	Paths map[string]map[string]json.RawMessage `json:"paths"`
}

func fetchAPIDocs(t *testing.T) openAPIDocument {
	t.Helper()
	rec := httptest.NewRecorder()
	newServer().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v3/api-docs", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v3/api-docs: status = %d, want 200", rec.Code)
	}
	var doc openAPIDocument
	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatalf("GET /v3/api-docs is not an OpenAPI document: %v", err)
	}
	return doc
}

// The OpenAPI document lists all three endpoints, and every documented
// operation is routed.
func TestAPIDocs_served_listsAllEndpointsAndEachIsRouted(t *testing.T) {
	doc := fetchAPIDocs(t)

	if doc.Info.Title != "deposit-service" {
		t.Errorf("title = %q, want deposit-service", doc.Info.Title)
	}
	for _, path := range []string{"/api/products", "/api/products/{id}", "/api/returns"} {
		if _, ok := doc.Paths[path]; !ok {
			t.Errorf("path %s is missing", path)
		}
	}
	for path, operations := range doc.Paths {
		for method := range operations {
			target := strings.ReplaceAll(path, "{id}", "P-1001")
			req := httptest.NewRequest(strings.ToUpper(method), target, strings.NewReader("{}"))
			rec := httptest.NewRecorder()
			newServer().ServeHTTP(rec, req)
			if rec.Code == http.StatusNotFound || rec.Code == http.StatusMethodNotAllowed {
				t.Errorf("%s %s is documented but not routed (status %d)", strings.ToUpper(method), path, rec.Code)
			}
		}
	}
}

// The documentation shows the three endpoints and nothing else.
func TestAPIDocs_served_containsNothingBesidesTheAPI(t *testing.T) {
	doc := fetchAPIDocs(t)

	if len(doc.Paths) != 3 {
		t.Errorf("got %d paths, want 3", len(doc.Paths))
	}
}

// The root path serves the Swagger UI.
func TestRoot_opened_servesSwaggerUI(t *testing.T) {
	rec := httptest.NewRecorder()
	newServer().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "swagger-ui") {
		t.Error("the page at / does not load the Swagger UI")
	}
}
