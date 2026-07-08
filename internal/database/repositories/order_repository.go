package repositories

import (
	"context"
	"time"

	"github.com/basalam/backbone-orm-go"
	"github.com/basalam/go-service-template/internal/database/models"
)

// OrderRepository embeds the generic backbone repository and adds
// order-specific queries. Everything inherited (Find, Get, Create,
// Paginate, ...) automatically respects soft deletes and RunInTx.
type OrderRepository struct {
	orm.Repository[*models.Order]
}

// NewOrderRepository binds the repository to the default database.
func NewOrderRepository(db *orm.DB) OrderRepository {
	return OrderRepository{orm.NewRepository[*models.Order](db, orm.Meta{
		DefaultRelations: []string{"Items"},
	})}
}

// FindUserOrder returns the order only when it belongs to the user —
// ownership enforced in the query, not in the controller.
func (r OrderRepository) FindUserOrder(ctx context.Context, userID, orderID int64) (*models.Order, error) {
	return r.First(ctx, r.Q(ctx).
		Where("?TableAlias.id = ?", orderID).
		Filter(orm.Filters{"user_id": userID}))
}

// PaginateUserOrders lists a user's orders newest-first with a keyset cursor.
func (r OrderRepository) PaginateUserOrders(ctx context.Context, userID int64, cursor string, limit int) (orm.Page[*models.Order], error) {
	return r.Paginate(ctx,
		r.Q(ctx).Filter(orm.Filters{"user_id": userID}),
		orm.Cursor{Sort: "created_at", Desc: true, Limit: limit, After: cursor})
}

// ExpirePendingOlderThan bulk-expires stale pending orders; used by the
// scheduler job and the sharded worker example.
func (r OrderRepository) ExpirePendingOlderThan(ctx context.Context, cutoff time.Time) (int64, error) {
	return r.UpdateWhere(ctx,
		orm.Filters{"status": string(models.OrderStatusPending), "created_at__lt": cutoff},
		map[string]any{"status": string(models.OrderStatusExpired)})
}
