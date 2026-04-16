package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

type Product struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Name        string         `json:"name" gorm:"size:255;not null"`
	Description string         `json:"description" gorm:"type:text"`
	Price       float64        `json:"price" gorm:"type:decimal(10,2);not null"`
	Stock       int            `json:"stock" gorm:"not null;default:0"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
	CreatedAt   time.Time      `json:"createdAt"`
}

type Order struct {
	ID           uint           `json:"id" gorm:"primaryKey"`
	CustomerName string         `json:"customerName" gorm:"size:255;not null"`
	TotalAmount  float64        `json:"totalAmount" gorm:"type:decimal(10,2);not null"`
	Status       string         `json:"status" gorm:"size:50;not null"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
	CreatedAt    time.Time      `json:"createdAt"`
	Items        []OrderItem    `json:"items" gorm:"foreignKey:OrderID"`
}

type OrderItem struct {
	ID          uint    `json:"id" gorm:"primaryKey"`
	OrderID     uint    `json:"orderId"`
	ProductID   uint    `json:"productId"`
	ProductName string  `json:"productName"`
	Quantity    int     `json:"quantity"`
	UnitPrice   float64 `json:"unitPrice"`
}

type OrderItemRequest struct {
	ProductID uint `json:"productId"`
	Quantity  int  `json:"quantity"`
}

type CreateOrderRequest struct {
	CustomerName string             `json:"customerName"`
	Items        []OrderItemRequest `json:"items"`
}

type ProductListResponse struct {
	Items    []Product `json:"items"`
	Total    int64     `json:"total"`
	Page     int       `json:"page"`
	PageSize int       `json:"pageSize"`
}

type OrderListResponse struct {
	Items    []Order `json:"items"`
	Total    int64   `json:"total"`
	Page     int     `json:"page"`
	PageSize int     `json:"pageSize"`
}

func main() {
	loadDotEnv()
	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		dsn = "root:password@tcp(127.0.0.1:3306)/sales_system?parseTime=true&loc=Local"
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		NamingStrategy:                               schema.NamingStrategy{SingularTable: false},
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		log.Fatal(err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}
	if err := sqlDB.Ping(); err != nil {
		log.Fatal(err)
	}

	if err := migrate(db); err != nil {
		log.Fatal(err)
	}

	r := gin.Default()
	r.Use(cors())

	api := r.Group("/api")
	{
		api.GET("/health", health)
		api.GET("/products", getProducts(db))
		api.POST("/products", createProduct(db))
		api.PUT("/products/:id", updateProduct(db))
		api.DELETE("/products/:id", deleteProduct(db))
		api.GET("/orders", getOrders(db))
		api.GET("/orders/:id", getOrderDetail(db))
		api.POST("/orders", createOrder(db))
		api.DELETE("/orders/:id", deleteOrder(db))
	}

	log.Println("server running on :8080")
	log.Fatal(r.Run(":8080"))
}

func loadDotEnv() {
	file, err := os.Open(".env")
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		_ = os.Setenv(strings.TrimSpace(parts[0]), strings.Trim(strings.TrimSpace(parts[1]), `"`))
	}
}

func migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(&Product{}, &Order{}, &OrderItem{}); err != nil {
		return err
	}
	return seedProducts(db)
}

