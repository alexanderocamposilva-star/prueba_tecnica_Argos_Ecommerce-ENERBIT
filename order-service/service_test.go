package main

import (
	"context"
	"database/sql"
	productclient "ecommerce/order-service/productclient"
	"ecommerce/order-service/proto"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
)

const testDBURL = "postgres://aosilva:9625245@localhost:5432/bdtestmockito?sslmode=disable"

// --- Mocks ---

type MockUserClient struct {
	mock.Mock
}

func (m *MockUserClient) ValidateUser(ctx context.Context, userID string) (*proto.ValidateUserResponse, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).(*proto.ValidateUserResponse), args.Error(1)
}

func (m *MockUserClient) GetUser(ctx context.Context, userID string) (*proto.User, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).(*proto.User), args.Error(1)
}

func (m *MockUserClient) AuthenticateUser(ctx context.Context, email, password string) (*proto.AuthResponse, error) {
	args := m.Called(ctx, email, password)
	return args.Get(0).(*proto.AuthResponse), args.Error(1)
}

func (m *MockUserClient) Close() error {
	args := m.Called()
	return args.Error(0)
}

type MockProductClient struct {
	mock.Mock
}

func (m *MockProductClient) GetProductByID(ctx context.Context, productID string) (*productclient.Product, error) {
	args := m.Called(ctx, productID)
	return args.Get(0).(*productclient.Product), args.Error(1)
}

func (m *MockProductClient) UpdateProductStock(ctx context.Context, productID string, quantity int) (*productclient.Product, error) {
	args := m.Called(ctx, productID, quantity)
	return args.Get(0).(*productclient.Product), args.Error(1)
}

// --- Test Setup ---

func setupTestDB(t *testing.T) *bun.DB {
	pgconn := pgdriver.NewConnector(pgdriver.WithDSN(testDBURL))
	db := bun.NewDB(sql.OpenDB(pgconn), pgdialect.New())
	err := db.Ping()
	require.NoError(t, err)
	return db
}

func cleanupTestDB(t *testing.T, db *bun.DB) {
	_, err := db.NewTruncateTable().Model((*OrderItem)(nil)).Cascade().Exec(context.Background())
	require.NoError(t, err)
	_, err = db.NewTruncateTable().Model((*Order)(nil)).Cascade().Exec(context.Background())
	require.NoError(t, err)
}

// --- Tests ---

func TestCreateOrder(t *testing.T) {
	// --- Setup ---
	db := setupTestDB(t)
	defer db.Close()
	defer cleanupTestDB(t, db)

	mockUserClient := new(MockUserClient)
	mockProductClient := new(MockProductClient)

	service := NewOrderService(db, mockUserClient, mockProductClient)
	ctx := context.Background()

	userID := uuid.New().String()
	productID := uuid.New().String()

	// --- Mocks Setup ---
	mockUserClient.On("ValidateUser", ctx, userID).Return(&proto.ValidateUserResponse{Valid: true}, nil)
	mockProductClient.On("GetProductByID", ctx, productID).Return(&productclient.Product{ID: productID, Name: "Test Product", Price: 10.00, Stock: 20}, nil)
	mockProductClient.On("UpdateProductStock", ctx, productID, 18).Return(&productclient.Product{}, nil)

	// --- Test ---
	order := &Order{
		UserID: userID,
		Items: []*OrderItem{
			{
				ProductID: productID,
				Quantity:  2,
			},
		},
	}

	createdOrder, err := service.CreateOrder(ctx, order)

	// --- Assertions ---
	require.NoError(t, err)
	require.NotNil(t, createdOrder)
	require.Equal(t, userID, createdOrder.UserID)
	require.Equal(t, 20.00, createdOrder.Total)
	require.Len(t, createdOrder.Items, 1)

	mockUserClient.AssertExpectations(t)
	mockProductClient.AssertExpectations(t)

	// Verify in DB
	var orderInDB Order
	err = db.NewSelect().Model(&orderInDB).Where("id = ?", createdOrder.ID).Relation("Items").Scan(ctx)
	require.NoError(t, err)
	require.Equal(t, 20.00, orderInDB.Total)
	require.Len(t, orderInDB.Items, 1)
}

func TestGetOrderByID(t *testing.T) {
	// --- Setup ---
	db := setupTestDB(t)
	defer db.Close()
	defer cleanupTestDB(t, db)

	// No mocks needed for this service method
	service := NewOrderService(db, nil, nil)
	ctx := context.Background()

	// Create a test order directly in the DB
	testOrder := &Order{
		ID:        uuid.New().String(),
		UserID:    uuid.New().String(),
		Status:    "completed",
		Total:     150.75,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	_, err := db.NewInsert().Model(testOrder).Exec(ctx)
	require.NoError(t, err)

	// --- Test ---
	foundOrder, err := service.GetOrderByID(ctx, testOrder.ID)

	// --- Assertions ---
	require.NoError(t, err)
	require.NotNil(t, foundOrder)
	require.Equal(t, testOrder.ID, foundOrder.ID)
	require.Equal(t, testOrder.Total, foundOrder.Total)
}

func TestUpdateOrderStatus(t *testing.T) {
	// --- Setup ---
	db := setupTestDB(t)
	defer db.Close()
	defer cleanupTestDB(t, db)

	service := NewOrderService(db, nil, nil)
	ctx := context.Background()

	testOrder := &Order{
		ID:     uuid.New().String(),
		UserID: uuid.New().String(),
		Status: "pending",
		Total:  50.00,
	}
	_, err := db.NewInsert().Model(testOrder).Exec(ctx)
	require.NoError(t, err)

	// --- Test ---
	updatedOrder, err := service.UpdateOrderStatus(ctx, testOrder.ID, "shipped")

	// --- Assertions ---
	require.NoError(t, err)
	require.NotNil(t, updatedOrder)
	require.Equal(t, "shipped", updatedOrder.Status)

	// Verify in DB
	var orderInDB Order
	err = db.NewSelect().Model(&orderInDB).Where("id = ?", testOrder.ID).Scan(ctx)
	require.NoError(t, err)
	require.Equal(t, "shipped", orderInDB.Status)
}
