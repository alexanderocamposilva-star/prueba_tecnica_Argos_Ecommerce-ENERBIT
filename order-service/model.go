package main

import (
	"time"

	"github.com/uptrace/bun"
)

// Order representa el modelo de orden en la base de datos
type Order struct {
	bun.BaseModel `bun:"table:orders"`

	ID        string    `bun:"id,pk,type:uuid,default:uuid_generate_v4()"`
	UserID    string    `bun:"user_id,notnull" json:"user_id"`
	Status    string    `bun:"status,notnull,default:'pending'"`
	Total     float64   `bun:"total,notnull"`
	CreatedAt time.Time `bun:"created_at,notnull,default:current_timestamp"`
	UpdatedAt time.Time `bun:"updated_at,notnull,default:current_timestamp"`

	Items []*OrderItem `bun:"rel:has-many,join:id=order_id"` // Relación con OrderItems
}

// OrderItem representa el modelo de ítem de orden en la base de datos
type OrderItem struct {
	bun.BaseModel `bun:"table:order_items"`

	ID        string    `bun:"id,pk,type:uuid,default:uuid_generate_v4()"`
	OrderID   string    `bun:"order_id,notnull"`
	ProductID string    `bun:"product_id,notnull" json:"product_id"`
	Quantity  int       `bun:"quantity,notnull"`
	Price     float64   `bun:"price,notnull"`
	CreatedAt time.Time `bun:"created_at,notnull,default:current_timestamp"`
	UpdatedAt time.Time `bun:"updated_at,notnull,default:current_timestamp"`

	Order *Order `bun:"rel:belongs-to,join:order_id=id"` // Relación con Order
}
