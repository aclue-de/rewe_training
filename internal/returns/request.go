// Package returns is what a customer hands back.
package returns

import (
	"errors"
	"fmt"
	"strings"
)

// Request is what a customer hands back at the return machine.
type Request struct {
	Items []Item `json:"items"`
}

// Item is one position of a return.
type Item struct {
	// ProductID is the article number of the returned product.
	ProductID string `json:"productId"`
	// Quantity is the number of items returned.
	Quantity int `json:"quantity"`
}

// Validate checks the shape of the request, not its content: whether the
// products exist is up to the handler.
func (r Request) Validate() error {
	if len(r.Items) == 0 {
		return errors.New("items: must not be empty")
	}
	for i, item := range r.Items {
		if strings.TrimSpace(item.ProductID) == "" {
			return fmt.Errorf("items[%d].productId: must not be blank", i)
		}
	}
	return nil
}
