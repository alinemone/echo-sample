package orders

import (
	"time"

	"github.com/basalam/go-service-template/internal/database/models"
)

// OrderResource is the wire representation of an order — decoupled from the
// database model so schema changes never leak into the API accidentally.
type OrderResource struct {
	ID        int64               `json:"id"`
	Status    string              `json:"status"`
	Amount    int64               `json:"amount"`
	CreatedAt time.Time           `json:"created_at"`
	Items     []OrderItemResource `json:"items"`
}

// OrderItemResource is one order line on the wire.
type OrderItemResource struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Price int64  `json:"price"`
}

// ResourceFromModel maps a model to its resource.
func ResourceFromModel(o *models.Order) OrderResource {
	items := make([]OrderItemResource, len(o.Items))
	for i, item := range o.Items {
		items[i] = OrderItemResource{ID: item.ID, Title: item.Title, Price: item.Price}
	}
	return OrderResource{
		ID:        o.ID,
		Status:    string(o.Status),
		Amount:    o.Amount,
		CreatedAt: o.CreatedAt,
		Items:     items,
	}
}

// ResourcesFromModels maps a slice of models.
func ResourcesFromModels(orders []*models.Order) []OrderResource {
	out := make([]OrderResource, len(orders))
	for i, o := range orders {
		out[i] = ResourceFromModel(o)
	}
	return out
}
