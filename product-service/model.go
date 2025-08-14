package main

import (
	"github.com/uptrace/bun"
)

// Product representa el modelo de producto en la base de datos
type Product struct {
	bun.BaseModel `bun:"table:products"`

	ID          string    `bun:"id,pk,type:uuid,default:uuid_generate_v4()"`
	Name        string    `bun:"name,notnull,omitzero"`
	Description string    `bun:"description,omitzero"`
	Price       float64   `bun:"price,notnull,omitzero"`
	Stock       int       `bun:"stock,notnull,omitzero"`
	CreatedAt   string `bun:"created_at,notnull,omitzero"`
	UpdatedAt   string `bun:"updated_at,notnull,omitzero"`
}
