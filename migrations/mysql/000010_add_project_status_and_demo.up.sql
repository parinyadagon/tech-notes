ALTER TABLE projects
    ADD COLUMN status    ENUM('draft', 'published') NOT NULL DEFAULT 'draft' AFTER year,
    ADD COLUMN demo_href VARCHAR(500)                                         AFTER href;

CREATE INDEX idx_projects_status ON projects (status);
