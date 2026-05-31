ALTER TABLE articles
    DROP FOREIGN KEY fk_articles_series,
    DROP INDEX idx_articles_series_id,
    DROP COLUMN series_id,
    DROP COLUMN series_position;
