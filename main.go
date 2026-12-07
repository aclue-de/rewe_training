// Command rewe-training serves the exercise API for the Base AI Training.
//
// The product catalogue works. POST /api/returns does not — building it is the
// exercise.
package main

import (
	"cmp"
	"log"
	"net/http"
	"os"

	"github.com/aclue-de/rewe_training/internal/apidocs"
	"github.com/aclue-de/rewe_training/internal/apierror"
	"github.com/aclue-de/rewe_training/internal/catalog"
	"github.com/aclue-de/rewe_training/internal/deposit"
	"github.com/aclue-de/rewe_training/internal/returns"
)

func main() {
	port := cmp.Or(os.Getenv("PORT"), "8080")
	log.Printf("rewe-training listening on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, newServer()))
}

// newServer wires every package into one handler. This is the only place that
// knows all of them.
func newServer() http.Handler {
	products := catalog.NewRepository()
	calculator := deposit.NewCalculator()

	mux := http.NewServeMux()
	apidocs.Register(mux)
	catalog.NewHandler(products).Register(mux)
	returns.NewHandler(products, calculator).Register(mux)

	return apierror.Wrap(mux)
}
