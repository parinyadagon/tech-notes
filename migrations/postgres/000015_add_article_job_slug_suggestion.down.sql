ALTER TABLE article_jobs
    DROP COLUMN IF EXISTS brief_summary,
    DROP COLUMN IF EXISTS slug_suggestion;
