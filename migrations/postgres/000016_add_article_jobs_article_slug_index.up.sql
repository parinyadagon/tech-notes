CREATE INDEX IF NOT EXISTS idx_article_jobs_article_slug_finished_at
    ON article_jobs (article_slug, finished_at DESC, updated_at DESC)
    WHERE article_slug IS NOT NULL;
