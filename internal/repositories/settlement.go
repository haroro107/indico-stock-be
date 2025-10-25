package repositories

import (
	"database/sql"
	"fmt"
	"indico-be/internal/models"
)

type SettlementRepository struct {
	db *sql.DB
}

func NewSettlementRepository(db *sql.DB) *SettlementRepository {
	return &SettlementRepository{db: db}
}

func (r *SettlementRepository) UpsertBatch(settlements []models.SettlementResult) error {
	if len(settlements) == 0 {
		return nil
	}

	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	for _, settlement := range settlements {
		query := `
			INSERT INTO settlements (merchant_id, date, gross_cents, fee_cents, net_cents, txn_count, unique_run_id)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (merchant_id, date)
			DO UPDATE SET
				gross_cents = settlements.gross_cents + EXCLUDED.gross_cents,
				fee_cents = settlements.fee_cents + EXCLUDED.fee_cents,
				net_cents = settlements.net_cents + EXCLUDED.net_cents,
				txn_count = settlements.txn_count + EXCLUDED.txn_count,
				generated_at = NOW(),
				unique_run_id = EXCLUDED.unique_run_id
		`

		_, err = tx.Exec(query,
			settlement.MerchantID,
			settlement.Date,
			settlement.GrossCents,
			settlement.FeeCents,
			settlement.NetCents,
			settlement.TxnCount,
			settlement.UniqueRunID,
		)

		if err != nil {
			return fmt.Errorf("failed to upsert settlement: %w", err)
		}
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit settlement batch: %w", err)
	}

	return nil
}
