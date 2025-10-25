package repositories

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"indico-be/internal/models"
)

type JobRepository struct {
	db *sql.DB
}

func NewJobRepository(db *sql.DB) *JobRepository {
	return &JobRepository{db: db}
}

func (r *JobRepository) Create(job *models.Job) error {
	parametersJSON, err := json.Marshal(job.Parameters)
	if err != nil {
		return fmt.Errorf("failed to marshal job parameters: %w", err)
	}

	query := `
		INSERT INTO jobs (id, type, status, parameters)
		VALUES ($1, $2, $3, $4)
	`

	_, err = r.db.Exec(query, job.ID, job.Type, job.Status, parametersJSON)
	if err != nil {
		return fmt.Errorf("failed to create job: %w", err)
	}

	return nil
}

func (r *JobRepository) GetByID(id string) (*models.Job, error) {
	query := `
		SELECT id, type, status, progress, processed, total, result_path, error_message, 
		       parameters, created_at, started_at, completed_at, cancelled_at
		FROM jobs WHERE id = $1
	`

	job := &models.Job{}
	var parametersJSON []byte

	err := r.db.QueryRow(query, id).Scan(
		&job.ID,
		&job.Type,
		&job.Status,
		&job.Progress,
		&job.Processed,
		&job.Total,
		&job.ResultPath,
		&job.ErrorMessage,
		&parametersJSON,
		&job.CreatedAt,
		&job.StartedAt,
		&job.CompletedAt,
		&job.CancelledAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("job with id %s not found", id)
		}
		return nil, fmt.Errorf("failed to get job: %w", err)
	}

	if err := json.Unmarshal(parametersJSON, &job.Parameters); err != nil {
		return nil, fmt.Errorf("failed to unmarshal job parameters: %w", err)
	}

	return job, nil
}

func (r *JobRepository) UpdateStatus(id string, status string) error {
	query := `UPDATE jobs SET status = $1, updated_at = NOW() WHERE id = $2`
	_, err := r.db.Exec(query, status, id)
	if err != nil {
		return fmt.Errorf("failed to update job status: %w", err)
	}
	return nil
}

func (r *JobRepository) UpdateProgress(id string, progress int, processed int64, total int64) error {
	query := `UPDATE jobs SET progress = $1, processed = $2, total = $3 WHERE id = $4`
	_, err := r.db.Exec(query, progress, processed, total, id)
	if err != nil {
		return fmt.Errorf("failed to update job progress: %w", err)
	}
	return nil
}

func (r *JobRepository) MarkStarted(id string) error {
	query := `UPDATE jobs SET status = 'RUNNING', started_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to mark job as started: %w", err)
	}
	return nil
}

func (r *JobRepository) MarkCompleted(id string, resultPath string) error {
	query := `UPDATE jobs SET status = 'COMPLETED', result_path = $1, completed_at = NOW() WHERE id = $2`
	_, err := r.db.Exec(query, resultPath, id)
	if err != nil {
		return fmt.Errorf("failed to mark job as completed: %w", err)
	}
	return nil
}

func (r *JobRepository) MarkFailed(id string, errorMsg string) error {
	query := `UPDATE jobs SET status = 'FAILED', error_message = $1, completed_at = NOW() WHERE id = $2`
	_, err := r.db.Exec(query, errorMsg, id)
	if err != nil {
		return fmt.Errorf("failed to mark job as failed: %w", err)
	}
	return nil
}

func (r *JobRepository) MarkCancelled(id string) error {
	query := `UPDATE jobs SET status = 'CANCELLED', cancelled_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to mark job as cancelled: %w", err)
	}
	return nil
}
