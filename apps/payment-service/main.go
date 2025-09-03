package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Payment struct {
	ID       uint    `gorm:"primaryKey" json:"id"`
	OrderID  uint    `json:"order_id"`
	Amount   float64 `json:"amount"`
	Status   string  `json:"status"`
	Method   string  `json:"method"`
	Provider string  `json:"provider"`
}

func main() {
	// Database connection
	dsn := "host=localhost user=postgres password=postgres dbname=payment_service port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Migrate the schema
	db.AutoMigrate(&Payment{})

	// Set up Gin router
	r := gin.Default()

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "Payment Service is running",
		})
	})

	// API routes
	api := r.Group("/api/v1")
	{
		payments := api.Group("/payments")
		{
			payments.POST("/", processPaymentHandler(db))
			payments.GET("/:id", getPaymentHandler(db))
			payments.POST("/:id/refund", refundPaymentHandler(db))
			payments.GET("/", listPaymentsHandler(db))
		}
	}

	// Get port from environment variable or default to 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Payment Service starting on port %s", port)
	r.Run(":" + port)
}

func processPaymentHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			OrderID uint    `json:"order_id"`
			Amount  float64 `json:"amount"`
			Method  string  `json:"method"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// In a real implementation, we would integrate with a payment provider
		// For now, we'll simulate a successful payment

		payment := Payment{
			OrderID:  req.OrderID,
			Amount:   req.Amount,
			Status:   "completed",
			Method:   req.Method,
			Provider: "stripe", // Default provider
		}

		if err := db.Create(&payment).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process payment"})
			return
		}

		c.JSON(http.StatusCreated, payment)
	}
}

func getPaymentHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var payment Payment
		if err := db.First(&payment, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
			return
		}

		c.JSON(http.StatusOK, payment)
	}
}

func refundPaymentHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var payment Payment
		if err := db.First(&payment, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
			return
		}

		// In a real implementation, we would integrate with a payment provider to process the refund
		// For now, we'll simulate a successful refund

		payment.Status = "refunded"
		if err := db.Save(&payment).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to refund payment"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Payment refunded successfully",
			"payment": payment,
		})
	}
}

func listPaymentsHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var payments []Payment
		if err := db.Find(&payments).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch payments"})
			return
		}

		c.JSON(http.StatusOK, payments)
	}
}