package productclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/sirupsen/logrus"
)

// Product representa la estructura de un producto para el cliente HTTP
type Product struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	Stock       int       `json:"stock"`
	CreatedAt   string `json:"created_at"` // Usamos string para manejar el formato de fecha
	UpdatedAt   string `json:"updated_at"` // Usamos string para manejar el formato de fecha
}

// ProductClient define la interfaz para interactuar con el Product Service
type ProductClient interface {
	GetProductByID(ctx context.Context, productID string) (*Product, error)
	UpdateProductStock(ctx context.Context, productID string, quantity int) (*Product, error)
}

// productClientImpl es la implementación concreta de ProductClient
type productClientImpl struct {
	baseURL    string
	httpClient *http.Client
}

// NewProductClient crea una nueva instancia de ProductClient
func NewProductClient(baseURL string) ProductClient {
	return &productClientImpl{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

// GetProductByID obtiene un producto por su ID desde el Product Service
func (c *productClientImpl) GetProductByID(ctx context.Context, productID string) (*Product, error) {
	url := fmt.Sprintf("%s/products/%s", c.baseURL, productID)
	logrus.Debugf("Enviando solicitud GET Product para productID: %s a URL: %s", productID, url)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("error al crear solicitud GET Product: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error al realizar solicitud GET Product: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error al leer cuerpo de respuesta GET Product: %w", err)
	}

	logrus.Debugf("Respuesta GET Product Service (Status: %d): %s", resp.StatusCode, string(bodyBytes))

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Product Service devolvió estado %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var product Product
	if err := json.NewDecoder(bytes.NewReader(bodyBytes)).Decode(&product); err != nil {
		return nil, fmt.Errorf("error al decodificar respuesta GET Product: %w", err)
	}

	logrus.Infof("Producto obtenido del Product Service: %s", product.ID)
	return &product, nil
}

// UpdateProductStock actualiza el stock de un producto en el Product Service
func (c *productClientImpl) UpdateProductStock(ctx context.Context, productID string, quantity int) (*Product, error) {
	url := fmt.Sprintf("%s/products/%s/stock", c.baseURL, productID)

	requestBody := map[string]int{"quantity": quantity}
	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("error al codificar JSON para UpdateProductStock: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("error al crear solicitud PUT Product Stock: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error al realizar solicitud PUT Product Stock: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Product Service devolvió estado %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var product Product
	if err := json.NewDecoder(resp.Body).Decode(&product); err != nil {
		return nil, fmt.Errorf("error al decodificar respuesta UpdateProductStock: %w", err)
	}

	logrus.Infof("Stock de producto actualizado en Product Service: %s", product.ID)
	return &product, nil
}
