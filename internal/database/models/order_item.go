package models

import (
	"github.com/basalam/backbone-orm-go"
	"github.com/uptrace/bun"
)

// OrderItem is one line of an Order.
type OrderItem struct {
	bun.BaseModel `bun:"table:app.order_items,alias:oi"`
	orm.Base

	OrderID int64  `bun:"order_id,notnull" json:"order_id"`
	Title   string `bun:"title,notnull" json:"title"`
	Price   int64  `bun:"price,notnull,default:0" json:"price"`
}
