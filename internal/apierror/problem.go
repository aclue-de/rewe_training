// Package apierror makes every failure answer as JSON: a problem detail
// (RFC 9457), never plain text.
package apierror

import (
	"encoding/json"
	"log"
	"net/http"
)

// Problem is a problem detail as defined by RFC 9457.
type Problem struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail,omitempty"`
	// Path is set when the request did not reach any route.
	Path string `json:"path,omitempty"`
}

// Write answers with a problem detail for status. detail may be empty.
func Write(w http.ResponseWriter, status int, detail string) {
	write(w, Problem{Status: status, Detail: detail})
}

func write(w http.ResponseWriter, problem Problem) {
	problem.Type = "about:blank"
	problem.Title = http.StatusText(problem.Status)
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(problem.Status)
	_ = json.NewEncoder(w).Encode(problem)
}

// Wrap puts the error handling around mux: requests that match no route get a
// problem detail instead of the plain-text answer of net/http, and a panic in a
// handler becomes a 500 instead of a dropped connection.
func Wrap(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer recoverPanic(w)

		fallback, pattern := mux.Handler(r)
		if pattern != "" {
			mux.ServeHTTP(w, r)
			return
		}
		unmatched(w, r, fallback)
	})
}

// unmatched lets net/http decide the status — 404, or 405 with an Allow
// header — and answers it as a problem detail.
func unmatched(w http.ResponseWriter, r *http.Request, fallback http.Handler) {
	probe := &statusProbe{header: http.Header{}, status: http.StatusOK}
	fallback.ServeHTTP(probe, r)

	if allow := probe.header.Get("Allow"); allow != "" {
		w.Header().Set("Allow", allow)
	}
	problem := Problem{Status: probe.status, Path: r.URL.Path}
	if probe.status == http.StatusNotFound {
		problem.Detail = "Unknown path. The API documentation is at /"
	}
	write(w, problem)
}

func recoverPanic(w http.ResponseWriter) {
	recovered := recover()
	if recovered == nil {
		return
	}
	if recovered == http.ErrAbortHandler {
		panic(recovered)
	}
	log.Printf("panic while serving request: %v", recovered)
	Write(w, http.StatusInternalServerError, "")
}

// statusProbe records the status and headers a handler would send and drops
// the body.
type statusProbe struct {
	header http.Header
	status int
}

func (p *statusProbe) Header() http.Header         { return p.header }
func (p *statusProbe) Write(b []byte) (int, error) { return len(b), nil }
func (p *statusProbe) WriteHeader(status int)      { p.status = status }
