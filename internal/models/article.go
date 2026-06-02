package models

import "time"

type Article struct {
	ID          string     `db:"id"           json:"id"`
	JobID       string     `db:"job_id"       json:"job_id"`
	SourceURL   string     `db:"source_url"   json:"source_url"`
	Title       string     `db:"title"        json:"title"`
	Link        string     `db:"link"         json:"link"`
	Author      string     `db:"author"       json:"author"`
	PublishedAt *time.Time `db:"published_at" json:"published_at"`
	Summary     string     `db:"summary"      json:"summary"`
	CreatedAt   time.Time  `db:"created_at"   json:"created_at"`
}
