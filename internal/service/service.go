package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"xml-parser-assignment/internal/config"
	"xml-parser-assignment/internal/models"
	"xml-parser-assignment/internal/parser"
	"xml-parser-assignment/internal/repository"
	"xml-parser-assignment/internal/worker"
)

var ErrNotFound = errors.New("not found")

// dispatcher is a local interface to avoid coupling Service to *worker.Dispatcher directly.
type dispatcher interface {
	Dispatch(ctx context.Context, jobID string, tasks []worker.DispatchTask) error
}

type Service struct {
	jobRepo     repository.JobRepository
	taskRepo    repository.TaskRepository
	articleRepo repository.ArticleRepository
	disp        dispatcher
	httpClient  *http.Client
	parser      parser.Parser
	cfg         *config.Config
	log         zerolog.Logger
}

func New(
	jobRepo repository.JobRepository,
	taskRepo repository.TaskRepository,
	articleRepo repository.ArticleRepository,
	cfg *config.Config,
	log zerolog.Logger,
) *Service {
	return &Service{
		jobRepo:     jobRepo,
		taskRepo:    taskRepo,
		articleRepo: articleRepo,
		httpClient:  &http.Client{Timeout: cfg.FetchTimeout},
		parser:      parser.New(),
		cfg:         cfg,
		log:         log,
	}
}

// SetDispatcher is called once at startup after the pool is built, breaking
// the construction cycle: Service needs Dispatcher, Dispatcher needs Pool,
// Pool needs Service as its Processor.
func (s *Service) SetDispatcher(d dispatcher) { s.disp = d }

func (s *Service) CreateJob(ctx context.Context) (*models.Job, error) {
	now := time.Now().UTC()
	job := &models.Job{
		ID:        uuid.NewString(),
		Status:    models.JobStatusPending,
		TotalURLs: len(predefinedURLs),
		CreatedAt: now,
	}

	tasks := make([]*models.Task, len(predefinedURLs))
	for i, u := range predefinedURLs {
		tasks[i] = &models.Task{
			ID:     uuid.NewString(),
			JobID:  job.ID,
			URL:    u,
			Status: models.TaskStatusPending,
		}
	}

	if err := s.jobRepo.Create(ctx, job); err != nil {
		return nil, fmt.Errorf("persist job: %w", err)
	}
	if err := s.taskRepo.BulkCreate(ctx, tasks); err != nil {
		return nil, fmt.Errorf("persist tasks: %w", err)
	}

	// Use context.Background so processing continues after the request returns.
	go s.runJob(job.ID, tasks)

	return job, nil
}

func (s *Service) runJob(jobID string, tasks []*models.Task) {
	ctx := context.Background()
	log := s.log.With().Str("job_id", jobID).Logger()

	_ = s.jobRepo.MarkStarted(ctx, jobID)
	log.Info().Str("event", "job_started").Int("total_urls", len(tasks)).Msg("")

	dispTasks := make([]worker.DispatchTask, len(tasks))
	for i, t := range tasks {
		dispTasks[i] = worker.DispatchTask{ID: t.ID, URL: t.URL}
	}

	_ = s.disp.Dispatch(ctx, jobID, dispTasks)

	_ = s.jobRepo.MarkCompleted(ctx, jobID)
	log.Info().Str("event", "job_completed").Msg("")
}

type JobResponse struct {
	JobID          string  `json:"job_id"`
	Status         string  `json:"status"`
	TotalURLs      int     `json:"total_urls"`
	Completed      int     `json:"completed"`
	Failed         int     `json:"failed"`
	InProgress     int     `json:"in_progress"`
	Pending        int     `json:"pending"`
	ElapsedSeconds float64 `json:"elapsed_seconds"`
}

func (s *Service) GetJob(ctx context.Context, id string) (*JobResponse, error) {
	job, err := s.jobRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	counts, err := s.taskRepo.CountByJobID(ctx, id)
	if err != nil {
		return nil, err
	}

	var elapsed float64
	if job.StartedAt != nil {
		end := time.Now().UTC()
		if job.CompletedAt != nil {
			end = *job.CompletedAt
		}
		elapsed = end.Sub(*job.StartedAt).Seconds()
	}

	return &JobResponse{
		JobID:          job.ID,
		Status:         string(job.Status),
		TotalURLs:      job.TotalURLs,
		Completed:      counts.Completed,
		Failed:         counts.Failed,
		InProgress:     counts.Running,
		Pending:        counts.Pending,
		ElapsedSeconds: elapsed,
	}, nil
}

type TaskResponse struct {
	URL              string `json:"url"`
	Status           string `json:"status"`
	Error            string `json:"error,omitempty"`
	RecordsExtracted int    `json:"records_extracted"`
}

func (s *Service) GetJobTasks(ctx context.Context, jobID string) ([]TaskResponse, error) {
	if _, err := s.jobRepo.GetByID(ctx, jobID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	tasks, err := s.taskRepo.GetByJobID(ctx, jobID)
	if err != nil {
		return nil, err
	}

	resp := make([]TaskResponse, len(tasks))
	for i, t := range tasks {
		r := TaskResponse{
			URL:              t.URL,
			Status:           string(t.Status),
			RecordsExtracted: t.RecordsExtracted,
		}
		if t.ErrorMessage != nil {
			r.Error = *t.ErrorMessage
		}
		resp[i] = r
	}
	return resp, nil
}
