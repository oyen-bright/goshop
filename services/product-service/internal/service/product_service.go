package service

import (
	"fmt"

	"github.com/oyen-bright/goshop/services/product-service/internal/models"
	"github.com/oyen-bright/goshop/services/product-service/internal/repository"
)

type ProductService struct {
	repo *repository.ProductRepository
}

func NewProductService(repo *repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) CreateProduct(req *models.CreateProductRequest) (*models.Product, error) {
	product := &models.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		Category:    req.Category,
		ImageURL:    req.ImageURL,
		SKU:         req.SKU,
	}

	if err := s.repo.Create(product); err != nil {
		return nil, fmt.Errorf("failed to create product: %w", err)
	}

	return product, nil
}

func (s *ProductService) GetProductByID(id uint) (*models.Product, error) {
	product, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("product not found")
	}

	return product, nil
}

func (s *ProductService) GetProducts(query *models.ProductQuery) (*models.ProductListResponse, error) {
	// Set defaults
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 || query.PageSize > 100 {
		query.PageSize = 10
	}
	if query.SortBy == "" {
		query.SortBy = "created_at"
	}

	return s.repo.GetAll(query)
}

func (s *ProductService) UpdateProduct(id uint, req *models.UpdateProductRequest) (*models.Product, error) {
	product, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("product not found")
	}

	// Update fields
	if req.Name != "" {
		product.Name = req.Name
	}
	if req.Description != "" {
		product.Description = req.Description
	}
	if req.Price > 0 {
		product.Price = req.Price
	}
	if req.Category != "" {
		product.Category = req.Category
	}
	if req.ImageURL != "" {
		product.ImageURL = req.ImageURL
	}
	if req.IsActive != nil {
		product.IsActive = *req.IsActive
	}

	if err := s.repo.Update(product); err != nil {
		return nil, fmt.Errorf("failed to update product: %w", err)
	}

	return product, nil
}

func (s *ProductService) DeleteProduct(id uint) error {
	if err := s.repo.Delete(id); err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}

	return nil
}

func (s *ProductService) UpdateStock(id uint, stock int) error {
	// Check if product exists
	_, err := s.repo.GetByID(id)
	if err != nil {
		return fmt.Errorf("product not found")
	}

	if err := s.repo.UpdateStock(id, stock); err != nil {
		return fmt.Errorf("failed to update stock: %w", err)
	}

	return nil
}

func (s *ProductService) CheckStock(id uint) (*models.StockResponse, error) {
	stock, err := s.repo.GetStock(id)
	if err != nil {
		return nil, fmt.Errorf("failed to check stock: %w", err)
	}

	return stock, nil
}

func (s *ProductService) ReduceStock(id uint, quantity int) error {
	if quantity <= 0 {
		return fmt.Errorf("quantity must be greater than 0")
	}

	if err := s.repo.ReduceStock(id, quantity); err != nil {
		return fmt.Errorf("failed to reduce stock: %w", err)
	}

	return nil
}
