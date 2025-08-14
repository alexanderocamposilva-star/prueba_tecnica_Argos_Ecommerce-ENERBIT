package main

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// OrderService define la interfaz para la lógica de negocio de órdenes
type OrderService interface {
	CreateOrder(ctx context.Context, order *Order) (*Order, error)
	GetOrderByID(ctx context.Context, orderID string) (*Order, error)
	GetOrdersByUserID(ctx context.Context, userID string) ([]Order, error)
	UpdateOrderStatus(ctx context.Context, orderID, status string) (*Order, error)
	GetOrderItems(ctx context.Context, orderID string) ([]*OrderItem, error)
}

// OrderHandler maneja las solicitudes HTTP para órdenes
type OrderHandler struct {
	Service OrderService
}

// CreateOrder maneja la creación de un nuevo pedido
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req Order
	if err := c.ShouldBindJSON(&req); err != nil {
		logrus.Errorf("Error al parsear JSON en CreateOrder: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Solicitud inválida"})
		return
	}

	order, err := h.Service.CreateOrder(c.Request.Context(), &req)
	if err != nil {
		logrus.Errorf("Error al crear pedido: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al crear pedido"})
		return
	}

	c.JSON(http.StatusCreated, order)
}

// GetOrderByID maneja la obtención de un pedido por ID
func (h *OrderHandler) GetOrderByID(c *gin.Context) {
	orderID := c.Param("id")
	order, err := h.Service.GetOrderByID(c.Request.Context(), orderID)
	if err != nil {
		logrus.Errorf("Error al obtener pedido por ID %s: %v", orderID, err)
		c.JSON(http.StatusNotFound, gin.H{"error": "Pedido no encontrado"})
		return
	}

	c.JSON(http.StatusOK, order)
}

// GetOrdersByUserID maneja la obtención de pedidos por ID de usuario
func (h *OrderHandler) GetOrdersByUserID(c *gin.Context) {
	userID := c.Param("user_id")
	orders, err := h.Service.GetOrdersByUserID(c.Request.Context(), userID)
	if err != nil {
		logrus.Errorf("Error al obtener pedidos por User ID %s: %v", userID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener pedidos"})
		return
	}

	c.JSON(http.StatusOK, orders)
}

// UpdateOrderStatus maneja la actualización del estado de un pedido
func (h *OrderHandler) UpdateOrderStatus(c *gin.Context) {
	orderID := c.Param("id")
	var req struct {
		Status string `json:"status"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		logrus.Errorf("Error al parsear JSON en UpdateOrderStatus: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Solicitud inválida"})
		return
	}

	order, err := h.Service.UpdateOrderStatus(c.Request.Context(), orderID, req.Status)
	if err != nil {
		logrus.Errorf("Error al actualizar estado del pedido %s: %v", orderID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar estado"})
		return
	}

	c.JSON(http.StatusOK, order)
}

// GetOrderItems maneja la obtención de ítems de un pedido
func (h *OrderHandler) GetOrderItems(c *gin.Context) {
	orderID := c.Param("id")
	items, err := h.Service.GetOrderItems(c.Request.Context(), orderID)
	if err != nil {
		logrus.Errorf("Error al obtener ítems del pedido %s: %v", orderID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener ítems del pedido"})
		return
	}

	c.JSON(http.StatusOK, items)
}
