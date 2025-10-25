package main

import (
	"indico-be/internal/database"
	"indico-be/internal/handlers"
	"indico-be/internal/repositories"
	"indico-be/internal/services"
	"log"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found: %v", err)
	}

	// Connect to database
	db, err := database.NewConnection()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize repositories
	productRepo := repositories.NewProductRepository(db.DB)
	orderRepo := repositories.NewOrderRepository(db.DB)
	transactionRepo := repositories.NewTransactionRepository(db.DB)
	settlementRepo := repositories.NewSettlementRepository(db.DB)
	jobRepo := repositories.NewJobRepository(db.DB)

	// Initialize services
	orderService := services.NewOrderService(db.DB, productRepo, orderRepo)

	// Get configuration for settlement service
	workers := getEnvAsInt("WORKERS", 8)
	batchSize := getEnvAsInt("BATCH_SIZE", 10000)
	fileBasePath := getEnv("SETTLEMENT_FILES_PATH", "/tmp/settlements")

	settlementService := services.NewSettlementService(
		db.DB,
		transactionRepo,
		settlementRepo,
		jobRepo,
		workers,
		batchSize,
		fileBasePath,
	)

	// Initialize handlers
	orderHandler := handlers.NewOrderHandler(orderService)
	jobHandler := handlers.NewJobHandler(settlementService, fileBasePath)

	// Setup router
	router := gin.Default()

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Order endpoints
	router.POST("/orders", orderHandler.CreateOrder)
	router.GET("/orders/:id", orderHandler.GetOrder)

	// Job endpoints
	router.POST("/jobs/settlement", jobHandler.CreateSettlementJob)
	router.GET("/jobs/:id", jobHandler.GetJob)
	router.POST("/jobs/:id/cancel", jobHandler.CancelJob)

	// Download endpoint
	router.GET("/downloads/:job_id.csv", jobHandler.DownloadFile)

	// Start server
	port := getEnv("PORT", "8080")
	log.Printf("Starting server on port %s", port)

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}