func seedProducts(db *gorm.DB) error {
	var count int64
	if err := db.Model(&Product{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	products := []Product{
		{Name: "Apple iPhone 15", Description: "128GB smartphone", Price: 6999, Stock: 12},
		{Name: "Mechanical Keyboard", Description: "RGB backlit keyboard", Price: 399, Stock: 35},
		{Name: "Wireless Mouse", Description: "Ergonomic wireless mouse", Price: 129, Stock: 80},
	}
	return db.Create(&products).Error
}

func cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Origin, X-Requested-With, Accept")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Max-Age", "86400")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func parseIntDefault(value string, def int) int {
	if value == "" {
		return def
	}
	n, err := strconv.Atoi(value)
	if err != nil || n <= 0 {
		return def
	}
	return n
}

func getProducts(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		q := c.Query("q")
		page := parseIntDefault(c.DefaultQuery("page", "1"), 1)
		pageSize := parseIntDefault(c.DefaultQuery("pageSize", "10"), 10)
		if pageSize > 100 {
			pageSize = 100
		}
		offset := (page - 1) * pageSize

		query := db.Model(&Product{})
		if q != "" {
			query = query.Where("name LIKE ? OR description LIKE ?", "%"+q+"%", "%"+q+"%")
		}

		var total int64
		if err := query.Count(&total).Error; err != nil {
			log.Printf("[DB ERROR] count products: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		var products []Product
		result := query.Order("id DESC").Offset(offset).Limit(pageSize).Find(&products)
		if result.Error != nil {
			log.Printf("[DB ERROR] find products: %v", result.Error)
			c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
			return
		}

		c.JSON(http.StatusOK, ProductListResponse{Items: products, Total: total, Page: page, PageSize: pageSize})
	}
}

func createProduct(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var p Product
		if err := c.ShouldBindJSON(&p); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.Create(&p).Error; err != nil {
			log.Printf("[DB ERROR] create product: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, p)
	}
}

func updateProduct(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		idParam := c.Param("id")
		id, err := strconv.ParseUint(idParam, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
			return
		}

		var req Product
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var existing Product
		if err := db.Where("id = ? AND deleted_at IS NULL", id).First(&existing).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": "商品不存在或已删除"})
				return
			}
			log.Printf("[DB ERROR] find product before update: id=%d err=%v", id, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		existing.Name = req.Name
		existing.Description = req.Description
		existing.Price = req.Price
		existing.Stock = req.Stock

		if err := db.Save(&existing).Error; err != nil {
			log.Printf("[DB ERROR] update product save: id=%d body=%+v err=%v", id, req, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, existing)
	}
}

func deleteProduct(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		res := db.Model(&Product{}).Where("id = ? AND deleted_at IS NULL", id).Update("deleted_at", time.Now())
		if res.Error != nil {
			log.Printf("[DB ERROR] delete product: %v", res.Error)
			c.JSON(http.StatusInternalServerError, gin.H{"error": res.Error.Error()})
			return
		}
		if res.RowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "商品不存在或已删除"})
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func getOrders(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		q := c.Query("q")
		status := c.Query("status")

		page := parseIntDefault(c.DefaultQuery("page", "1"), 1)
		pageSize := parseIntDefault(c.DefaultQuery("pageSize", "10"), 10)
		if pageSize > 100 {
			pageSize = 100
		}
		offset := (page - 1) * pageSize

		query := db.Model(&Order{}).Where("deleted_at IS NULL")
		if q != "" {
			query = query.Where("customer_name LIKE ?", "%"+q+"%")
		}
		if status != "" {
			query = query.Where("status = ?", status)
		}

		var total int64
		if err := query.Count(&total).Error; err != nil {
			log.Printf("[DB ERROR] count orders: q=%q status=%q page=%d pageSize=%d err=%v", q, status, page, pageSize, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		var orders []Order
		result := query.Preload("Items").Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&orders)
		if result.Error != nil {
			log.Printf("[DB ERROR] find orders: q=%q status=%q page=%d pageSize=%d err=%v", q, status, page, pageSize, result.Error)
			c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
			return
		}

		c.JSON(http.StatusOK, OrderListResponse{Items: orders, Total: total, Page: page, PageSize: pageSize})
	}
}

func getOrderDetail(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var order Order
		result := db.Preload("Items").Where("id = ? AND deleted_at IS NULL", id).First(&order)
		if result.Error != nil {
			log.Printf("[DB ERROR] get order detail: id=%s err=%v", id, result.Error)
			c.JSON(http.StatusNotFound, gin.H{"error": result.Error.Error()})
			return
		}
		c.JSON(http.StatusOK, order)
	}
}

func createOrder(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req CreateOrderRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if req.CustomerName == "" || len(req.Items) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order"})
			return
		}

		err := db.Transaction(func(tx *gorm.DB) error {
			var total float64
			items := make([]OrderItem, 0, len(req.Items))

			for _, item := range req.Items {
				var product Product
				if err := tx.Clauses().Where("id = ? AND deleted_at IS NULL", item.ProductID).First(&product).Error; err != nil {
					return err
				}
				if item.Quantity <= 0 || product.Stock < item.Quantity {
					return fmt.Errorf("insufficient stock")
				}
				if err := tx.Model(&Product{}).Where("id = ? AND deleted_at IS NULL AND stock >= ?", item.ProductID, item.Quantity).Update("stock", gorm.Expr("stock - ?", item.Quantity)).Error; err != nil {
					return err
				}
				total += product.Price * float64(item.Quantity)
				items = append(items, OrderItem{ProductID: item.ProductID, ProductName: product.Name, Quantity: item.Quantity, UnitPrice: product.Price})
			}

			order := Order{CustomerName: req.CustomerName, TotalAmount: total, Status: "paid"}
			if err := tx.Create(&order).Error; err != nil {
				return err
			}
			for i := range items {
				items[i].OrderID = order.ID
			}
			if err := tx.Create(&items).Error; err != nil {
				return err
			}
			order.Items = items
			return tx.Model(&Order{}).Where("id = ?", order.ID).Update("total_amount", total).Error
		})

		if err != nil {
			log.Printf("[DB ERROR] create order: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	}
}

func deleteOrder(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		res := db.Model(&Order{}).Where("id = ? AND deleted_at IS NULL", id).Update("deleted_at", time.Now())
		if res.Error != nil {
			log.Printf("[DB ERROR] delete order: %v", res.Error)
			c.JSON(http.StatusInternalServerError, gin.H{"error": res.Error.Error()})
			return
		}
		if res.RowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "订单不存在或已删除"})
			return
		}
		c.Status(http.StatusNoContent)
	}
}
