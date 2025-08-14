package main

import (
	"context"
	"database/sql"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ecommerce/user-service/config"
	"ecommerce/user-service/proto"

	"github.com/sirupsen/logrus"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// UserServiceServer es la implementación de nuestro servicio gRPC
type userServiceServer struct {
	proto.UnimplementedUserServiceServer
	DB *bun.DB
}

func main() {
	// Configurar Logrus
	logrus.SetFormatter(&logrus.JSONFormatter{})
	logrus.SetOutput(os.Stdout)
	logrus.SetLevel(logrus.InfoLevel)

	logrus.Info("Iniciando User Service...")

	// Cargar configuración
	cfg := config.LoadConfig()

	// Conectar a la base de datos
	dsn := cfg.DatabaseURL
	pgconn := pgdriver.NewConnector(pgdriver.WithDSN(dsn))
	db := bun.NewDB(sql.OpenDB(pgconn), pgdialect.New())

	// Verificar conexión a la DB
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		logrus.Fatalf("No se pudo conectar a la base de datos: %v", err)
	}
	logrus.Info("Conexión a la base de datos establecida.")

	// Crear listener para gRPC
	lis, err := net.Listen("tcp", cfg.GRPCPort)
	if err != nil {
		logrus.Fatalf("Fallo al escuchar en el puerto %s: %v", cfg.GRPCPort, err)
	}

	// Crear servidor gRPC
	s := grpc.NewServer()
	proto.RegisterUserServiceServer(s, &userServiceServer{DB: db})
	reflection.Register(s) // Habilitar reflexión para herramientas de depuración

	logrus.Infof("Servidor gRPC escuchando en el puerto %s", cfg.GRPCPort)

	// Iniciar servidor gRPC en una goroutine
	go func() {
		if err := s.Serve(lis); err != nil && err != grpc.ErrServerStopped {
			logrus.Fatalf("Fallo al servir gRPC: %v", err)
		}
	}()

	// Configurar graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logrus.Info("Apagando servidor gRPC...")

	s.GracefulStop()
	logrus.Info("Servidor gRPC apagado.")

	// Cerrar conexión a la DB
	if err := db.Close(); err != nil {
		logrus.Errorf("Error al cerrar la conexión a la DB: %v", err)
	}
	logrus.Info("Conexión a la base de datos cerrada.")
}
