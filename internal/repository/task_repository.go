package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"xml-parser-assignment/internal/models"
)

type TaskStatusCounts struct {
	Pending   int `db:"pending"`
	Running   int `db:"running"`
	Completed int `db:"completed"`
	Failed    int `db:"failed"`
}

type TaskRepository interface {
	BulkCreate(ctx context.Context, tasks []*models.Task) error
	GetByJobID(ctx context.Context, jobID string) ([]*models.Task, error)
	CountByJobID(ctx context.Context, jobID string) (TaskStatusCounts, error)
	MarkStarted(ctx context.Context, id string) error
	MarkCompleted(ctx context.Context, id string, recordsExtracted int) error
	MarkFailed(ctx context.Context, id string, errMsg string) error
	IncrementAttempt(ctx context.Context, id string) error
}

type taskRepository struct {
	db *sqlx.DB
}

func NewTaskRepository(db *sqlx.DB) TaskRepository {
	return &taskRepository{db: db}
}

func (r *taskRepository) BulkCreate(ctx context.Context, tasks []*models.Task) error {
	if len(tasks) == 0 {
		return nil
	}

	placeholders := make([]string, len(tasks))
	args := make([]interface{}, 0, len(tasks)*5)
	for i, t := range tasks {
		placeholders[i] = "(?, ?, ?, ?, ?)"
		args = append(args, t.ID, t.JobID, t.URL, t.Status, t.AttemptCount)
	}

	q := fmt.Sprintf(
		"INSERT INTO tasks (id, job_id, url, status, attempt_count) VALUES %s",
		strings.Join(placeholders, ","),
	)
	if _, err := r.db.ExecContext(ctx, q, args...); err != nil {
		return fmt.Errorf("bulk create tasks: %w", err)
	}
	return nil
}

func (r *taskRepository) GetByJobID(ctx context.Context, jobID string) ([]*models.Task, error) {
	var tasks []*models.Task
	if err := r.db.SelectContext(ctx, &tasks,
		`SELECT * FROM tasks WHERE job_id = ? ORDER BY id`, jobID); err != nil {
		return nil, fmt.Errorf("get tasks for job %s: %w", jobID, err)
	}
	return tasks, nil
}

func (r *taskRepository) MarkStarted(ctx context.Context, id string) error {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx,
		`UPDATE tasks SET status = ?, started_at = ? WHERE id = ?`,
		models.TaskStatusRunning, now, id)
	return err
}

func (r *taskRepository) MarkCompleted(ctx context.Context, id string, recordsExtracted int) error {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx,
		`UPDATE tasks SET status = ?, completed_at = ?, records_extracted = ? WHERE id = ?`,
		models.TaskStatusCompleted, now, recordsExtracted, id)
	return err
}

func (r *taskRepository) MarkFailed(ctx context.Context, id string, errMsg string) error {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx,
		`UPDATE tasks SET status = ?, completed_at = ?, error_message = ? WHERE id = ?`,
		models.TaskStatusFailed, now, errMsg, id)
	return err
}

func (r *taskRepository) IncrementAttempt(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE tasks SET attempt_count = attempt_count + 1 WHERE id = ?`, id)
	return err
}

func (r *taskRepository) CountByJobID(ctx context.Context, jobID string) (TaskStatusCounts, error) {
	const q = `
		SELECT
			COALESCE(SUM(CASE WHEN status = 'pending'   THEN 1 ELSE 0 END), 0) AS pending,
			COALESCE(SUM(CASE WHEN status = 'running'   THEN 1 ELSE 0 END), 0) AS running,
			COALESCE(SUM(CASE WHEN status = 'completed' THEN 1 ELSE 0 END), 0) AS completed,
			COALESCE(SUM(CASE WHEN status = 'failed'    THEN 1 ELSE 0 END), 0) AS failed
		FROM tasks
		WHERE job_id = ?`
	var counts TaskStatusCounts
	if err := r.db.GetContext(ctx, &counts, q, jobID); err != nil {
		return TaskStatusCounts{}, fmt.Errorf("count tasks for job %s: %w", jobID, err)
	}
	return counts, nil
}
