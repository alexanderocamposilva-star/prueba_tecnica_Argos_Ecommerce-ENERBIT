package main

import (
	"context"
	"fmt"
	"time"

	"ecommerce/order-service/productclient"
	"ecommerce/order-service/userclient"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

// OrderServiceImpl es la implementación de OrderService
type OrderServiceImpl struct {
	DB          *bun.DB
	UserService    userclient.UserClient
	ProductService productclient.ProductClient
}

// NewOrderService crea una nueva instancia de OrderServiceImpl
func NewOrderService(db *bun.DB, userService userclient.UserClient, productService productclient.ProductClient) *OrderServiceImpl {
	return &OrderServiceImpl{
		DB:          db,
		UserService:    userService,
		ProductService: productService,
	}
}

// CreateOrder implementa la creación de un nuevo pedido
func (s *OrderServiceImpl) CreateOrder(ctx context.Context, order *Order) (*Order, error) {
	// 1. Validar usuario con User Service
	userValidationResp, err := s.UserService.ValidateUser(ctx, order.UserID)
	if err != nil || !userValidationResp.GetValid() {
		return nil, fmt.Errorf("usuario inválido o no encontrado: %w", err)
	}

	order.ID = uuid.New().String()
	order.Status = "pending"
	order.CreatedAt = time.Now()
	order.UpdatedAt = time.Now()

	var total float64
	// 2. Validar productos y stock con Product Service
	for _, item := range order.Items {
		product, err := s.ProductService.GetProductByID(ctx, item.ProductID)
		if err != nil {
			return nil, fmt.Errorf("producto %s no encontrado: %w", item.ProductID, err)
		}
		if product.Stock < item.Quantity {
			return nil, fmt.Errorf("stock insuficiente para el producto %s. Disponible: %d, Solicitado: %d", item.ProductID, product.Stock, item.Quantity)
		}

		item.ID = uuid.New().String()
		item.OrderID = order.ID
		item.Price = product.Price // Usar el precio actual del producto
		item.CreatedAt = time.Now()
		item.UpdatedAt = time.Now()

		total += item.Price * float64(item.Quantity)

		// 3. Actualizar stock en Product Service
		_, err = s.ProductService.UpdateProductStock(ctx, item.ProductID, product.Stock-item.Quantity)
		if err != nil {
			return nil, fmt.Errorf("error al actualizar stock para producto %s: %w", item.ProductID, err)
		}
	}

	order.Total = total

	// 4. Guardar orden y ítems en la DB
	_, err = s.DB.NewInsert().Model(order).Exec(ctx)
	if err != nil {
		return nil, fmt.Errorf("error al guardar orden: %w", err)
	}

	for _, item := range order.Items {
		_, err = s.DB.NewInsert().Model(item).Exec(ctx)
		if err != nil {
			return nil, fmt.Errorf("error al guardar ítem de orden: %w", err)
		}
	}

	return order, nil
}

// GetOrderByID implementa la obtención de un pedido por ID
func (s *OrderServiceImpl) GetOrderByID(ctx context.Context, orderID string) (*Order, error) {
	order := new(Order)
	err := s.DB.NewSelect().Model(order).Where("id = ?", orderID).Relation("Items").Scan(ctx)
	if err != nil {
		return nil, fmt.Errorf("orden no encontrada: %w", err)
	}
	return order, nil
}

// GetOrdersByUserID implementa la obtención de pedidos por ID de usuario
func (s *OrderServiceImpl) GetOrdersByUserID(ctx context.Context, userID string) ([]Order, error) {
	var orders []Order
	err := s.DB.NewSelect().Model(&orders).Where("user_id = ?", userID).Relation("Items").Scan(ctx)
	if err != nil {
		return nil, fmt.Errorf("error al obtener órdenes por usuario: %w", err)
	}
	return orders, nil
}

// UpdateOrderStatus implementa la actualización del estado de un pedido
func (s *OrderServiceImpl) UpdateOrderStatus(ctx context.Context, orderID, status string) (*Order, error) {
	order := new(Order)
	err := s.DB.NewSelect().Model(order).Where("id = ?", orderID).Scan(ctx)
	if err != nil {
		return nil, fmt.Errorf("orden no encontrada para actualizar estado: %w", err)
	}

	order.Status = status
	order.UpdatedAt = time.Now()

	_, err = s.DB.NewUpdate().Model(order).Column("status", "updated_at").WherePK().Exec(ctx)
	if err != nil {
		return nil, fmt.Errorf("error al actualizar estado de la orden: %w", err)
	}
	return order, nil
}

// GetOrderItems implementa la obtención de ítems de un pedido
func (s *OrderServiceImpl) GetOrderItems(ctx context.Context, orderID string) ([]*OrderItem, error) {
	var items []*OrderItem
	err := s.DB.NewSelect().Model(&items).Where("order_id = ?", orderID).Scan(ctx)
	if err != nil {
		return nil, fmt.Errorf("error al obtener ítems de la orden: %w", err)
	}
	return items, nil
}
