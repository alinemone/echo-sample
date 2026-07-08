package repositories

import (
	"github.com/basalam/backbone-orm-go"
	"github.com/basalam/go-service-template/internal/database/models"
)

// OrderItemRepository is the plain generic repository for order items.
type OrderItemRepository struct {
	orm.Repository[*models.OrderItem]
}

// NewOrderItemRepository binds the repository to the default database.
func NewOrderItemRepository(db *orm.DB) OrderItemRepository {
	return OrderItemRepository{orm.NewRepository[*models.OrderItem](db, orm.Meta{})}
}
