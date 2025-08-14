package main

import (
	"context"
	"database/sql"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ecommerce/product-service/config"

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
	logrus.SetLevel(logrus.InfoLevel)

	logrus.Info("Iniciando Product Service...")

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

	// Inicializar Gin
	r := gin.Default()

	// Middleware de logging personalizado (opcional, Gin ya tiene uno)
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

	// Inicializar servicio y handler
	productService := NewProductService(db)
	productHandler := &ProductHandler{Service: productService}

	// Definir rutas
	r.GET("/products", productHandler.ListProducts)
	r.POST("/products", productHandler.CreateProduct)
	r.GET("/products/:id", productHandler.GetProductByID)
	r.PUT("/products/:id", productHandler.UpdateProduct)
	r.DELETE("/products/:id", productHandler.DeleteProduct)
	r.GET("/products/search", productHandler.SearchProducts)
	r.PUT("/products/:id/stock", productHandler.UpdateProductStock)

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
