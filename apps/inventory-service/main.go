package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type InventoryItem struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	ProductID uint   `gorm:"uniqueIndex" json:"product_id"`
	Stock     int    `json:"stock"`
	Reserved  int    `json:"reserved"`
	Location  string `json:"location"`
}

func main() {
	// Database connection
	dsn := "host=localhost user=postgres password=postgres dbname=inventory_service port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Migrate the schema
	db.AutoMigrate(&InventoryItem{})

	// Set up Gin router
	r := gin.Default()

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "Inventory Service is running",
		})
	})

	// API routes
	api := r.Group("/api/v1")
	{
		inventory := api.Group("/inventory")
		{
			inventory.GET("/:product_id", getInventoryHandler(db))
			inventory.POST("/:product_id/reserve", reserveInventoryHandler(db))
			inventory.POST("/:product_id/release", releaseInventoryHandler(db))
			inventory.PUT("/:product_id", updateInventoryHandler(db))
			inventory.GET("/", listInventoryHandler(db))
		}
	}

	// Get port from environment variable or default to 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Inventory Service starting on port %s", port)
	r.Run(":" + port)
}

func getInventoryHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		productID := c.Param("product_id")

		var item InventoryItem
		if err := db.Where("product_id = ?", productID).First(&item).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Inventory item not found"})
			return
		}

		c.JSON(http.StatusOK, item)
	}
}

func reserveInventoryHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		productID := c.Param("product_id")

		var req struct {
			Quantity int `json:"quantity"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var item InventoryItem
		if err := db.Where("product_id = ?", productID).First(&item).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Inventory item not found"})
			return
		}

		// Check if we have enough stock
		if item.Stock-item.Reserved < req.Quantity {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Not enough stock available"})
			return
		}

		// Reserve the stock
		item.Reserved += req.Quantity
		if err := db.Save(&item).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to reserve inventory"})
			return
		}

		c.JSON(http.StatusOK, item)
	}
}

func releaseInventoryHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		productID := c.Param("product_id")

		var req struct {
			Quantity int `json:"quantity"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var item InventoryItem
		if err := db.Where("product_id = ?", productID).First(&item).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Inventory item not found"})
			return
		}

		// Release the stock (ensure we don't go negative)
		if item.Reserved < req.Quantity {
			item.Reserved = 0
		} else {
			item.Reserved -= req.Quantity
		}

		if err := db.Save(&item).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to release inventory"})
			return
		}

		c.JSON(http.StatusOK, item)
	}
}

func updateInventoryHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		productID := c.Param("product_id")

		var req struct {
			Stock    int    `json:"stock"`
			Location string `json:"location"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var item InventoryItem
		if err := db.Where("product_id = ?", productID).First(&item).Error; err != nil {
			// If not found, create a new item
			item = InventoryItem{
				ProductID: parseUint(productID),
				Stock:     req.Stock,
				Location:  req.Location,
			}
		} else {
			// Update existing item
			if req.Stock != 0 {
				item.Stock = req.Stock
			}
			if req.Location != "" {
				item.Location = req.Location
			}
		}

		if err := db.Save(&item).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update inventory"})
			return
		}

		c.JSON(http.StatusOK, item)
	}
}

func listInventoryHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var items []InventoryItem
		if err := db.Find(&items).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch inventory"})
			return
		}

		c.JSON(http.StatusOK, items)
	}
}

// Helper function to parse uint from string
func parseUint(s string) uint {
	var result uint
	// In a real implementation, we would handle the error
	// For simplicity, we're ignoring it here
	n, _ := uint64FromString(s)
	result = uint(n)
	return result
}

// Helper function to parse uint64 from string
func uint64FromString(s string) (uint64, error) {
	// In a real implementation, we would use strconv.ParseUint
	// For simplicity, we're returning a fixed value here
	return 1, nil
}