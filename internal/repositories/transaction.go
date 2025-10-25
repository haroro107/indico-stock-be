package repositories

import (
	"database/sql"
	"fmt"
	"indico-be/internal/models"
	"time"
)

type TransactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) GetCountBetweenDates(from, to time.Time) (int64, error) {
	query := `SELECT COUNT(*) FROM transactions WHERE paid_at >= $1 AND paid_at <= $2 AND status = 'COMPLETED'`

	var count int64
	err := r.db.QueryRow(query, from, to).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count transactions: %w", err)
	}

	return count, nil
}

func (r *TransactionRepository) GetBatchBetweenDates(from, to time.Time, limit int, offset int) ([]models.Transaction, error) {
	query := `
		SELECT id, merchant_id, amount_cents, fee_cents, status, paid_at, created_at
		FROM transactions 
		WHERE paid_at >= $1 AND paid_at <= $2 AND status = 'COMPLETED'
		ORDER BY paid_at
		LIMIT $3 OFFSET $4
	`

	rows, err := r.db.Query(query, from, to, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query transactions: %w", err)
	}
	defer rows.Close()

	var transactions []models.Transaction
	for rows.Next() {
		var tx models.Transaction
		err := rows.Scan(
			&tx.ID,
			&tx.MerchantID,
			&tx.AmountCents,
			&tx.FeeCents,
			&tx.Status,
			&tx.PaidAt,
			&tx.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan transaction: %w", err)
		}
		transactions = append(transactions, tx)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating transactions: %w", err)
	}

	return transactions, nil
}
