ALTER TABLE articles
    ADD COLUMN view_count BIGINT NOT NULL DEFAULT 0;

CREATE TABLE IF NOT EXISTS article_view_daily (
    article_id  INTEGER NOT NULL,
    view_date   DATE NOT NULL,
    view_count  BIGINT NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (article_id, view_date),
    CONSTRAINT fk_article_view_daily_article
        FOREIGN KEY (article_id) REFERENCES articles(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS article_view_dedupe (
    article_id      INTEGER NOT NULL,
    visitor_hash    CHAR(64) NOT NULL,
    last_viewed_at  TIMESTAMPTZ NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (article_id, visitor_hash),
    CONSTRAINT fk_article_view_dedupe_article
        FOREIGN KEY (article_id) REFERENCES articles(id) ON DELETE CASCADE
);
