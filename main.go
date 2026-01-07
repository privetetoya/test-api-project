package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// User модель
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Product модель
type Product struct {
	ID    int     `json:"id"`
	Title string  `json:"title"`
	Price float64 `json:"price"`
}

// Order модель
type Order struct {
	ID        int `json:"id"`
	UserID    int `json:"user_id"`
	ProductID int `json:"product_id"`
	Quantity  int `json:"quantity"`
}

func main() {
	router := gin.Default()

	// ==================== USERS ENDPOINTS ====================
	// GET /users - получить всех юзеров
	router.GET("/users", func(c *gin.Context) {
		users := []User{
			{ID: 1, Name: "John Doe", Email: "john@example.com"},
			{ID: 2, Name: "Jane Smith", Email: "jane@example.com"},
		}
		c.JSON(200, users)
	})

	// GET /users/:id - получить юзера по ID
	router.GET("/users/:id", func(c *gin.Context) {
		id := c.Param("id")
		// Используем id переменную (в реальном приложении парсили бы в int)
		_ = id // Явно показываем что переменная используется
		user := User{
			ID:    1,
			Name:  "John Doe",
			Email: "john@example.com",
		}
		c.JSON(http.StatusOK, user)
	})

	// POST /users - создать нового юзера
	router.POST("/users", func(c *gin.Context) {
		var user User
		if err := c.BindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		user.ID = 3
		c.JSON(http.StatusCreated, user)
	})

	// PUT /users/:id - обновить юзера
	router.PUT("/users/:id", func(c *gin.Context) {
		var user User
		c.BindJSON(&user)

		user.ID = 1
		c.JSON(200, user)
	})

	// DELETE /users/:id - удалить юзера
	router.DELETE("/users/:id", func(c *gin.Context) {
		id := c.Param("id")
		c.JSON(200, gin.H{
			"message": fmt.Sprintf("User %s deleted", id),
		})
	})

	// ==================== PRODUCTS ENDPOINTS ====================
	// GET /products - получить список товаров (с параметрами)
	router.GET("/products", func(c *gin.Context) {
		category := c.Query("category")
		limit := c.DefaultQuery("limit", "10")

		products := []Product{
			{ID: 1, Title: "Laptop", Price: 999.99},
			{ID: 2, Title: "Mouse", Price: 29.99},
		}

		c.JSON(200, gin.H{
			"category": category,
			"limit":    limit,
			"products": products,
		})
	})

	// GET /products/:id - детали товара
	router.GET("/products/:id", func(c *gin.Context) {
		product := Product{
			ID:    1,
			Title: "Laptop",
			Price: 999.99,
		}
		c.JSON(200, product)
	})

	// POST /products - создать товар
	router.POST("/products", func(c *gin.Context) {
		var product Product
		if err := c.BindJSON(&product); err != nil {
			c.JSON(400, gin.H{"error": "Invalid input"})
			return
		}

		product.ID = 3
		c.JSON(201, product)
	})

	// PATCH /products/:id - частичное обновление (нестандартный метод)
	router.PATCH("/products/:id", func(c *gin.Context) {
		var data map[string]interface{}
		c.BindJSON(&data)

		c.JSON(200, gin.H{
			"id":      1,
			"updated": data,
		})
	})

	// ==================== ORDERS ENDPOINTS ====================
	// GET /orders - получить заказы (с фильтром по статусу)
	router.GET("/orders", func(c *gin.Context) {
		status := c.Query("status")

		orders := []Order{
			{ID: 1, UserID: 1, ProductID: 1, Quantity: 1},
			{ID: 2, UserID: 2, ProductID: 2, Quantity: 5},
		}

		c.JSON(200, gin.H{
			"status": status,
			"orders": orders,
		})
	})

	// POST /orders - создать заказ
	router.POST("/orders", func(c *gin.Context) {
		var order Order
		c.BindJSON(&order)

		order.ID = 3
		c.JSON(201, order)
	})

	// GET /orders/:id/status - получить статус заказа
	router.GET("/orders/:id/status", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"id":     1,
			"status": "processing",
		})
	})

	// PUT /orders/:id/status - изменить статус
	router.PUT("/orders/:id/status", func(c *gin.Context) {
		var body map[string]string
		c.BindJSON(&body)

		c.JSON(200, gin.H{
			"id":         1,
			"new_status": body["status"],
			"updated_at": "2024-01-07T12:00:00Z",
		})
	})

	// ==================== HEALTH CHECK ====================
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "test-go-api",
		})
	})

	// ==================== CATCH-ALL (для некорректных путей) ====================
	router.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{
			"error": "Endpoint not found",
		})
	})

	// Запустить сервер на порту 8080
	fmt.Println("🚀 Server starting on http://localhost:8080")
	router.Run(":8080")
}
