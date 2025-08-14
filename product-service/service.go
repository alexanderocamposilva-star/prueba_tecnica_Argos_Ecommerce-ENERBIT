package main

import (
	"context"
	"fmt"
	"time"

	"github.com/uptrace/bun"
)

// ProductServiceImpl es la implementación de ProductService
type ProductServiceImpl struct {
	DB *bun.DB
}

// NewProductService crea una nueva instancia de ProductServiceImpl
func NewProductService(db *bun.DB) *ProductServiceImpl {
	return &ProductServiceImpl{DB: db}
}

// CreateProduct implementa la creación de un producto
func (s *ProductServiceImpl) CreateProduct(ctx context.Context, product *Product) (*Product, error) {
	product.CreatedAt = time.Now().Format(time.RFC3339Nano)
	product.UpdatedAt = time.Now().Format(time.RFC3339Nano)

	_, err := s.DB.NewInsert().Model(product).Exec(ctx)
	if err != nil {
		return nil, fmt.Errorf("error al crear producto: %w", err)
	}
	return product, nil
}

// GetProductByID implementa la obtención de un producto por ID
func (s *ProductServiceImpl) GetProductByID(ctx context.Context, id string) (*Product, error) {
	product := new(Product)
	if err := s.DB.NewSelect().Model(product).Where("id = ?", id).Scan(ctx); err != nil {
		return nil, fmt.Errorf("producto no encontrado: %w", err)
	}
	return product, nil
}

// UpdateProduct implementa la actualización de un producto
func (s *ProductServiceImpl) UpdateProduct(ctx context.Context, product *Product) (*Product, error) {
	// Fetch existing product
	existingProduct := new(Product)
	err := s.DB.NewSelect().Model(existingProduct).Where("id = ?", product.ID).Scan(ctx)
	if err != nil {
		return nil, fmt.Errorf("producto no encontrado para actualizar: %w", err)
	}

	// Apply updates from 'product' (request body) to 'existingProduct'
	// Only update fields that are provided in the request (non-zero values)
	if product.Name != "" {
		existingProduct.Name = product.Name
	}
	if product.Description != "" {
		existingProduct.Description = product.Description
	}
	if product.Price != 0 { // Assuming 0 is not a valid price
		existingProduct.Price = product.Price
	}
	if product.Stock != 0 { // Assuming 0 is not a valid stock
		existingProduct.Stock = product.Stock
	}

	existingProduct.UpdatedAt = time.Now().Format(time.RFC3339Nano) // Always update UpdatedAt

	// Update only the explicitly changed fields
	_, err = s.DB.NewUpdate().Model(existingProduct).
		Column("name", "description", "price", "stock", "updated_at"). // Explicitly list columns
		WherePK().
		Exec(ctx)
	if err != nil {
		return nil, fmt.Errorf("error al actualizar producto: %w", err)
	}

	return existingProduct, nil
}

// DeleteProduct implementa la eliminación de un producto
func (s *ProductServiceImpl) DeleteProduct(ctx context.Context, id string) error {
	_, err := s.DB.NewDelete().Model((*Product)(nil)).Where("id = ?", id).Exec(ctx)
	if err != nil {
		return fmt.Errorf("error al eliminar producto: %w", err)
	}
	return nil
}

// ListProducts implementa la obtención de una lista de productos con paginación
func (s *ProductServiceImpl) ListProducts(ctx context.Context, limit, offset int) ([]Product, error) {
	var products []Product
	if err := s.DB.NewSelect().Model(&products).Limit(limit).Offset(offset).Scan(ctx); err != nil {
		return nil, fmt.Errorf("error al listar productos: %w", err)
	}
	return products, nil
}

// SearchProducts implementa la búsqueda de productos
func (s *ProductServiceImpl) SearchProducts(ctx context.Context, query string, limit, offset int) ([]Product, error) {
	var products []Product
	if err := s.DB.NewSelect().Model(&products).Where("name ILIKE ? OR description ILIKE ?", "%"+query+"%", "%"+query+"%").Limit(limit).Offset(offset).Scan(ctx); err != nil {
		return nil, fmt.Errorf("error al buscar productos: %w", err)
	}
	return products, nil
}

// UpdateProductStock implementa la actualización del stock de un producto
func (s *ProductServiceImpl) UpdateProductStock(ctx context.Context, id string, quantity int) (*Product, error) {
	product := new(Product)
	if err := s.DB.NewSelect().Model(product).Where("id = ?", id).Scan(ctx); err != nil {
		return nil, fmt.Errorf("producto no encontrado: %w", err)
	}

	product.Stock = quantity
	product.UpdatedAt = time.Now().Format(time.RFC3339Nano)

	_, err := s.DB.NewUpdate().Model(product).WherePK().Exec(ctx)
	if err != nil {
		return nil, fmt.Errorf("error al actualizar stock: %w", err)
	}
	return product, nil
}
