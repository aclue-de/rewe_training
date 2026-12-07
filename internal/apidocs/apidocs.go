// Package apidocs serves the API documentation: the OpenAPI document and a
// Swagger UI on top of it, so every endpoint can be called from the browser.
//
// openapi.json is maintained by hand. The tests in the main package fail if it
// lists an endpoint that is not routed, so it cannot silently drift from the
// handlers.
package apidocs

import (
	_ "embed"
	"net/http"
)

//go:embed openapi.json
var openAPI []byte

//go:embed index.html
var index []byte

// Register adds the documentation routes to mux: the Swagger UI at / and the
// OpenAPI document at /v3/api-docs.
func Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", serve("text/html; charset=utf-8", index))
	mux.HandleFunc("GET /v3/api-docs", serve("application/json", openAPI))
}

func serve(contentType string, body []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", contentType)
		_, _ = w.Write(body)
	}
}
