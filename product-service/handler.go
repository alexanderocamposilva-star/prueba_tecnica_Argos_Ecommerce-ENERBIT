package main

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

// @title Product Service API
// @version 1.0
// @description This is the API documentation for the Product Service.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /

// ProductService define la interfaz para la lógica de negocio de productos
type ProductService interface {
	CreateProduct(ctx context.Context, product *Product) (*Product, error)
	GetProductByID(ctx context.Context, id string) (*Product, error)
	UpdateProduct(ctx context.Context, product *Product) (*Product, error)
	DeleteProduct(ctx context.Context, id string) error
	ListProducts(ctx context.Context, limit, offset int) ([]Product, error)
	SearchProducts(ctx context.Context, query string, limit, offset int) ([]Product, error)
	UpdateProductStock(ctx context.Context, id string, quantity int) (*Product, error)
}

// ProductHandler maneja las solicitudes HTTP para productos
type ProductHandler struct {
	Service ProductService
}

// CreateProduct godoc
// @Summary Create a new product
// @Description create a new product in the system
// @Tags products
// @Accept json
// @Produce json
// @Param product body Product true "Product object to be created"
// @Success 201 {object} Product
// @Failure 400 {object} map[string]string "Invalid request payload"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /products [post]
func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var req Product
	if err := c.ShouldBindJSON(&req); err != nil {
		logrus.Errorf("Error al parsear JSON en CreateProduct: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Solicitud inválida"})
		return
	}

	// Generar UUID si no se proporciona (aunque la DB lo hace, es buena práctica aquí también)
	if req.ID == "" {
		req.ID = uuid.New().String()
	}

	product, err := h.Service.CreateProduct(c.Request.Context(), &req)
	if err != nil {
		logrus.Errorf("Error al crear producto: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al crear producto"})
		return
	}

	c.JSON(http.StatusCreated, product)
}

// GetProductByID godoc
// @Summary Get a product by ID
// @Description get product details by its ID
// @Tags products
// @Accept json
// @Produce json
// @Param id path string true "Product ID"
// @Success 200 {object} Product
// @Failure 404 {object} map[string]string "Product not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /products/{id} [get]
func (h *ProductHandler) GetProductByID(c *gin.Context) {
	id := c.Param("id")
	product, err := h.Service.GetProductByID(c.Request.Context(), id)
	if err != nil {
		logrus.Errorf("Error al obtener producto por ID %s: %v", id, err)
		c.JSON(http.StatusNotFound, gin.H{"error": "Producto no encontrado"})
		return
	}

	c.JSON(http.StatusOK, product)
}

// UpdateProduct godoc
// @Summary Update an existing product
// @Description update product details by ID
// @Tags products
// @Accept json
// @Produce json
// @Param id path string true "Product ID"
// @Param product body Product true "Product object with updated fields"
// @Success 200 {object} Product
// @Failure 400 {object} map[string]string "Invalid request payload"
// @Failure 404 {object} map[string]string "Product not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /products/{id} [put]
func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	id := c.Param("id")
	var req Product
	if err := c.ShouldBindJSON(&req); err != nil {
		logrus.Errorf("Error al parsear JSON en UpdateProduct: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Solicitud inválida"})
		return
	}

	req.ID = id // Asegurarse de que el ID de la URL se use

	product, err := h.Service.UpdateProduct(c.Request.Context(), &req)
	if err != nil {
		logrus.Errorf("Error al actualizar producto %s: %v", id, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar producto"})
		return
	}

	c.JSON(http.StatusOK, product)
}

// DeleteProduct godoc
// @Summary Delete a product
// @Description delete a product by ID
// @Tags products
// @Accept json
// @Produce json
// @Param id path string true "Product ID"
// @Success 204 "No Content"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /products/{id} [delete]
func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	id := c.Param("id")

	err := h.Service.DeleteProduct(c.Request.Context(), id)
	if err != nil {
		logrus.Errorf("Error al eliminar producto %s: %v", id, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al eliminar producto"})
		return
	}

	c.JSON(http.StatusNoContent, nil) // 204 No Content
}

// ListProducts godoc
// @Summary List all products
// @Description get a list of all products with pagination
// @Tags products
// @Accept json
// @Produce json
// @Param limit query int false "Limit the number of results (default 10)"
// @Param offset query int false "Offset for pagination (default 0)"
// @Success 200 {array} Product
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /products [get]
func (h *ProductHandler) ListProducts(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "10")
	offsetStr := c.DefaultQuery("offset", "0")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}
	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	products, err := h.Service.ListProducts(c.Request.Context(), limit, offset)
	if err != nil {
		logrus.Errorf("Error al listar productos: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al listar productos"})
		return
	}

	c.JSON(http.StatusOK, products)
}

// SearchProducts godoc
// @Summary Search products
// @Description search products by name or description
// @Tags products
// @Accept json
// @Produce json
// @Param q query string true "Search query string"
// @Param limit query int false "Limit the number of results (default 10)"
// @Param offset query int false "Offset for pagination (default 0)"
// @Success 200 {array} Product
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /products/search [get]
func (h *ProductHandler) SearchProducts(c *gin.Context) {
	query := c.Query("q")
	limitStr := c.DefaultQuery("limit", "10")
	offsetStr := c.DefaultQuery("offset", "0")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}
	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	products, err := h.Service.SearchProducts(c.Request.Context(), query, limit, offset)
	if err != nil {
		logrus.Errorf("Error al buscar productos: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al buscar productos"})
		return
	}

	c.JSON(http.StatusOK, products)
}

// UpdateProductStock godoc
// @Summary Update product stock
// @Description update the stock quantity of a product by ID
// @Tags products
// @Accept json
// @Produce json
// @Param id path string true "Product ID"
// @Param quantity body object{quantity:int} true "New stock quantity"
// @Success 200 {object} Product
// @Failure 400 {object} map[string]string "Invalid request payload"
// @Failure 404 {object} map[string]string "Product not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /products/{id}/stock [put]
func (h *ProductHandler) UpdateProductStock(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Quantity int `json:"quantity"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		logrus.Errorf("Error al parsear JSON en UpdateProductStock: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Solicitud inválida"})
		return
	}

	product, err := h.Service.UpdateProductStock(c.Request.Context(), id, req.Quantity)
	if err != nil {
		logrus.Errorf("Error al actualizar stock para producto %s: %v", id, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar stock"})
		return
	}

	c.JSON(http.StatusOK, product)
}
