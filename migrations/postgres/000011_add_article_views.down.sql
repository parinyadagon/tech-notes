DROP TABLE IF EXISTS article_view_dedupe;
DROP TABLE IF EXISTS article_view_daily;

ALTER TABLE articles
    DROP COLUMN IF EXISTS view_count;
