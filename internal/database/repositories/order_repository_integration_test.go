package repositories

import (
	"context"
	"os"
	"testing"
	"time"

	orm "github.com/basalam/backbone-orm-go"
	"github.com/basalam/go-service-template/internal/database/models"
)

// Runs only against a live PostgreSQL with the migrations applied:
//
//	migrate -path internal/database/migrations -database "$DSN" up
//	ORM_TEST_DSN=$DSN go test ./internal/database/...
func testDB(t *testing.T) *orm.DB {
	t.Helper()
	dsn := os.Getenv("ORM_TEST_DSN")
	if dsn == "" {
		t.Skip("ORM_TEST_DSN not set; skipping repository integration tests")
	}
	db, err := orm.Open(context.Background(), orm.DefaultConn, orm.ConnConfig{DSN: dsn, MaxConns: 4})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestOrderRepositoryFlow(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	orders := NewOrderRepository(db)
	items := NewOrderItemRepository(db)

	order := &models.Order{UserID: 42, Status: models.OrderStatusPending, Amount: 350}
	err := orm.RunInTx(ctx, db, func(ctx context.Context) error {
		if err := orders.Create(ctx, order); err != nil {
			return err
		}
		return items.CreateMany(ctx, []*models.OrderItem{
			{OrderID: order.ID, Title: "شال", Price: 100},
			{OrderID: order.ID, Title: "عسل", Price: 250},
		})
	})
	if err != nil {
		t.Fatalf("create flow: %v", err)
	}
	t.Cleanup(func() {
		_, _ = items.DeleteWhere(ctx, orm.Filters{"order_id": order.ID})
		_ = orders.ForceDelete(ctx, order)
	})

	// Ownership: the owner sees it (with Items via DefaultRelations),
	// another user gets ErrNotFound.
	got, err := orders.FindUserOrder(ctx, 42, order.ID)
	if err != nil {
		t.Fatalf("FindUserOrder: %v", err)
	}
	if len(got.Items) != 2 {
		t.Errorf("default Items relation not loaded: %+v", got.Items)
	}
	if _, err := orders.FindUserOrder(ctx, 99, order.ID); !orm.IsNotFound(err) {
		t.Errorf("foreign user must get not-found, got %v", err)
	}

	// Cursor pagination over the user's orders.
	page, err := orders.PaginateUserOrders(ctx, 42, "", 10)
	if err != nil || len(page.Items) == 0 {
		t.Fatalf("PaginateUserOrders: %d items, %v", len(page.Items), err)
	}

	// Expiry: the fresh order survives, an old one flips to expired.
	old := &models.Order{UserID: 42, Status: models.OrderStatusPending,
		Base: orm.Base{CreatedAt: time.Now().Add(-2 * time.Hour)}}
	if err := orders.Create(ctx, old); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = orders.ForceDelete(ctx, old) })

	n, err := orders.ExpirePendingOlderThan(ctx, time.Now().Add(-time.Hour))
	if err != nil || n == 0 {
		t.Fatalf("ExpirePendingOlderThan: n=%d err=%v", n, err)
	}
	fresh, _ := orders.Find(ctx, order.ID)
	if fresh.Status != models.OrderStatusPending {
		t.Errorf("fresh order must stay pending, got %s", fresh.Status)
	}
	expired, _ := orders.Find(ctx, old.ID)
	if expired.Status != models.OrderStatusExpired {
		t.Errorf("old order must be expired, got %s", expired.Status)
	}
}
