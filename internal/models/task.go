package models

import "time"

type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "pending"
	TaskStatusRunning   TaskStatus = "running"
	TaskStatusCompleted TaskStatus = "completed"
	TaskStatusFailed    TaskStatus = "failed"
)

type Task struct {
	ID               string     `db:"id"                json:"id"`
	JobID            string     `db:"job_id"            json:"job_id"`
	URL              string     `db:"url"               json:"url"`
	Status           TaskStatus `db:"status"            json:"status"`
	AttemptCount     int        `db:"attempt_count"     json:"attempt_count"`
	ErrorMessage     *string    `db:"error_message"     json:"error,omitempty"`
	RecordsExtracted int        `db:"records_extracted" json:"records_extracted"`
	StartedAt        *time.Time `db:"started_at"        json:"started_at"`
	CompletedAt      *time.Time `db:"completed_at"      json:"completed_at"`
}
