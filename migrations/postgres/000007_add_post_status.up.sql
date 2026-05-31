ALTER TABLE articles
    ADD COLUMN status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published'));

CREATE INDEX idx_articles_status ON articles (status);
