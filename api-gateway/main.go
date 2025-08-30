package main

import (
	"log"
	"os"

	"api-gateway/clients"
	"api-gateway/errors"
	"api-gateway/handlers"
	"api-gateway/logger"
	md "api-gateway/middleware"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(".env.example"); err != nil {
		log.Printf("Warning: .env file not found")
	}

	// Initialize logger
	logger := logger.New()
	defer logger.Sync()

	// Initialize gRPC clients
	serviceClients, err := clients.NewServiceClients()
	if err != nil {
		log.Fatal("Failed to connect to gRPC services", zap.Error(err))
	}

	// Create Echo instance
	e := echo.New()

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())
	e.Use(middleware.RequestID())

	// Set custom error handler
	e.HTTPErrorHandler = errors.ErrorHandler(logger)

	// Initialize handlers
	productHandler := handlers.NewProductHandler(serviceClients.ProductClient, logger)
	orderHandler := handlers.NewOrderHandler(serviceClients.OrderClient, logger)
	userHandler := handlers.NewUserHandler(serviceClients.UserClient, logger)

	// Routes
	api := e.Group("/api/v1")

	// Public routes
	api.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{"status": "OK"})
	})

	// Product routes (public for now)
	products := api.Group("/products")
	products.GET("", productHandler.ListProducts)
	products.GET("/:id", productHandler.GetProduct)
	products.POST("", productHandler.CreateProduct)
	products.PUT("/:id", productHandler.UpdateProduct)
	products.DELETE("/:id", productHandler.DeleteProduct)

	// User routes
	users := api.Group("/users")
	users.POST("", userHandler.CreateUser)
	users.POST("/auth", userHandler.Authenticate)
	users.GET("", userHandler.ListUsers)
	users.GET("/:id", userHandler.GetUser)

	// Order routes (protected)
	orders := api.Group("/orders")
	orders.Use(md.JWTMiddleware())
	orders.POST("", orderHandler.CreateOrder)
	orders.GET("", orderHandler.ListOrders)
	orders.GET("/:id", orderHandler.GetOrder)
	orders.PUT("/:id/status", orderHandler.UpdateOrderStatus)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("API Gateway starting on port %s", port)
	if err := e.Start(":" + port); err != nil {
		log.Fatal(err)
	}
}
