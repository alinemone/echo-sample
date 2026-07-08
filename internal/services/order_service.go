package services

import (
	"context"
	"log/slog"
	"strconv"
	"time"

	errs "github.com/basalam/backbone-errors-go"
	kafka "github.com/basalam/backbone-kafka-go"
	"github.com/basalam/backbone-orm-go"
	"github.com/basalam/go-service-template/internal/database/models"
	"github.com/basalam/go-service-template/internal/database/repositories"
)

// staleAfter is how long a pending order may stay unpaid.
const staleAfter = 30 * time.Minute

// OrderCreatedEvent is the payload published to TopicOrderCreated.
type OrderCreatedEvent struct {
	OrderID int64 `json:"order_id"`
	UserID  int64 `json:"user_id"`
	Amount  int64 `json:"amount"`
}

type orderService struct {
	orders            repositories.OrderRepository
	items             repositories.OrderItemRepository
	producer          *kafka.Producer
	topicOrderCreated string
	log               *slog.Logger
}

// NewOrderService wires the orders use-cases.
func NewOrderService(
	orders repositories.OrderRepository,
	items repositories.OrderItemRepository,
	producer *kafka.Producer,
	topicOrderCreated string,
	log *slog.Logger,
) OrderService {
	return &orderService{orders: orders, items: items, producer: producer,
		topicOrderCreated: topicOrderCreated, log: log}
}

// Create books the order and its items atomically, then publishes the
// domain event AFTER the commit — a failed event never invalidates a
// committed order, and a rolled-back order never leaks an event.
func (s *orderService) Create(ctx context.Context, userID int64, in CreateOrderInput) (*models.Order, error) {
	var total int64
	for _, item := range in.Items {
		total += item.Price
	}
	if total <= 0 {
		return nil, errs.Validation("order:invalid_amount", "body", "items")
	}

	order := &models.Order{UserID: userID, Status: models.OrderStatusPending, Amount: total}
	err := orm.RunInTx(ctx, s.orders.DB(), func(ctx context.Context) error {
		if err := s.orders.Create(ctx, order); err != nil {
			return err
		}
		orderItems := make([]*models.OrderItem, len(in.Items))
		for i, item := range in.Items {
			orderItems[i] = &models.OrderItem{OrderID: order.ID, Title: item.Title, Price: item.Price}
		}
		return s.items.CreateMany(ctx, orderItems)
	})
	if err != nil {
		return nil, err
	}

	if err := s.producer.ProduceJSON(ctx, s.topicOrderCreated, strconv.FormatInt(order.ID, 10), OrderCreatedEvent{
		OrderID: order.ID, UserID: userID, Amount: total,
	}); err != nil {
		// Fire-and-forget semantics: the order is committed, the event loss
		// is logged (and can be replayed) — never fail the request here.
		s.log.Error("publishing order.created failed", "order_id", order.ID, "error", err)
	}

	return s.orders.Find(ctx, order.ID) // reload with Items relation
}

// Get returns the user's order or a translated 404.
func (s *orderService) Get(ctx context.Context, userID, orderID int64) (*models.Order, error) {
	order, err := s.orders.FindUserOrder(ctx, userID, orderID)
	if orm.IsNotFound(err) {
		return nil, errs.NotFound("order:not_found")
	}
	return order, err
}

// List pages the user's orders newest-first.
func (s *orderService) List(ctx context.Context, userID int64, cursor string, limit int) (orm.Page[*models.Order], error) {
	page, err := s.orders.PaginateUserOrders(ctx, userID, cursor, limit)
	if err == orm.ErrBadCursor {
		return page, errs.Validation("general:bad_cursor", "query", "cursor")
	}
	return page, err
}

// ExpireStale flips old pending orders to expired; called by the cron job.
func (s *orderService) ExpireStale(ctx context.Context) (int64, error) {
	return s.orders.ExpirePendingOlderThan(ctx, time.Now().Add(-staleAfter))
}
