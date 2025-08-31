package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/oyen-bright/goshop/services/product-service/internal/models"
)

type ProductRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) Create(product *models.Product) error {
	query := `
		INSERT INTO products (name, description, price, stock, category, image_url, sku, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id`

	now := time.Now()
	product.CreatedAt = now
	product.UpdatedAt = now
	product.IsActive = true

	err := r.db.QueryRow(
		query,
		product.Name,
		product.Description,
		product.Price,
		product.Stock,
		product.Category,
		product.ImageURL,
		product.SKU,
		product.IsActive,
		product.CreatedAt,
		product.UpdatedAt,
	).Scan(&product.ID)

	if err != nil {
		return fmt.Errorf("failed to create product: %w", err)
	}

	return nil
}

func (r *ProductRepository) GetByID(id uint) (*models.Product, error) {
	product := &models.Product{}
	query := `
		SELECT id, name, description, price, stock, category, image_url, sku, is_active, created_at, updated_at
		FROM products
		WHERE id = $1`

	err := r.db.QueryRow(query, id).Scan(
		&product.ID,
		&product.Name,
		&product.Description,
		&product.Price,
		&product.Stock,
		&product.Category,
		&product.ImageURL,
		&product.SKU,
		&product.IsActive,
		&product.CreatedAt,
		&product.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("product not found")
		}
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	return product, nil
}

func (r *ProductRepository) GetAll(query *models.ProductQuery) (*models.ProductListResponse, error) {
	// Build WHERE clause
	whereConditions := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	if query.Category != "" {
		argCount++
		whereConditions = append(whereConditions, fmt.Sprintf("category = $%d", argCount))
		args = append(args, query.Category)
	}

	if query.Search != "" {
		argCount++
		whereConditions = append(whereConditions, fmt.Sprintf("(name ILIKE $%d OR description ILIKE $%d)", argCount, argCount))
		args = append(args, "%"+query.Search+"%")
	}

	whereClause := strings.Join(whereConditions, " AND ")

	// Build ORDER BY clause
	orderBy := "created_at"
	if query.SortBy != "" {
		orderBy = query.SortBy
	}
	
	direction := "DESC"
	if !query.SortDesc {
		direction = "ASC"
	}

	// Calculate offset
	offset := (query.Page - 1) * query.PageSize

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM products WHERE %s", whereClause)
	var total int
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to get total count: %w", err)
	}

	// Get products
	productsQuery := fmt.Sprintf(`
		SELECT id, name, description, price, stock, category, image_url, sku, is_active, created_at, updated_at
		FROM products
		WHERE %s
		ORDER BY %s %s
		LIMIT $%d OFFSET $%d`,
		whereClause, orderBy, direction, len(args)+1, len(args)+2)

	args = append(args, query.PageSize, offset)

	rows, err := r.db.Query(productsQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get products: %w", err)
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var product models.Product
		err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Description,
			&product.Price,
			&product.Stock,
			&product.Category,
			&product.ImageURL,
			&product.SKU,
			&product.IsActive,
			&product.CreatedAt,
			&product.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan product: %w", err)
		}
		products = append(products, product)
	}

	totalPages := (total + query.PageSize - 1) / query.PageSize

	return &models.ProductListResponse{
		Products:   products,
		Total:      total,
		Page:       query.Page,
		PageSize:   query.PageSize,
		TotalPages: totalPages,
	}, nil
}

func (r *ProductRepository) Update(product *models.Product) error {
	query := `
		UPDATE products
		SET name = $1, description = $2, price = $3, category = $4, image_url = $5, is_active = $6, updated_at = $7
		WHERE id = $8`

	product.UpdatedAt = time.Now()

	_, err := r.db.Exec(
		query,
		product.Name,
		product.Description,
		product.Price,
		product.Category,
		product.ImageURL,
		product.IsActive,
		product.UpdatedAt,
		product.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update product: %w", err)
	}

	return nil
}

func (r *ProductRepository) Delete(id uint) error {
	query := `DELETE FROM products WHERE id = $1`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("product not found")
	}

	return nil
}

func (r *ProductRepository) UpdateStock(id uint, stock int) error {
	query := `UPDATE products SET stock = $1, updated_at = $2 WHERE id = $3`

	_, err := r.db.Exec(query, stock, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update stock: %w", err)
	}

	return nil
}

func (r *ProductRepository) ReduceStock(id uint, quantity int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Check current stock
	var currentStock int
	err = tx.QueryRow("SELECT stock FROM products WHERE id = $1 FOR UPDATE", id).Scan(&currentStock)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("product not found")
		}
		return fmt.Errorf("failed to get current stock: %w", err)
	}

	if currentStock < quantity {
		return fmt.Errorf("insufficient stock: have %d, need %d", currentStock, quantity)
	}

	// Reduce stock
	newStock := currentStock - quantity
	_, err = tx.Exec("UPDATE products SET stock = $1, updated_at = $2 WHERE id = $3", newStock, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to reduce stock: %w", err)
	}

	return tx.Commit()
}

func (r *ProductRepository) GetStock(id uint) (*models.StockResponse, error) {
	var stock int
	query := `SELECT stock FROM products WHERE id = $1`

	err := r.db.QueryRow(query, id).Scan(&stock)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("product not found")
		}
		return nil, fmt.Errorf("failed to get stock: %w", err)
	}

	return &models.StockResponse{
		ProductID: id,
		Stock:     stock,
		Available: stock > 0,
	}, nil
}
