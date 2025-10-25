package services

import (
	"context"
	"database/sql"
	"encoding/csv"
	"fmt"
	"indico-be/internal/models"
	"indico-be/internal/repositories"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"
)

type SettlementService struct {
	db              *sql.DB
	transactionRepo *repositories.TransactionRepository
	settlementRepo  *repositories.SettlementRepository
	jobRepo         *repositories.JobRepository
	workers         int
	batchSize       int
	fileBasePath    string
	jobQueue        chan models.SettlementJob
	cancelMap       map[string]chan bool
	mu              sync.RWMutex
}

func NewSettlementService(
	db *sql.DB,
	transactionRepo *repositories.TransactionRepository,
	settlementRepo *repositories.SettlementRepository,
	jobRepo *repositories.JobRepository,
	workers int,
	batchSize int,
	fileBasePath string,
) *SettlementService {
	service := &SettlementService{
		db:              db,
		transactionRepo: transactionRepo,
		settlementRepo:  settlementRepo,
		jobRepo:         jobRepo,
		workers:         workers,
		batchSize:       batchSize,
		fileBasePath:    fileBasePath,
		jobQueue:        make(chan models.SettlementJob, 100),
		cancelMap:       make(map[string]chan bool),
	}

	// Start workers
	for i := 0; i < workers; i++ {
		go service.worker(i)
	}

	return service
}

func (s *SettlementService) CreateSettlementJob(req models.CreateSettlementJobRequest) (*models.CreateJobResponse, error) {
	fromTime, err := time.Parse("2006-01-02", req.From)
	if err != nil {
		return nil, fmt.Errorf("invalid from date format: %w", err)
	}

	toTime, err := time.Parse("2006-01-02", req.To)
	if err != nil {
		return nil, fmt.Errorf("invalid to date format: %w", err)
	}

	// Add end of day to 'to' time
	toTime = toTime.Add(23*time.Hour + 59*time.Minute + 59*time.Second)

	jobID := uuid.New().String()
	job := &models.Job{
		ID:     jobID,
		Type:   "settlement",
		Status: "QUEUED",
		Parameters: map[string]interface{}{
			"from": req.From,
			"to":   req.To,
		},
	}

	err = s.jobRepo.Create(job)
	if err != nil {
		return nil, fmt.Errorf("failed to create job: %w", err)
	}

	// Create cancel channel for this job
	s.mu.Lock()
	cancelChan := make(chan bool, 1)
	s.cancelMap[jobID] = cancelChan
	s.mu.Unlock()

	// Queue the job
	settlementJob := models.SettlementJob{
		JobID:      jobID,
		From:       fromTime,
		To:         toTime,
		CancelChan: cancelChan,
	}

	select {
	case s.jobQueue <- settlementJob:
		// Job queued successfully
	default:
		return nil, fmt.Errorf("job queue is full")
	}

	return &models.CreateJobResponse{
		JobID:  jobID,
		Status: "QUEUED",
	}, nil
}

func (s *SettlementService) GetJob(jobID string) (*models.JobResponse, error) {
	job, err := s.jobRepo.GetByID(jobID)
	if err != nil {
		return nil, err
	}

	response := &models.JobResponse{
		JobID:     job.ID,
		Status:    job.Status,
		Progress:  job.Progress,
		Processed: job.Processed,
		Total:     job.Total,
	}

	if job.Status == "COMPLETED" && job.ResultPath != nil {
		downloadURL := fmt.Sprintf("/downloads/%s.csv", job.ID)
		response.DownloadURL = &downloadURL
	}

	return response, nil
}

func (s *SettlementService) CancelJob(jobID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if cancelChan, exists := s.cancelMap[jobID]; exists {
		select {
		case cancelChan <- true:
			// Cancel signal sent
		default:
			// Channel might be full or closed
		}
	}

	return s.jobRepo.MarkCancelled(jobID)
}

func (s *SettlementService) worker(workerID int) {
	for job := range s.jobQueue {
		s.processSettlementJob(job, workerID)
	}
}

