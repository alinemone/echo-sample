// Package orders is the /v1/orders endpoint group — the template's example
// vertical slice. Request/response DTOs are per-version by construction:
// a future v2 gets its own package with its own DTOs, sharing the services.
package orders

import "github.com/basalam/go-service-template/internal/services"

// CreateOrderRequest is the POST /v1/orders body.
type CreateOrderRequest struct {
	Items []CreateOrderItemRequest `json:"items" validate:"required,min=1,dive"`
}

// CreateOrderItemRequest is one requested line item.
type CreateOrderItemRequest struct {
	Title string `json:"title" validate:"required,max=200"`
	Price int64  `json:"price" validate:"required,min=1"`
}

// ToInput maps the validated request to the service input.
func (r CreateOrderRequest) ToInput() services.CreateOrderInput {
	in := services.CreateOrderInput{Items: make([]services.CreateOrderItemInput, len(r.Items))}
	for i, item := range r.Items {
		in.Items[i] = services.CreateOrderItemInput{Title: item.Title, Price: item.Price}
	}
	return in
}

// ListOrdersRequest binds GET /v1/orders query parameters.
type ListOrdersRequest struct {
	Cursor string `query:"cursor"`
	Limit  int    `query:"limit" validate:"omitempty,min=1,max=100"`
}
