package main

import (
	"context"
	"database/sql"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ecommerce/order-service/config"
	"ecommerce/order-service/productclient"
	"ecommerce/order-service/userclient"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
)

func main() {
	// Configurar Logrus
	logrus.SetFormatter(&logrus.JSONFormatter{})
	logrus.SetOutput(os.Stdout)
	logrus.SetLevel(logrus.DebugLevel)

	logrus.Info("Iniciando Order Service...")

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

	// Inicializar clientes de otros servicios
	userService, err := userclient.NewUserClient(cfg.UserServiceGRPCHost)
	if err != nil {
		logrus.Fatalf("No se pudo inicializar el cliente de User Service: %v", err)
	}
	defer userService.Close() // Asegurarse de cerrar la conexión gRPC

	productService := productclient.NewProductClient(cfg.ProductServiceHTTPHost)

	// Inicializar Gin
	r := gin.Default()

	// Middleware de logging
	r.Use(func(c *gin.Context) {
		start := time.Now()
		c.Next()
		duration := time.Since(start)
		logrus.WithFields(logrus.Fields{
			"method":     c.Request.Method,
			"path":       c.Request.URL.Path,
			"status":     c.Writer.Status(),
			"duration":   duration,
			"user_agent": c.Request.UserAgent(),
		}).Info("Request handled")
	})

	// Inicializar servicio y handler de órdenes
	orderService := NewOrderService(db, userService, productService)
	orderHandler := &OrderHandler{Service: orderService}

	// Definir rutas de órdenes
	r.POST("/orders", orderHandler.CreateOrder)
	r.GET("/orders/:id", orderHandler.GetOrderByID)
	r.GET("/orders/user/:user_id", orderHandler.GetOrdersByUserID)
	r.PUT("/orders/:id/status", orderHandler.UpdateOrderStatus)
	r.GET("/orders/:id/items", orderHandler.GetOrderItems)

	// Iniciar servidor HTTP en una goroutine
	srv := &http.Server{
		Addr:    cfg.HTTPPort,
		Handler: r,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.Fatalf("Fallo al servir HTTP: %v", err)
		}
	}()

	logrus.Infof("Servidor HTTP escuchando en el puerto %s", cfg.HTTPPort)

	// Configurar graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logrus.Info("Apagando servidor HTTP...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logrus.Fatalf("Fallo al apagar el servidor HTTP: %v", err)
	}

	logrus.Info("Servidor HTTP apagado.")

	// Cerrar conexión a la DB
	if err := db.Close(); err != nil {
		logrus.Errorf("Error al cerrar la conexión a la DB: %v", err)
	}
	logrus.Info("Conexión a la base de datos cerrada.")
}
