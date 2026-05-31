ALTER TABLE articles DROP CONSTRAINT IF EXISTS fk_articles_series;
DROP INDEX IF EXISTS idx_articles_series_id;
ALTER TABLE articles
    DROP COLUMN IF EXISTS series_id,
    DROP COLUMN IF EXISTS series_position;
