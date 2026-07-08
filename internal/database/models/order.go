package models

import (
	"github.com/basalam/backbone-orm-go"
	"github.com/uptrace/bun"
)

// OrderStatus enumerates the order lifecycle.
type OrderStatus string

const (
	OrderStatusPending OrderStatus = "pending"
	OrderStatusPaid    OrderStatus = "paid"
	OrderStatusExpired OrderStatus = "expired"
)

// Order is the example root entity of the template's vertical slice.
type Order struct {
	bun.BaseModel `bun:"table:app.orders,alias:o"`
	orm.Base
	orm.SoftDeletes

	UserID int64        `bun:"user_id,notnull" json:"user_id"`
	Status OrderStatus  `bun:"status,notnull,default:'pending'" json:"status"`
	Amount int64        `bun:"amount,notnull,default:0" json:"amount"`
	Items  []*OrderItem `bun:"rel:has-many,join:id=order_id" json:"items"`
}
