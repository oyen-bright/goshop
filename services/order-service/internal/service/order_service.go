package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/oyen-bright/goshop/pkg/events"
	"github.com/oyen-bright/goshop/services/order-service/internal/models"
	"github.com/oyen-bright/goshop/services/order-service/internal/repository"
)

type OrderService struct {
	repo           *repository.OrderRepository
	eventPublisher *events.EventPublisher
}

func NewOrderService(repo *repository.OrderRepository, eventPublisher *events.EventPublisher) *OrderService {
	return &OrderService{
		repo:           repo,
		eventPublisher: eventPublisher,
	}
}

func (s *OrderService) CreateOrder(userID uint, req *models.CreateOrderRequest) (*models.Order, error) {
	// Get product info from product service
	productInfo, err := s.getProductInfo(req.ProductID)
	if err != nil {
		return nil, fmt.Errorf("failed to get product info: %w", err)
	}

	// Check stock
	if productInfo.Stock < req.Quantity {
		return nil, fmt.Errorf("insufficient stock: available %d, requested %d", productInfo.Stock, req.Quantity)
	}

	// Get user info from user service
	userInfo, err := s.getUserInfo(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}

	// Calculate total price
	totalPrice := productInfo.Price * float64(req.Quantity)

	// Create order
	order := &models.Order{
		UserID:          userID,
		ProductID:       req.ProductID,
		Quantity:        req.Quantity,
		UnitPrice:       productInfo.Price,
		TotalPrice:      totalPrice,
		ShippingAddress: req.ShippingAddress,
		PaymentMethod:   req.PaymentMethod,
	}

	if err := s.repo.Create(order); err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	// Reduce stock in product service
	if err := s.reduceProductStock(req.ProductID, req.Quantity); err != nil {
		// TODO: Implement compensation/rollback
		return nil, fmt.Errorf("failed to reduce product stock: %w", err)
	}

	// Publish order created event
	event := events.OrderCreatedEvent{
		OrderID:   order.ID,
		UserID:    userID,
		ProductID: req.ProductID,
		Quantity:  req.Quantity,
		Total:     totalPrice,
		Email:     userInfo.Email,
	}

	if err := s.eventPublisher.Publish("order.created", event); err != nil {
		// Log error but don't fail the order creation
		fmt.Printf("Failed to publish order created event: %v\n", err)
	}

	return order, nil
}

func (s *OrderService) GetOrderByID(orderID uint, userID uint) (*models.Order, error) {
	order, err := s.repo.GetByID(orderID)
	if err != nil {
		return nil, fmt.Errorf("order not found")
	}

	// Check if the user owns this order (unless it's an admin request)
	if order.UserID != userID {
		return nil, fmt.Errorf("access denied")
	}

	return order, nil
}

func (s *OrderService) GetUserOrders(userID uint, query *models.OrderQuery) (*models.OrderListResponse, error) {
	// Set defaults
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 || query.PageSize > 100 {
		query.PageSize = 10
	}

	return s.repo.GetByUserID(userID, query)
}

func (s *OrderService) GetOrdersByUserID(userID uint, query *models.OrderQuery) (*models.OrderListResponse, error) {
	// Set defaults
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 || query.PageSize > 100 {
		query.PageSize = 10
	}

	return s.repo.GetByUserID(userID, query)
}

func (s *OrderService) UpdateOrderStatus(orderID uint, status models.OrderStatus) error {
	// Check if order exists
	_, err := s.repo.GetByID(orderID)
	if err != nil {
		return fmt.Errorf("order not found")
	}

	if err := s.repo.UpdateStatus(orderID, status); err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}

	return nil
}

// External service calls
func (s *OrderService) getProductInfo(productID uint) (*models.ProductInfo, error) {
	productServiceURL := os.Getenv("PRODUCT_SERVICE_URL")
	if productServiceURL == "" {
		productServiceURL = "http://localhost:8081" // Default for local development
	}

	resp, err := http.Get(fmt.Sprintf("%s/products/%d", productServiceURL, productID))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("product service returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var productInfo models.ProductInfo
	if err := json.Unmarshal(body, &productInfo); err != nil {
		return nil, err
	}

	return &productInfo, nil
}

func (s *OrderService) getUserInfo(userID uint) (*models.UserInfo, error) {
	userServiceURL := os.Getenv("USER_SERVICE_URL")
	if userServiceURL == "" {
		userServiceURL = "http://localhost:8080" // Default for local development
	}

	resp, err := http.Get(fmt.Sprintf("%s/users/%d", userServiceURL, userID))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("user service returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var user struct {
		ID        uint   `json:"id"`
		Email     string `json:"email"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
	}
	if err := json.Unmarshal(body, &user); err != nil {
		return nil, err
	}

	userInfo := &models.UserInfo{
		ID:    user.ID,
		Email: user.Email,
		Name:  fmt.Sprintf("%s %s", user.FirstName, user.LastName),
	}

	return userInfo, nil
}

func (s *OrderService) reduceProductStock(productID uint, quantity int) error {
	productServiceURL := os.Getenv("PRODUCT_SERVICE_URL")
	if productServiceURL == "" {
		productServiceURL = "http://localhost:8081" // Default for local development
	}

	reqBody := map[string]int{"quantity": quantity}
	reqBytes, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("PUT", fmt.Sprintf("%s/internal/products/%d/reduce-stock", productServiceURL, productID), 
		bytes.NewBuffer(reqBytes))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to reduce product stock: status %d", resp.StatusCode)
	}

	return nil
}
