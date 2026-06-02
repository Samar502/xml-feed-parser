package models

import "time"

type JobStatus string

const (
	JobStatusPending   JobStatus = "pending"
	JobStatusRunning   JobStatus = "running"
	JobStatusCompleted JobStatus = "completed"
	JobStatusFailed    JobStatus = "failed"
)

type Job struct {
	ID            string     `db:"id"             json:"job_id"`
	Status        JobStatus  `db:"status"         json:"status"`
	TotalURLs     int        `db:"total_urls"     json:"total_urls"`
	CompletedURLs int        `db:"completed_urls" json:"completed_urls"`
	FailedURLs    int        `db:"failed_urls"    json:"failed_urls"`
	StartedAt     *time.Time `db:"started_at"     json:"started_at"`
	CompletedAt   *time.Time `db:"completed_at"   json:"completed_at"`
	CreatedAt     time.Time  `db:"created_at"     json:"created_at"`
}
