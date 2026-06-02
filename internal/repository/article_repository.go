package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"xml-parser-assignment/internal/models"
)

type ArticleRepository interface {
	BulkInsert(ctx context.Context, articles []*models.Article) error
}

type articleRepository struct {
	db *sqlx.DB
}

func NewArticleRepository(db *sqlx.DB) ArticleRepository {
	return &articleRepository{db: db}
}

const articleInsertBatchSize = 100

func (r *articleRepository) BulkInsert(ctx context.Context, articles []*models.Article) error {
	if len(articles) == 0 {
		return nil
	}

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck

	for i := 0; i < len(articles); i += articleInsertBatchSize {
		end := i + articleInsertBatchSize
		if end > len(articles) {
			end = len(articles)
		}
		if err := insertArticleBatch(ctx, tx, articles[i:end]); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func insertArticleBatch(ctx context.Context, tx *sqlx.Tx, batch []*models.Article) error {
	const cols = "(id, job_id, source_url, title, link, author, published_at, summary, created_at)"
	placeholders := make([]string, len(batch))
	args := make([]interface{}, 0, len(batch)*9)

	for i, a := range batch {
		placeholders[i] = "(?, ?, ?, ?, ?, ?, ?, ?, ?)"
		args = append(args,
			a.ID, a.JobID, a.SourceURL, a.Title, a.Link, a.Author,
			nullableTime(a.PublishedAt), a.Summary, time.Now().UTC(),
		)
	}

	q := fmt.Sprintf("INSERT INTO articles %s VALUES %s", cols, strings.Join(placeholders, ","))
	if _, err := tx.ExecContext(ctx, q, args...); err != nil {
		return fmt.Errorf("insert article batch: %w", err)
	}
	return nil
}

// nullableTime returns nil when t is nil so MySQL stores NULL instead of a zero DATETIME.
func nullableTime(t *time.Time) interface{} {
	if t == nil {
		return nil
	}
	return *t
}
