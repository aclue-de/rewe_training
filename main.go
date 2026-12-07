// Command deposit-service serves the exercise API for the Base AI Training.
//
// The product catalogue works. POST /api/returns does not — building it is the
// exercise.
package main

import (
	"cmp"
	"log"
	"net/http"
	"os"

	"deposit-service/internal/apidocs"
	"deposit-service/internal/apierror"
	"deposit-service/internal/catalog"
	"deposit-service/internal/deposit"
	"deposit-service/internal/returns"
)

func main() {
	port := cmp.Or(os.Getenv("PORT"), "8080")
	log.Printf("deposit-service listening on http://localhost:%s", port)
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
