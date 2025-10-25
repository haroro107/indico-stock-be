package services

import (
	"database/sql"
	"fmt"
	"indico-be/internal/models"
	"indico-be/internal/repositories"

	"github.com/google/uuid"
)

type OrderService struct {
	db          *sql.DB
	productRepo *repositories.ProductRepository
	orderRepo   *repositories.OrderRepository
}

func NewOrderService(db *sql.DB, productRepo *repositories.ProductRepository, orderRepo *repositories.OrderRepository) *OrderService {
	return &OrderService{
		db:          db,
		productRepo: productRepo,
		orderRepo:   orderRepo,
	}
}

func (s *OrderService) CreateOrder(req models.CreateOrderRequest) (*models.CreateOrderResponse, error) {
	// Start transaction for atomic operation
	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback()

	// Decrement stock with optimistic locking
	product, err := s.productRepo.DecrementStockWithCheck(tx, req.ProductID, req.Quantity)
	if err != nil {
		return nil, err
	}

	// Calculate total price
	totalPrice := product.PriceCents * req.Quantity

	// Create order
	order := &models.Order{
		ID:              uuid.New().String(),
		ProductID:       req.ProductID,
		BuyerID:         req.BuyerID,
		Quantity:        req.Quantity,
		TotalPriceCents: totalPrice,
		Status:          "CONFIRMED",
	}

	err = s.orderRepo.Create(tx, order)
	if err != nil {
		return nil, err
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return &models.CreateOrderResponse{
		OrderID: order.ID,
		Message: "Order created successfully",
	}, nil
}

func (s *OrderService) GetOrder(orderID string) (*models.Order, error) {
	return s.orderRepo.GetByID(orderID)
}