func (s *SettlementService) processSettlementJob(job models.SettlementJob, workerID int) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Listen for cancellation in a separate goroutine
	go func() {
		select {
		case <-job.CancelChan:
			cancel()
		case <-ctx.Done():
			return
		}
	}()

	fmt.Printf("Worker %d starting job %s\n", workerID, job.JobID)

	// Mark job as started
	if err := s.jobRepo.MarkStarted(job.JobID); err != nil {
		fmt.Printf("Failed to mark job as started: %v\n", err)
		return
	}

	// Get total count
	total, err := s.transactionRepo.GetCountBetweenDates(job.From, job.To)
	if err != nil {
		s.jobRepo.MarkFailed(job.JobID, err.Error())
		return
	}

	// Update total count
	s.jobRepo.UpdateProgress(job.JobID, 0, 0, total)

	// Create CSV file
	filePath := filepath.Join(s.fileBasePath, fmt.Sprintf("%s.csv", job.JobID))
	if err := os.MkdirAll(s.fileBasePath, 0755); err != nil {
		s.jobRepo.MarkFailed(job.JobID, fmt.Errorf("failed to create directory: %w", err).Error())
		return
	}

	file, err := os.Create(filePath)
	if err != nil {
		s.jobRepo.MarkFailed(job.JobID, fmt.Errorf("failed to create CSV file: %w", err).Error())
		return
	}
	defer file.Close()

	csvWriter := csv.NewWriter(file)
	defer csvWriter.Flush()

	// Write CSV header
	csvWriter.Write([]string{"merchant_id", "date", "gross", "fee", "net", "txn_count"})

	// Process in batches
	var processed int64 = 0
	offset := 0
	settlementMap := make(map[string]*models.SettlementResult)
	uniqueRunID := uuid.New().String()

	for processed < total {
		// Check for cancellation
		select {
		case <-ctx.Done():
			s.jobRepo.MarkCancelled(job.JobID)
			s.cleanupJob(job.JobID)
			return
		default:
		}

		// Get batch
		transactions, err := s.transactionRepo.GetBatchBetweenDates(job.From, job.To, s.batchSize, offset)
		if err != nil {
			s.jobRepo.MarkFailed(job.JobID, err.Error())
			s.cleanupJob(job.JobID)
			return
		}

		if len(transactions) == 0 {
			break
		}

		// Process batch
		s.processBatch(transactions, settlementMap, uniqueRunID)

		processed += int64(len(transactions))
		offset += len(transactions)

		// Update progress
		progress := int((processed * 100) / total)
		s.jobRepo.UpdateProgress(job.JobID, progress, processed, total)
	}

	// Write settlements to CSV and database
	var settlements []models.SettlementResult
	for _, settlement := range settlementMap {
		settlements = append(settlements, *settlement)

		// Write to CSV
		csvWriter.Write([]string{
			settlement.MerchantID,
			settlement.Date.Format("2006-01-02"),
			strconv.FormatInt(settlement.GrossCents, 10),
			strconv.FormatInt(settlement.FeeCents, 10),
			strconv.FormatInt(settlement.NetCents, 10),
			strconv.Itoa(settlement.TxnCount),
		})
	}

	// Upsert settlements to database
	if err := s.settlementRepo.UpsertBatch(settlements); err != nil {
		s.jobRepo.MarkFailed(job.JobID, err.Error())
		s.cleanupJob(job.JobID)
		return
	}

	csvWriter.Flush()

	// Mark job as completed
	s.jobRepo.MarkCompleted(job.JobID, filePath)
	s.cleanupJob(job.JobID)

	fmt.Printf("Worker %d completed job %s, processed %d transactions\n", workerID, job.JobID, processed)
}

func (s *SettlementService) processBatch(transactions []models.Transaction, settlementMap map[string]*models.SettlementResult, uniqueRunID string) {
	for _, tx := range transactions {
		dateKey := tx.PaidAt.Format("2006-01-02")
		key := fmt.Sprintf("%s_%s", tx.MerchantID, dateKey)

		if settlement, exists := settlementMap[key]; exists {
			settlement.GrossCents += int64(tx.AmountCents)
			settlement.FeeCents += int64(tx.FeeCents)
			settlement.NetCents += int64(tx.AmountCents - tx.FeeCents)
			settlement.TxnCount++
		} else {
			date, _ := time.Parse("2006-01-02", dateKey)
			settlementMap[key] = &models.SettlementResult{
				MerchantID:  tx.MerchantID,
				Date:        date,
				GrossCents:  int64(tx.AmountCents),
				FeeCents:    int64(tx.FeeCents),
				NetCents:    int64(tx.AmountCents - tx.FeeCents),
				TxnCount:    1,
				UniqueRunID: uniqueRunID,
			}
		}
	}
}

func (s *SettlementService) cleanupJob(jobID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if cancelChan, exists := s.cancelMap[jobID]; exists {
		close(cancelChan)
		delete(s.cancelMap, jobID)
	}
}
