
package main

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
)

const testDBURL = "postgres://aosilva:9625245@localhost:5432/bdtestmockito?sslmode=disable"

// setupTestDB se conecta a la BD de prueba.
func setupTestDB(t *testing.T) *bun.DB {
	pgconn := pgdriver.NewConnector(pgdriver.WithDSN(testDBURL))
	db := bun.NewDB(sql.OpenDB(pgconn), pgdialect.New())

	// Ping para verificar la conexión
	err := db.Ping()
	require.NoError(t, err, "No se pudo conectar a la base de datos de prueba")

	return db
}

// cleanupTestDB limpia las tablas de la BD después de las pruebas.
func cleanupTestDB(t *testing.T, db *bun.DB) {
	_, err := db.NewTruncateTable().Model((*Product)(nil)).Exec(context.Background())
	require.NoError(t, err, "Fallo al limpiar la tabla products")
}

// createProductForTest es una función helper para crear un producto de prueba directamente en la BD.
func createProductForTest(t *testing.T, db *bun.DB, name, description string, price float64, stock int) *Product {
	product := &Product{
		Name:        name,
		Description: description,
		Price:       price,
		Stock:       stock,
		CreatedAt:   time.Now().Format(time.RFC3339Nano),
		UpdatedAt:   time.Now().Format(time.RFC3339Nano),
	}

	_, err := db.NewInsert().Model(product).Exec(context.Background())
	require.NoError(t, err)
	return product
}

func TestCreateProduct(t *testing.T) {
	// --- Setup ---
	db := setupTestDB(t)
	defer db.Close()
	defer cleanupTestDB(t, db)

	service := NewProductService(db)
	ctx := context.Background()

	// --- Test ---
	product := &Product{
		Name:        "Test Product",
		Description: "A product for testing",
		Price:       99.99,
		Stock:       10,
	}

	createdProduct, err := service.CreateProduct(ctx, product)

	// --- Assertions ---
	require.NoError(t, err)
	require.NotNil(t, createdProduct)
	require.NotEmpty(t, createdProduct.ID)
	require.Equal(t, "Test Product", createdProduct.Name)

	// Verificar directamente en la base de datos
	var productInDB Product
	err = db.NewSelect().Model(&productInDB).Where("id = ?", createdProduct.ID).Scan(ctx)
	require.NoError(t, err)
	require.Equal(t, "Test Product", productInDB.Name)
}

func TestGetProductByID(t *testing.T) {
	// --- Setup ---
	db := setupTestDB(t)
	defer db.Close()
	defer cleanupTestDB(t, db)

	createdProduct := createProductForTest(t, db, "Get Product", "Testing Get", 50.00, 5)

	service := NewProductService(db)
	ctx := context.Background()

	// --- Test ---
	foundProduct, err := service.GetProductByID(ctx, createdProduct.ID)

	// --- Assertions ---
	require.NoError(t, err)
	require.NotNil(t, foundProduct)
	require.Equal(t, createdProduct.ID, foundProduct.ID)
	require.Equal(t, "Get Product", foundProduct.Name)
}

func TestUpdateProduct(t *testing.T) {
	// --- Setup ---
	db := setupTestDB(t)
	defer db.Close()
	defer cleanupTestDB(t, db)

	createdProduct := createProductForTest(t, db, "Update Product", "Testing Update", 120.50, 25)

	service := NewProductService(db)
	ctx := context.Background()

	// --- Test ---
	updateData := &Product{
		ID:   createdProduct.ID,
		Name: "Updated Product Name",
	}
	updatedProduct, err := service.UpdateProduct(ctx, updateData)

	// --- Assertions ---
	require.NoError(t, err)
	require.NotNil(t, updatedProduct)
	require.Equal(t, "Updated Product Name", updatedProduct.Name)
	require.Equal(t, createdProduct.Description, updatedProduct.Description) // Description should not change

	// Verificar directamente en la base de datos
	var productInDB Product
	err = db.NewSelect().Model(&productInDB).Where("id = ?", createdProduct.ID).Scan(ctx)
	require.NoError(t, err)
	require.Equal(t, "Updated Product Name", productInDB.Name)
}

func TestDeleteProduct(t *testing.T) {
	// --- Setup ---
	db := setupTestDB(t)
	defer db.Close()
	defer cleanupTestDB(t, db)

	createdProduct := createProductForTest(t, db, "Delete Product", "Testing Delete", 10.00, 1)

	service := NewProductService(db)
	ctx := context.Background()

	// --- Test ---
	err := service.DeleteProduct(ctx, createdProduct.ID)

	// --- Assertions ---
	require.NoError(t, err)

	// Verificar directamente en la base de datos
	var productInDB Product
	err = db.NewSelect().Model(&productInDB).Where("id = ?", createdProduct.ID).Scan(ctx)
	require.Error(t, err)
	require.Equal(t, sql.ErrNoRows, err)
}

func TestListProducts(t *testing.T) {
	// --- Setup ---
	db := setupTestDB(t)
	defer db.Close()
	defer cleanupTestDB(t, db)

	createProductForTest(t, db, "P1", "D1", 1.0, 1)
	createProductForTest(t, db, "P2", "D2", 2.0, 2)

	service := NewProductService(db)
	ctx := context.Background()

	// --- Test ---
	products, err := service.ListProducts(ctx, 10, 0)

	// --- Assertions ---
	require.NoError(t, err)
	require.Len(t, products, 2)
}

func TestSearchProducts(t *testing.T) {
	// --- Setup ---
	db := setupTestDB(t)
	defer db.Close()
	defer cleanupTestDB(t, db)

	createProductForTest(t, db, "Apple iPhone", "A smartphone", 999.99, 10)
	createProductForTest(t, db, "Samsung Galaxy", "Another smartphone", 899.99, 15)
	createProductForTest(t, db, "Google Pixel", "Yet another smartphone", 799.99, 20)


	service := NewProductService(db)
	ctx := context.Background()

	// --- Test ---
	products, err := service.SearchProducts(ctx, "phone", 10, 0)

	// --- Assertions ---
	require.NoError(t, err)
	require.Len(t, products, 3)
}

func TestUpdateProductStock(t *testing.T) {
	// --- Setup ---
	db := setupTestDB(t)
	defer db.Close()
	defer cleanupTestDB(t, db)

	createdProduct := createProductForTest(t, db, "Stock Product", "Testing Stock Update", 15.00, 100)

	service := NewProductService(db)
	ctx := context.Background()

	// --- Test ---
	updatedProduct, err := service.UpdateProductStock(ctx, createdProduct.ID, 50)

	// --- Assertions ---
	require.NoError(t, err)
	require.NotNil(t, updatedProduct)
	require.Equal(t, 50, updatedProduct.Stock)

	// Verificar directamente en la base de datos
	var productInDB Product
	err = db.NewSelect().Model(&productInDB).Where("id = ?", createdProduct.ID).Scan(ctx)
	require.NoError(t, err)
	require.Equal(t, 50, productInDB.Stock)
}
