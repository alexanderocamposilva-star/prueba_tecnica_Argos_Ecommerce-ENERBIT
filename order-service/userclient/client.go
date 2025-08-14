package userclient

import (
	"context"
	"fmt"
	"time"

	pb "ecommerce/order-service/proto" // Alias para el paquete proto generado

	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// UserClient define la interfaz para interactuar con el User Service
type UserClient interface {
	ValidateUser(ctx context.Context, userID string) (*pb.ValidateUserResponse, error)
	AuthenticateUser(ctx context.Context, email, password string) (*pb.AuthResponse, error)
	Close() error
	// Puedes añadir más métodos según sea necesario
}

// userClientImpl es la implementación concreta de UserClient
type userClientImpl struct {
	service pb.UserServiceClient
	conn    *grpc.ClientConn
}

// NewUserClient crea una nueva instancia de UserClient
func NewUserClient(grpcAddress string) (UserClient, error) {
	conn, err := grpc.Dial(
		grpcAddress,
		grpc.WithTransportCredentials(insecure.NewCredentials()), // Usar credenciales inseguras para localhost
		grpc.WithBlock(), // Bloquear hasta que la conexión se establezca
		grpc.WithTimeout(5*time.Second), // Timeout para la conexión
	)
	if err != nil {
		return nil, fmt.Errorf("no se pudo conectar al User Service: %w", err)
	}

	logrus.Infof("Conectado al User Service en %s", grpcAddress)

	return &userClientImpl{
		service: pb.NewUserServiceClient(conn),
		conn:    conn,
	}, nil
}

// Close cierra la conexión gRPC
func (c *userClientImpl) Close() error {
	logrus.Info("Cerrando conexión con User Service.")
	return c.conn.Close()
}

// ValidateUser llama al método ValidateUser del User Service
func (c *userClientImpl) ValidateUser(ctx context.Context, userID string) (*pb.ValidateUserResponse, error) {
	logrus.Debugf("Enviando solicitud ValidateUser para userID: %s", userID)
	resp, err := c.service.ValidateUser(ctx, &pb.ValidateUserRequest{Id: userID})
	if err != nil {
		logrus.Errorf("Error gRPC al validar usuario %s: %v", userID, err)
		return nil, fmt.Errorf("error al validar usuario: %w", err)
	}
	logrus.Debugf("Respuesta ValidateUser para userID %s: Valid=%t, User=%v", userID, resp.GetValid(), resp.GetUser())
	return resp, nil
}

// AuthenticateUser llama al método AuthenticateUser del User Service
func (c *userClientImpl) AuthenticateUser(ctx context.Context, email, password string) (*pb.AuthResponse, error) {
	logrus.Debugf("Enviando solicitud AuthenticateUser para email: %s", email)
	resp, err := c.service.AuthenticateUser(ctx, &pb.AuthRequest{Email: email, Password: password})
	if err != nil {
		logrus.Errorf("Error gRPC al autenticar usuario %s: %v", email, err)
		return nil, fmt.Errorf("error al autenticar usuario: %w", err)
	}
	logrus.Debugf("Respuesta AuthenticateUser para email %s: Authenticated=%t", email, resp.GetAuthenticated())
	return resp, nil
}
