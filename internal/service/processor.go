package service

import (
	"context"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"xml-parser-assignment/internal/apperrors"
	"xml-parser-assignment/internal/models"
	"xml-parser-assignment/internal/worker"
)

func (s *Service) Process(ctx context.Context, item worker.WorkItem) error {
	log := s.log.With().
		Str("job_id", item.JobID).
		Str("url", item.URL).
		Logger()

	_ = s.taskRepo.MarkStarted(ctx, item.TaskID)
	log.Info().Str("event", "task_started").Msg("")

	count, err := s.processWithRetry(ctx, item, log)
	if err != nil {
		_ = s.taskRepo.MarkFailed(ctx, item.TaskID, err.Error())
		_ = s.jobRepo.IncrementFailed(ctx, item.JobID)
		log.Error().Str("event", "task_failed").Err(err).Msg("")
		return nil
	}

	_ = s.taskRepo.MarkCompleted(ctx, item.TaskID, count)
	_ = s.jobRepo.IncrementCompleted(ctx, item.JobID)
	log.Info().Str("event", "task_completed").Int("records_extracted", count).Msg("")
	return nil
}

func (s *Service) processWithRetry(ctx context.Context, item worker.WorkItem, log zerolog.Logger) (int, error) {
	var lastErr error

	for attempt := 1; attempt <= s.cfg.MaxRetries; attempt++ {
		_ = s.taskRepo.IncrementAttempt(ctx, item.TaskID)

		count, err := s.attempt(ctx, item, log)
		if err == nil {
			return count, nil
		}

		lastErr = err

		if !apperrors.IsRetryable(err) {
			break
		}

		if attempt == s.cfg.MaxRetries {
			break
		}

		backoff := exponentialBackoff(attempt)
		log.Warn().
			Str("event", "task_retrying").
			Int("attempt", attempt).
			Int("max_attempts", s.cfg.MaxRetries).
			Dur("backoff", backoff).
			Err(err).
			Msg("")

		select {
		case <-time.After(backoff):
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}

	return 0, lastErr
}

func (s *Service) attempt(ctx context.Context, item worker.WorkItem, log zerolog.Logger) (int, error) {
	log.Info().Str("event", "fetch_started").Msg("")

	data, err := s.fetch(ctx, item.URL)
	if err != nil {
		log.Error().Str("event", "fetch_failed").Err(err).Msg("")
		return 0, err
	}

	articles, err := s.parser.Parse(data)
	if err != nil {
		log.Error().Str("event", "parse_failed").Err(err).Msg("")
		return 0, err
	}

	if len(articles) == 0 {
		return 0, nil
	}

	dbArticles := make([]*models.Article, len(articles))
	for i, a := range articles {
		dbArticles[i] = &models.Article{
			ID:          uuid.NewString(),
			JobID:       item.JobID,
			SourceURL:   item.URL,
			Title:       a.Title,
			Link:        a.Link,
			Author:      a.Author,
			PublishedAt: a.PublishedAt,
			Summary:     a.Summary,
		}
	}

	if err := s.articleRepo.BulkInsert(ctx, dbArticles); err != nil {
		return 0, err
	}

	log.Info().Str("event", "records_persisted").Int("count", len(dbArticles)).Msg("")
	return len(dbArticles), nil
}

func (s *Service) fetch(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, &apperrors.NetworkError{Cause: err}
	}
	req.Header.Set("User-Agent", "xml-feed-parser/1.0")
	req.Header.Set("Accept", "application/rss+xml, application/atom+xml, application/xml, text/xml, */*")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, &apperrors.NetworkError{Cause: err}
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, &apperrors.HTTPError{StatusCode: resp.StatusCode}
	}

	const maxBodyBytes = 10 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return nil, &apperrors.NetworkError{Cause: fmt.Errorf("read body: %w", err)}
	}
	return data, nil
}

// exponentialBackoff returns 2^(attempt-1) seconds plus up to 50% jitter.
// Jitter prevents thundering-herd when multiple workers retry the same host.
func exponentialBackoff(attempt int) time.Duration {
	base := time.Duration(1<<uint(attempt-1)) * time.Second
	jitter := time.Duration(rand.Int63n(int64(base)/2 + 1))
	return base + jitter
}
