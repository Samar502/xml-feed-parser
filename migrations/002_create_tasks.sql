CREATE TABLE IF NOT EXISTS tasks (
    id                VARCHAR(36)                                        NOT NULL,
    job_id            VARCHAR(36)                                        NOT NULL,
    url               VARCHAR(2048)                                      NOT NULL,
    status            ENUM('pending', 'running', 'completed', 'failed') NOT NULL DEFAULT 'pending',
    attempt_count     INT                                                NOT NULL DEFAULT 0,
    error_message     TEXT                                               NULL,
    records_extracted INT                                                NOT NULL DEFAULT 0,
    started_at        DATETIME                                           NULL,
    completed_at      DATETIME                                           NULL,
    PRIMARY KEY (id),
    INDEX idx_tasks_job_id (job_id),
    CONSTRAINT fk_tasks_job_id FOREIGN KEY (job_id)
        REFERENCES jobs (id) ON DELETE CASCADE
) ENGINE = InnoDB
  DEFAULT CHARSET = utf8mb4
  COLLATE = utf8mb4_unicode_ci;
