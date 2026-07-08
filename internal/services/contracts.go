// Package services holds the business logic — one interface per domain in
// contracts.go (the mock seam for controller tests) and one implementation
// file per domain.
package services

import (
	"context"

	"github.com/basalam/backbone-orm-go"
	"github.com/basalam/go-service-template/internal/database/models"
)

// CreateOrderInput is the service-level input, built by the controller from
// the validated request.
type CreateOrderInput struct {
	Items []CreateOrderItemInput
}

// CreateOrderItemInput is one requested line item.
type CreateOrderItemInput struct {
	Title string
	Price int64
}

// OrderService is the orders use-case surface. Controllers depend on this
// interface, never on the implementation — tests inject a mock.
type OrderService interface {
	Create(ctx context.Context, userID int64, in CreateOrderInput) (*models.Order, error)
	Get(ctx context.Context, userID, orderID int64) (*models.Order, error)
	List(ctx context.Context, userID int64, cursor string, limit int) (orm.Page[*models.Order], error)
	ExpireStale(ctx context.Context) (int64, error)
}
