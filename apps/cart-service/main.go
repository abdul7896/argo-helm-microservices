package main

import (
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
)

type CartItem struct {
	ProductID uint `json:"product_id"`
	Quantity  int  `json:"quantity"`
}

type Cart struct {
	ID    string     `json:"id"`
	Items []CartItem `json:"items"`
}

func main() {
	// Redis connection
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})

	// Set up Gin router
	r := gin.Default()

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "Cart Service is running",
		})
	})

	// API routes
	api := r.Group("/api/v1")
	{
		carts := api.Group("/carts")
		{
			carts.POST("/", createCartHandler(rdb))
			carts.GET("/:id", getCartHandler(rdb))
			carts.POST("/:id/items", addItemHandler(rdb))
			carts.PUT("/:id/items/:item_id", updateItemHandler(rdb))
			carts.DELETE("/:id/items/:item_id", removeItemHandler(rdb))
			carts.DELETE("/:id", clearCartHandler(rdb))
		}
	}

	// Get port from environment variable or default to 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Cart Service starting on port %s", port)
	r.Run(":" + port)
}

func createCartHandler(rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		// In a real implementation, we would generate a unique cart ID
		// and possibly associate it with a user session
		cartID := "cart_" + generateID()

		c.JSON(http.StatusCreated, gin.H{
			"id":    cartID,
			"items": []CartItem{},
		})
	}
}

func getCartHandler(rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		cartID := c.Param("id")

		// In a real implementation, we would fetch the cart from Redis
		// For now, we'll return a mock cart
		cart := Cart{
			ID: cartID,
			Items: []CartItem{
				{ProductID: 1, Quantity: 2},
				{ProductID: 3, Quantity: 1},
			},
		}

		c.JSON(http.StatusOK, cart)
	}
}

func addItemHandler(rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		cartID := c.Param("id")

		var item CartItem
		if err := c.ShouldBindJSON(&item); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// In a real implementation, we would add the item to the cart in Redis
		// For now, we'll just return success

		c.JSON(http.StatusOK, gin.H{
			"message": "Item added to cart",
			"cart_id": cartID,
			"item":    item,
		})
	}
}

func updateItemHandler(rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		cartID := c.Param("id")
		itemID := c.Param("item_id")

		var req struct {
			Quantity int `json:"quantity"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Convert itemID to uint for ProductID
		productID, err := strconv.ParseUint(itemID, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid item ID"})
			return
		}

		// In a real implementation, we would update the item in the cart in Redis
		// For now, we'll just return success

		c.JSON(http.StatusOK, gin.H{
			"message":    "Item updated in cart",
			"cart_id":    cartID,
			"product_id": productID,
			"quantity":   req.Quantity,
		})
	}
}

func removeItemHandler(rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		cartID := c.Param("id")
		itemID := c.Param("item_id")

		// Convert itemID to uint for ProductID
		productID, err := strconv.ParseUint(itemID, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid item ID"})
			return
		}

		// In a real implementation, we would remove the item from the cart in Redis
		// For now, we'll just return success

		c.JSON(http.StatusOK, gin.H{
			"message":    "Item removed from cart",
			"cart_id":    cartID,
			"product_id": productID,
		})
	}
}

func clearCartHandler(rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		cartID := c.Param("id")

		// In a real implementation, we would clear the cart in Redis
		// For now, we'll just return success

		c.JSON(http.StatusOK, gin.H{
			"message": "Cart cleared",
			"cart_id": cartID,
		})
	}
}

// Mock function to generate IDs
func generateID() string {
	// In a real implementation, this would generate a unique ID
	return "12345"
}