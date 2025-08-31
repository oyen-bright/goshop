package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/oyen-bright/goshop/services/order-service/internal/models"
)

type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) Create(order *models.Order) error {
	query := `
		INSERT INTO orders (user_id, product_id, quantity, unit_price, total_price, status, order_date, shipping_address, payment_method, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id`

	now := time.Now()
	order.CreatedAt = now
	order.UpdatedAt = now
	order.OrderDate = now
	order.Status = models.OrderStatusPending

	err := r.db.QueryRow(
		query,
		order.UserID,
		order.ProductID,
		order.Quantity,
		order.UnitPrice,
		order.TotalPrice,
		order.Status,
		order.OrderDate,
		order.ShippingAddress,
		order.PaymentMethod,
		order.CreatedAt,
		order.UpdatedAt,
	).Scan(&order.ID)

	if err != nil {
		return fmt.Errorf("failed to create order: %w", err)
	}

	return nil
}

func (r *OrderRepository) GetByID(id uint) (*models.Order, error) {
	order := &models.Order{}
	query := `
		SELECT id, user_id, product_id, quantity, unit_price, total_price, status, order_date, shipping_address, payment_method, created_at, updated_at
		FROM orders
		WHERE id = $1`

	err := r.db.QueryRow(query, id).Scan(
		&order.ID,
		&order.UserID,
		&order.ProductID,
		&order.Quantity,
		&order.UnitPrice,
		&order.TotalPrice,
		&order.Status,
		&order.OrderDate,
		&order.ShippingAddress,
		&order.PaymentMethod,
		&order.CreatedAt,
		&order.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("order not found")
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	return order, nil
}

func (r *OrderRepository) GetByUserID(userID uint, query *models.OrderQuery) (*models.OrderListResponse, error) {
	// Build WHERE clause
	whereConditions := []string{"user_id = $1"}
	args := []interface{}{userID}
	argCount := 1

	if query.Status != "" {
		argCount++
		whereConditions = append(whereConditions, fmt.Sprintf("status = $%d", argCount))
		args = append(args, query.Status)
	}

	whereClause := strings.Join(whereConditions, " AND ")

	// Calculate offset
	offset := (query.Page - 1) * query.PageSize

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM orders WHERE %s", whereClause)
	var total int
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to get total count: %w", err)
	}

	// Get orders
	ordersQuery := fmt.Sprintf(`
		SELECT id, user_id, product_id, quantity, unit_price, total_price, status, order_date, shipping_address, payment_method, created_at, updated_at
		FROM orders
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d`,
		whereClause, len(args)+1, len(args)+2)

	args = append(args, query.PageSize, offset)

	rows, err := r.db.Query(ordersQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get orders: %w", err)
	}
	defer rows.Close()

	var orderDetails []models.OrderWithDetails
	for rows.Next() {
		var order models.Order
		err := rows.Scan(
			&order.ID,
			&order.UserID,
			&order.ProductID,
			&order.Quantity,
			&order.UnitPrice,
			&order.TotalPrice,
			&order.Status,
			&order.OrderDate,
			&order.ShippingAddress,
			&order.PaymentMethod,
			&order.CreatedAt,
			&order.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order: %w", err)
		}
		orderDetails = append(orderDetails, models.OrderWithDetails{Order: order})
	}

	totalPages := (total + query.PageSize - 1) / query.PageSize

	return &models.OrderListResponse{
		Orders:     orderDetails,
		Total:      total,
		Page:       query.Page,
		PageSize:   query.PageSize,
		TotalPages: totalPages,
	}, nil
}

func (r *OrderRepository) GetAll(query *models.OrderQuery) (*models.OrderListResponse, error) {
	// Build WHERE clause
	whereConditions := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	if query.Status != "" {
		argCount++
		whereConditions = append(whereConditions, fmt.Sprintf("status = $%d", argCount))
		args = append(args, query.Status)
	}

	if query.UserID > 0 {
		argCount++
		whereConditions = append(whereConditions, fmt.Sprintf("user_id = $%d", argCount))
		args = append(args, query.UserID)
	}

	whereClause := strings.Join(whereConditions, " AND ")

	// Calculate offset
	offset := (query.Page - 1) * query.PageSize

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM orders WHERE %s", whereClause)
	var total int
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to get total count: %w", err)
	}

	// Get orders
	ordersQuery := fmt.Sprintf(`
		SELECT id, user_id, product_id, quantity, unit_price, total_price, status, order_date, shipping_address, payment_method, created_at, updated_at
		FROM orders
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d`,
		whereClause, len(args)+1, len(args)+2)

	args = append(args, query.PageSize, offset)

	rows, err := r.db.Query(ordersQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get orders: %w", err)
	}
	defer rows.Close()

	var orderDetails []models.OrderWithDetails
	for rows.Next() {
		var order models.Order
		err := rows.Scan(
			&order.ID,
			&order.UserID,
			&order.ProductID,
			&order.Quantity,
			&order.UnitPrice,
			&order.TotalPrice,
			&order.Status,
			&order.OrderDate,
			&order.ShippingAddress,
			&order.PaymentMethod,
			&order.CreatedAt,
			&order.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order: %w", err)
		}
		orderDetails = append(orderDetails, models.OrderWithDetails{Order: order})
	}

	totalPages := (total + query.PageSize - 1) / query.PageSize

	return &models.OrderListResponse{
		Orders:     orderDetails,
		Total:      total,
		Page:       query.Page,
		PageSize:   query.PageSize,
		TotalPages: totalPages,
	}, nil
}

func (r *OrderRepository) UpdateStatus(id uint, status models.OrderStatus) error {
	query := `UPDATE orders SET status = $1, updated_at = $2 WHERE id = $3`

	result, err := r.db.Exec(query, status, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("order not found")
	}

	return nil
}
