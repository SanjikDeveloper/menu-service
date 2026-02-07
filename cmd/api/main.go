package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"menu-service/internal/config"
	"menu-service/internal/database"
	"menu-service/internal/handler"
	"menu-service/internal/parser"
	"menu-service/internal/queue"
	"menu-service/internal/repository"
	"menu-service/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	// MongoDB
	mongoClient, err := database.NewMongoClient(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer database.GracefulDisconnect(mongoClient, cfg.ShutdownTimeout)

	db := mongoClient.Database(cfg.MongoDatabase)

	taskRepo := repository.NewTaskRepository(db)
	menuRepo := repository.NewMenuRepository(db)
	productRepo := repository.NewProductRepository(db)

	// RabbitMQ
	queueProd, err := queue.NewProducer(cfg.RabbitMQURL)
	if err != nil {
		log.Fatalf("Failed to create queue producer: %v", err)
	}
	defer queueProd.Close()

	// Google Sheets Parser
	sheetsParser, err := parser.NewSheetsParser(context.Background(), cfg.GoogleSheetsCredentialsPath)
	if err != nil {
	if err != nil {
		log.Printf("Warning: Failed to create sheets parser: %v", err)
	}

	// Services
	parserService := service.NewParserService(taskRepo, menuRepo, queueProd, sheetsParser)
	menuService := service.NewMenuService(menuRepo)
	productService := service.NewProductService(productRepo, menuRepo, queueProd)

	// Handlers
	parseHandler := handler.NewParseHandler(parserService)
	menuHandler := handler.NewMenuHandler(menuService)
	productHandler := handler.NewProductHandler(productService)
	rabbitConn := queueProd.GetConnection()
	healthHandler := handler.NewHealthHandler(mongoClient, rabbitConn)

	// Gin
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.Default()

	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// API routes
	api := r.Group("/api/v1")
	{
		api.GET("/health", healthHandler.Health)
		api.POST("/parse", parseHandler.CreateParseTask)
		api.GET("/parse/:task_id", parseHandler.GetTask)
		api.GET("/menu/:menu_id", menuHandler.GetMenu)
		api.PATCH("/products/:product_id/status", productHandler.UpdateProductStatus)
	}

	srv := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("Server starting on port %s", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
