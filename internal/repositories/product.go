package repositories

import (
	"database/sql"
	"fmt"
	"indico-be/internal/models"
)

type ProductRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) GetByID(id int) (*models.Product, error) {
	query := `SELECT id, name, stock, price_cents, created_at, updated_at FROM products WHERE id = $1`

	product := &models.Product{}
	err := r.db.QueryRow(query, id).Scan(
		&product.ID,
		&product.Name,
		&product.Stock,
		&product.PriceCents,
		&product.CreatedAt,
		&product.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("product with id %d not found", id)
		}
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	return product, nil
}

func (r *ProductRepository) UpdateStock(tx *sql.Tx, productID int, newStock int) error {
	query := `UPDATE products SET stock = $1, updated_at = NOW() WHERE id = $2`

	_, err := tx.Exec(query, newStock, productID)
	if err != nil {
		return fmt.Errorf("failed to update product stock: %w", err)
	}

	return nil
}

func (r *ProductRepository) DecrementStockWithCheck(tx *sql.Tx, productID int, quantity int) (*models.Product, error) {
	// Lock the row and get current stock
	query := `SELECT id, name, stock, price_cents, created_at, updated_at FROM products WHERE id = $1 FOR UPDATE`

	product := &models.Product{}
	err := tx.QueryRow(query, productID).Scan(
		&product.ID,
		&product.Name,
		&product.Stock,
		&product.PriceCents,
		&product.CreatedAt,
		&product.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("product with id %d not found", productID)
		}
		return nil, fmt.Errorf("failed to get product for stock update: %w", err)
	}

	// Check if stock is sufficient
	if product.Stock < quantity {
		return nil, fmt.Errorf("OUT_OF_STOCK: available stock (%d) is less than requested quantity (%d)", product.Stock, quantity)
	}

	// Update stock
	newStock := product.Stock - quantity
	updateQuery := `UPDATE products SET stock = $1, updated_at = NOW() WHERE id = $2`
	_, err = tx.Exec(updateQuery, newStock, productID)
	if err != nil {
		return nil, fmt.Errorf("failed to update product stock: %w", err)
	}

	product.Stock = newStock
	return product, nil
}
