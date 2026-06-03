DROP INDEX idx_projects_slug ON projects;

ALTER TABLE projects
    DROP COLUMN slug;
