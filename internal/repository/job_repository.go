package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"xml-parser-assignment/internal/models"
)

type JobRepository interface {
	Create(ctx context.Context, job *models.Job) error
	GetByID(ctx context.Context, id string) (*models.Job, error)
	MarkStarted(ctx context.Context, id string) error
	MarkCompleted(ctx context.Context, id string) error
	IncrementCompleted(ctx context.Context, id string) error
	IncrementFailed(ctx context.Context, id string) error
}

type jobRepository struct {
	db *sqlx.DB
}

func NewJobRepository(db *sqlx.DB) JobRepository {
	return &jobRepository{db: db}
}

func (r *jobRepository) Create(ctx context.Context, job *models.Job) error {
	const q = `
		INSERT INTO jobs (id, status, total_urls, completed_urls, failed_urls, created_at)
		VALUES (:id, :status, :total_urls, :completed_urls, :failed_urls, :created_at)`
	if _, err := r.db.NamedExecContext(ctx, q, job); err != nil {
		return fmt.Errorf("create job: %w", err)
	}
	return nil
}

func (r *jobRepository) GetByID(ctx context.Context, id string) (*models.Job, error) {
	var job models.Job
	if err := r.db.GetContext(ctx, &job, `SELECT * FROM jobs WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("get job %s: %w", id, err)
	}
	return &job, nil
}

func (r *jobRepository) MarkStarted(ctx context.Context, id string) error {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx,
		`UPDATE jobs SET status = ?, started_at = ? WHERE id = ?`,
		models.JobStatusRunning, now, id)
	return err
}

func (r *jobRepository) MarkCompleted(ctx context.Context, id string) error {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx,
		`UPDATE jobs SET status = ?, completed_at = ? WHERE id = ?`,
		models.JobStatusCompleted, now, id)
	return err
}

// Atomic increments ensure concurrent workers never lose an update.
func (r *jobRepository) IncrementCompleted(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE jobs SET completed_urls = completed_urls + 1 WHERE id = ?`, id)
	return err
}

func (r *jobRepository) IncrementFailed(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE jobs SET failed_urls = failed_urls + 1 WHERE id = ?`, id)
	return err
}
