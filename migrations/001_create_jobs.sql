CREATE TABLE IF NOT EXISTS jobs (
    id             VARCHAR(36)                                        NOT NULL,
    status         ENUM('pending', 'running', 'completed', 'failed') NOT NULL DEFAULT 'pending',
    total_urls     INT                                                NOT NULL DEFAULT 0,
    completed_urls INT                                                NOT NULL DEFAULT 0,
    failed_urls    INT                                                NOT NULL DEFAULT 0,
    started_at     DATETIME                                           NULL,
    completed_at   DATETIME                                           NULL,
    created_at     DATETIME                                           NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id)
) ENGINE = InnoDB
  DEFAULT CHARSET = utf8mb4
  COLLATE = utf8mb4_unicode_ci;
