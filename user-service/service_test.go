
package main

import (
	"context"
	"database/sql"
	"ecommerce/user-service/proto"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
	"golang.org/x/crypto/bcrypt"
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
	_, err := db.NewTruncateTable().Model((*User)(nil)).Exec(context.Background())
	require.NoError(t, err, "Fallo al limpiar la tabla users")
}

// createUserForTest es una función helper para crear un usuario de prueba directamente en la BD.
func createUserForTest(t *testing.T, db *bun.DB, username, email, password string) *User {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	require.NoError(t, err)

	user := &User{
		Username:     username,
		Email:        email,
		PasswordHash: string(hashedPassword),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	_, err = db.NewInsert().Model(user).Exec(context.Background())
	require.NoError(t, err)
	return user
}

func TestCreateUser(t *testing.T) {
	// --- Setup ---
	db := setupTestDB(t)
	defer db.Close()
	defer cleanupTestDB(t, db)

	server := &userServiceServer{DB: db}
	ctx := context.Background()

	// --- Test ---
	req := &proto.CreateUserRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
	}

	res, err := server.CreateUser(ctx, req)

	// --- Assertions ---
	require.NoError(t, err)
	require.NotNil(t, res.User)
	require.Equal(t, "testuser", res.User.Username)

	// Verificar directamente en la base de datos
	var userInDB User
	err = db.NewSelect().Model(&userInDB).Where("email = ?", "test@example.com").Scan(ctx)
	require.NoError(t, err)
	require.Equal(t, "testuser", userInDB.Username)
}

func TestGetUser(t *testing.T) {
	// --- Setup ---
	db := setupTestDB(t)
	defer db.Close()
	defer cleanupTestDB(t, db)

	createdUser := createUserForTest(t, db, "getuser", "get@example.com", "password123")

	server := &userServiceServer{DB: db}
	ctx := context.Background()

	// --- Test ---
	req := &proto.GetUserRequest{Id: createdUser.ID}
	res, err := server.GetUser(ctx, req)

	// --- Assertions ---
	require.NoError(t, err)
	require.NotNil(t, res.User)
	require.Equal(t, createdUser.ID, res.User.Id)
	require.Equal(t, "getuser", res.User.Username)
	require.Equal(t, "get@example.com", res.User.Email)
}

func TestUpdateUser(t *testing.T) {
	// --- Setup ---
	db := setupTestDB(t)
	defer db.Close()
	defer cleanupTestDB(t, db)

	createdUser := createUserForTest(t, db, "updateuser", "update@example.com", "password123")

	server := &userServiceServer{DB: db}
	ctx := context.Background()

	// --- Test ---
	req := &proto.UpdateUserRequest{
		Id:       createdUser.ID,
		Username: "updateduser",
		Email:    "updated@example.com",
	}
	res, err := server.UpdateUser(ctx, req)

	// --- Assertions ---
	require.NoError(t, err)
	require.NotNil(t, res.User)
	require.Equal(t, "updateduser", res.User.Username)
	require.Equal(t, "updated@example.com", res.User.Email)

	// Verificar directamente en la base de datos
	var userInDB User
	err = db.NewSelect().Model(&userInDB).Where("id = ?", createdUser.ID).Scan(ctx)
	require.NoError(t, err)
	require.Equal(t, "updateduser", userInDB.Username)
	require.Equal(t, "updated@example.com", userInDB.Email)
}

func TestDeleteUser(t *testing.T) {
	// --- Setup ---
	db := setupTestDB(t)
	defer db.Close()
	defer cleanupTestDB(t, db)

	createdUser := createUserForTest(t, db, "deleteuser", "delete@example.com", "password123")

	server := &userServiceServer{DB: db}
	ctx := context.Background()

	// --- Test ---
	req := &proto.DeleteUserRequest{Id: createdUser.ID}
	res, err := server.DeleteUser(ctx, req)

	// --- Assertions ---
	require.NoError(t, err)
	require.NotNil(t, res)
	require.Equal(t, "Usuario eliminado exitosamente", res.Message)

	// Verificar directamente en la base de datos
	var userInDB User
	err = db.NewSelect().Model(&userInDB).Where("id = ?", createdUser.ID).Scan(ctx)
	require.Error(t, err)
	require.Equal(t, sql.ErrNoRows, err)
}

func TestAuthenticateUser(t *testing.T) {
	// --- Setup ---
	db := setupTestDB(t)
	defer db.Close()
	defer cleanupTestDB(t, db)

	createdUser := createUserForTest(t, db, "authuser", "auth@example.com", "password123")

	server := &userServiceServer{DB: db}
	ctx := context.Background()

	t.Run("Successful Authentication", func(t *testing.T) {
		// --- Test ---
		req := &proto.AuthRequest{Email: createdUser.Email, Password: "password123"}
		res, err := server.AuthenticateUser(ctx, req)

		// --- Assertions ---
		require.NoError(t, err)
		require.NotNil(t, res)
		require.True(t, res.Authenticated)
		require.NotEmpty(t, res.Token)
	})

	t.Run("Failed Authentication", func(t *testing.T) {
		// --- Test ---
		req := &proto.AuthRequest{Email: createdUser.Email, Password: "wrongpassword"}
		res, err := server.AuthenticateUser(ctx, req)

		// --- Assertions ---
		require.NoError(t, err)
		require.NotNil(t, res)
		require.False(t, res.Authenticated)
		require.Empty(t, res.Token)
	})
}

func TestValidateUser(t *testing.T) {
	// --- Setup ---
	db := setupTestDB(t)
	defer db.Close()
	defer cleanupTestDB(t, db)

	createdUser := createUserForTest(t, db, "validateuser", "validate@example.com", "password123")

	server := &userServiceServer{DB: db}
	ctx := context.Background()

	t.Run("Successful Validation", func(t *testing.T) {
		// --- Test ---
		req := &proto.ValidateUserRequest{Id: createdUser.ID}
		res, err := server.ValidateUser(ctx, req)

		// --- Assertions ---
		require.NoError(t, err)
		require.NotNil(t, res)
		require.True(t, res.Valid)
		require.NotNil(t, res.User)
		require.Equal(t, createdUser.ID, res.User.Id)
	})

	t.Run("Failed Validation", func(t *testing.T) {
		// --- Test ---
		req := &proto.ValidateUserRequest{Id: uuid.New().String()}
		res, err := server.ValidateUser(ctx, req)

		// --- Assertions ---
		require.NoError(t, err)
		require.NotNil(t, res)
		require.False(t, res.Valid)
		require.Nil(t, res.User)
	})
}
