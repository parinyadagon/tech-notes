ALTER TABLE projects
    ADD COLUMN status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published')),
    ADD COLUMN demo_href VARCHAR(500);

CREATE INDEX idx_projects_status ON projects (status);
