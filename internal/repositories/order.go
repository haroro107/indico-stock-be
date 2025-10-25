package repositories

import (
	"database/sql"
	"fmt"
	"indico-be/internal/models"
)

type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) Create(tx *sql.Tx, order *models.Order) error {
	query := `
		INSERT INTO orders (id, product_id, buyer_id, quantity, total_price_cents, status)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := tx.Exec(query,
		order.ID,
		order.ProductID,
		order.BuyerID,
		order.Quantity,
		order.TotalPriceCents,
		order.Status,
	)

	if err != nil {
		return fmt.Errorf("failed to create order: %w", err)
	}

	return nil
}

func (r *OrderRepository) GetByID(id string) (*models.Order, error) {
	query := `
		SELECT id, product_id, buyer_id, quantity, total_price_cents, status, created_at, updated_at
		FROM orders WHERE id = $1
	`

	order := &models.Order{}
	err := r.db.QueryRow(query, id).Scan(
		&order.ID,
		&order.ProductID,
		&order.BuyerID,
		&order.Quantity,
		&order.TotalPriceCents,
		&order.Status,
		&order.CreatedAt,
		&order.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("order with id %s not found", id)
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	return order, nil
}
