DROP INDEX idx_projects_status ON projects;

ALTER TABLE projects
    DROP COLUMN demo_href,
    DROP COLUMN status;
