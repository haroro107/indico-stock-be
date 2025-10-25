package models

import (
	"time"
)

type Product struct {
	ID         int       `json:"id" db:"id"`
	Name       string    `json:"name" db:"name"`
	Stock      int       `json:"stock" db:"stock"`
	PriceCents int       `json:"price_cents" db:"price_cents"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

type Order struct {
	ID              string    `json:"id" db:"id"`
	ProductID       int       `json:"product_id" db:"product_id"`
	BuyerID         string    `json:"buyer_id" db:"buyer_id"`
	Quantity        int       `json:"quantity" db:"quantity"`
	TotalPriceCents int       `json:"total_price_cents" db:"total_price_cents"`
	Status          string    `json:"status" db:"status"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

type Transaction struct {
	ID          int       `json:"id" db:"id"`
	MerchantID  string    `json:"merchant_id" db:"merchant_id"`
	AmountCents int       `json:"amount_cents" db:"amount_cents"`
	FeeCents    int       `json:"fee_cents" db:"fee_cents"`
	Status      string    `json:"status" db:"status"`
	PaidAt      time.Time `json:"paid_at" db:"paid_at"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type Settlement struct {
	ID          string    `json:"id" db:"id"`
	MerchantID  string    `json:"merchant_id" db:"merchant_id"`
	Date        time.Time `json:"date" db:"date"`
	GrossCents  int64     `json:"gross_cents" db:"gross_cents"`
	FeeCents    int64     `json:"fee_cents" db:"fee_cents"`
	NetCents    int64     `json:"net_cents" db:"net_cents"`
	TxnCount    int       `json:"txn_count" db:"txn_count"`
	GeneratedAt time.Time `json:"generated_at" db:"generated_at"`
	UniqueRunID string    `json:"unique_run_id" db:"unique_run_id"`
}

type Job struct {
	ID           string                 `json:"id" db:"id"`
	Type         string                 `json:"type" db:"type"`
	Status       string                 `json:"status" db:"status"`
	Progress     int                    `json:"progress" db:"progress"`
	Processed    int64                  `json:"processed" db:"processed"`
	Total        int64                  `json:"total" db:"total"`
	ResultPath   *string                `json:"result_path,omitempty" db:"result_path"`
	ErrorMessage *string                `json:"error_message,omitempty" db:"error_message"`
	Parameters   map[string]interface{} `json:"parameters" db:"parameters"`
	CreatedAt    time.Time              `json:"created_at" db:"created_at"`
	StartedAt    *time.Time             `json:"started_at,omitempty" db:"started_at"`
	CompletedAt  *time.Time             `json:"completed_at,omitempty" db:"completed_at"`
	CancelledAt  *time.Time             `json:"cancelled_at,omitempty" db:"cancelled_at"`
}

// Request/Response DTOs
type CreateOrderRequest struct {
	ProductID int    `json:"product_id" binding:"required"`
	Quantity  int    `json:"quantity" binding:"required,min=1"`
	BuyerID   string `json:"buyer_id" binding:"required"`
}

type CreateOrderResponse struct {
	OrderID string `json:"order_id"`
	Message string `json:"message"`
}

type CreateSettlementJobRequest struct {
	From string `json:"from" binding:"required"`
	To   string `json:"to" binding:"required"`
}

type CreateJobResponse struct {
	JobID  string `json:"job_id"`
	Status string `json:"status"`
}

type JobResponse struct {
	JobID       string  `json:"job_id"`
	Status      string  `json:"status"`
	Progress    int     `json:"progress"`
	Processed   int64   `json:"processed"`
	Total       int64   `json:"total"`
	DownloadURL *string `json:"download_url,omitempty"`
}

// Job processing
type SettlementJob struct {
	JobID      string
	From       time.Time
	To         time.Time
	CancelChan chan bool
}

type SettlementBatch struct {
	Transactions []Transaction
	BatchID      int
}

type SettlementResult struct {
	MerchantID  string
	Date        time.Time
	GrossCents  int64
	FeeCents    int64
	NetCents    int64
	TxnCount    int
	UniqueRunID string
}
