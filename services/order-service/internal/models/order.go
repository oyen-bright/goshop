package models

import (
	"time"
)

type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusConfirmed OrderStatus = "confirmed"
	OrderStatusProcessing OrderStatus = "processing"
	OrderStatusShipped   OrderStatus = "shipped"
	OrderStatusDelivered OrderStatus = "delivered"
	OrderStatusCancelled OrderStatus = "cancelled"
)

type Order struct {
	ID          uint        `json:"id" db:"id"`
	UserID      uint        `json:"user_id" db:"user_id"`
	ProductID   uint        `json:"product_id" db:"product_id"`
	Quantity    int         `json:"quantity" db:"quantity"`
	UnitPrice   float64     `json:"unit_price" db:"unit_price"`
	TotalPrice  float64     `json:"total_price" db:"total_price"`
	Status      OrderStatus `json:"status" db:"status"`
	OrderDate   time.Time   `json:"order_date" db:"order_date"`
	ShippingAddress string  `json:"shipping_address" db:"shipping_address"`
	PaymentMethod   string  `json:"payment_method" db:"payment_method"`
	CreatedAt   time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at" db:"updated_at"`
}

type CreateOrderRequest struct {
	ProductID       uint    `json:"product_id" binding:"required"`
	Quantity        int     `json:"quantity" binding:"required,gt=0"`
	ShippingAddress string  `json:"shipping_address" binding:"required"`
	PaymentMethod   string  `json:"payment_method" binding:"required"`
}

type UpdateOrderStatusRequest struct {
	Status OrderStatus `json:"status" binding:"required"`
}

type OrderQuery struct {
	Page     int         `form:"page,default=1"`
	PageSize int         `form:"page_size,default=10"`
	Status   OrderStatus `form:"status"`
	UserID   uint        `form:"user_id"`
}

type OrderListResponse struct {
	Orders     []OrderWithDetails `json:"orders"`
	Total      int                `json:"total"`
	Page       int                `json:"page"`
	PageSize   int                `json:"page_size"`
	TotalPages int                `json:"total_pages"`
}

type OrderWithDetails struct {
	Order       Order       `json:"order"`
	ProductName string      `json:"product_name,omitempty"`
	UserEmail   string      `json:"user_email,omitempty"`
}

// External service models
type ProductInfo struct {
	ID    uint    `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Stock int     `json:"stock"`
}

type UserInfo struct {
	ID    uint   `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

func GetMigrations() []string {
	return []string{
		`CREATE TABLE IF NOT EXISTS orders (
			id SERIAL PRIMARY KEY,
			user_id INTEGER NOT NULL,
			product_id INTEGER NOT NULL,
			quantity INTEGER NOT NULL,
			unit_price DECIMAL(10,2) NOT NULL,
			total_price DECIMAL(10,2) NOT NULL,
			status VARCHAR(20) NOT NULL DEFAULT 'pending',
			order_date TIMESTAMP NOT NULL,
			shipping_address TEXT NOT NULL,
			payment_method VARCHAR(50) NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_orders_product_id ON orders(product_id)`,
		`CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status)`,
		`CREATE INDEX IF NOT EXISTS idx_orders_order_date ON orders(order_date)`,
	}
}
