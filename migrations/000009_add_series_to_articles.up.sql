ALTER TABLE articles
    ADD COLUMN series_id       INT UNSIGNED NULL,
    ADD COLUMN series_position SMALLINT     NULL,
    ADD CONSTRAINT fk_articles_series
        FOREIGN KEY (series_id) REFERENCES series(id) ON DELETE SET NULL;

CREATE INDEX idx_articles_series_id ON articles(series_id);
