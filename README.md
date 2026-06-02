# XML Feed Parser

Concurrent XML parsing pipeline in Go. Fetches 101 RSS/Atom/YouTube feeds in parallel, parses articles, persists them to MySQL, and exposes job APIs to trigger runs and track progress.

**Input:** The source list had 107 URL entries — 62 YouTube channel feeds and 39 general RSS/Atom feeds, with 6 duplicates. The application deduplicates at the slice level, processing 101 unique URLs per job.

---

## Architecture

```
Client
  │
  ▼
POST /jobs
  │
  ▼
Job Service ──── Create Job + Task records (101 URLs) ──── MySQL
  │
  ▼
Background Dispatcher
  │
  ▼
Buffered Channel
  │
  ▼
Worker Pool (N goroutines)
  ├─ Fetch XML over HTTP
  ├─ Parse RSS / Atom / YouTube Feed
  ├─ Persist Articles
  └─ Update Task Status
  │
  ▼
MySQL
```

`POST /jobs` returns immediately with a `job_id`. A background goroutine dispatches all URLs into a bounded worker pool and blocks until every task finishes.

---

## How to Run

### Docker

```bash
docker-compose up --build
```

`--build` is required on first run to compile the Go binary inside the container. Subsequent runs can use `docker-compose up`. MySQL starts first, app waits for the healthcheck, migrations run automatically, server starts on `:8080`. No manual setup needed.

```bash
curl -X POST http://localhost:8080/jobs               # start a job
curl http://localhost:8080/jobs/<job_id>              # check status
curl http://localhost:8080/jobs/<job_id>/tasks        # per-URL breakdown
```

### Local

```bash
brew install mysql && brew services start mysql
mysql -u root -e "CREATE DATABASE xml_parser;"

export DB_HOST=localhost DB_PORT=3306 DB_USER=root DB_PASSWORD="" \
       DB_NAME=xml_parser SERVER_PORT=8080 WORKER_COUNT=10 \
       FETCH_TIMEOUT_SECONDS=30 MAX_RETRIES=3

go run ./cmd/server
```

### Tests

```bash
go test ./...
```

---

## Design Decisions

### Concurrency — Bounded Worker Pool

Fixed pool of `WORKER_COUNT` goroutines (default 10) consuming from a shared buffered channel. A `sync.WaitGroup` tracks per-job completion without polling.

One goroutine per URL is the obvious first approach but doesn't hold up: no back-pressure, unbounded memory growth, MySQL connection spikes. A pool caps resource usage at a fixed ceiling regardless of input size. Increasing throughput is a config change (`WORKER_COUNT=25`), not a code change.

### Queue — In-Process Channel

Buffered channel instead of Redis, Kafka, or RabbitMQ. Go channels give you producer-consumer semantics with zero infrastructure overhead. An external queue adds a new failure mode and ops surface for a problem the language solves natively. The right time to introduce one is when you need horizontal scaling across multiple app instances — not before.

### Retry Strategy

Up to `MAX_RETRIES` attempts (default 3) with exponential backoff and jitter per worker.

- **Retried**: network errors, timeouts, 5xx responses
- **Not retried**: 4xx responses, malformed XML — same request will produce the same failure

Jitter (up to 50% of base delay) prevents thundering-herd when multiple workers hit the same failing host simultaneously.

### Logging — zerolog, JSON to stdout

Every log line carries `job_id`, `url`, `event`, `level`, `time`. Structured so you can grep by job, pipe to any aggregator, or read raw. Key events: `job_started`, `task_started`, `fetch_started`, `fetch_failed`, `parse_failed`, `records_persisted`, `task_completed`, `job_completed`. Chose zerolog for zero-allocation hot path and clean child-logger API for attaching per-task context.

---

## Tradeoffs

**Hardcoded feed list.** `POST /jobs` always processes the same 101 URLs. Accepting a dynamic list requires validation and per-job URL storage — descoped to keep focus on the concurrency model.

**No duplicate detection.** Two consecutive jobs insert duplicate articles. Fix is a unique index on `(source_url, link)` and `INSERT ... ON DUPLICATE KEY UPDATE`. Skipped to keep the schema simple.

**Best-effort status updates.** Article inserts and task-status updates are not wrapped in a transaction. In a failure scenario, articles land in the DB but the task still shows the wrong status. The transactional fix adds locking and complexity — I took the tradeoff since data integrity matters more than status accuracy here.

**No pagination on `/tasks`.** Returns all rows in one response. Fine at 101 URLs, becomes a problem earlier than you'd expect at 10x.

---

## Scale Analysis

### 10x — 1,000 URLs

Works with `WORKER_COUNT=25` and two code changes: batch task creation into groups of 500 rows (current single-INSERT becomes risky against `max_allowed_packet`), and add `LIMIT/OFFSET` to `/tasks`. No architectural change needed.

### 100x — 10,000 URLs

Three things break specifically:

**1. MySQL write throughput.** 10k URLs × ~20 articles = ~200k inserts per job. Concurrent batch inserts from 25+ workers will saturate InnoDB's write buffer on a single node. Needs either write replicas with async fan-out or partitioning articles by `job_id`.

**2. `/tasks` is unusable.** 10,000 rows in one HTTP response will OOM clients. Pagination is mandatory before you get here.

**3. In-memory dispatcher doesn't survive restarts.** The dispatcher goroutine holds all task state in memory and blocks for potentially hours. A restart loses everything in-flight. Needs a persistent work queue (Redis Streams, database-backed queue, or Kafka) so dispatching is stateless and restartable across instances.

---

## Demo

```bash
curl -X POST http://localhost:8080/jobs
```

```json
{
  "job_id": "f94ae4f6-7ce1-48bf-883d-dd1bb61a8354"
}
```

```bash
curl http://localhost:8080/jobs/f94ae4f6-7ce1-48bf-883d-dd1bb61a8354
```

```json
{
  "job_id": "f94ae4f6-7ce1-48bf-883d-dd1bb61a8354",
  "status": "completed",
  "total_urls": 101,
  "completed": 101,
  "failed": 0,
  "in_progress": 0,
  "pending": 0,
  "elapsed_seconds": 6
}
```

101 feeds processed, 0 failures, completed in ~6 seconds.
