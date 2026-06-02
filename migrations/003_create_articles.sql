CREATE TABLE IF NOT EXISTS articles (
    id           VARCHAR(36)   NOT NULL,
    job_id       VARCHAR(36)   NOT NULL,
    source_url   VARCHAR(2048) NOT NULL,
    title        TEXT          NOT NULL,
    link         VARCHAR(2048) NOT NULL,
    author       VARCHAR(512)  NOT NULL DEFAULT '',
    published_at DATETIME      NULL,
    summary      MEDIUMTEXT    NOT NULL,
    created_at   DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    INDEX idx_articles_job_id (job_id),
    CONSTRAINT fk_articles_job_id FOREIGN KEY (job_id)
        REFERENCES jobs (id) ON DELETE CASCADE
) ENGINE = InnoDB
  DEFAULT CHARSET = utf8mb4
  COLLATE = utf8mb4_unicode_ci;
