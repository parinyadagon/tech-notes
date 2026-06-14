ALTER TABLE article_jobs
    ADD COLUMN IF NOT EXISTS review_scorecard JSONB NULL;
