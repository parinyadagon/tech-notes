ALTER TABLE posts
    ADD COLUMN status ENUM('draft', 'published') NOT NULL DEFAULT 'draft' AFTER author_id;

CREATE INDEX idx_posts_status ON posts (status);
