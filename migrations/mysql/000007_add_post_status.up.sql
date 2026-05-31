ALTER TABLE articles
    ADD COLUMN status ENUM('draft', 'published') NOT NULL DEFAULT 'draft' AFTER author_id;

CREATE INDEX idx_articles_status ON articles (status);
