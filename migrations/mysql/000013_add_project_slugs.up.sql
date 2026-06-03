ALTER TABLE projects
    ADD COLUMN slug VARCHAR(255) NULL AFTER id;

UPDATE projects p
JOIN (
    SELECT
        id,
        base_slug,
        ROW_NUMBER() OVER (PARTITION BY base_slug ORDER BY id) AS rn
    FROM (
        SELECT
            id,
            COALESCE(
                NULLIF(TRIM(BOTH '-' FROM REGEXP_REPLACE(LOWER(name), '[^a-z0-9]+', '-')), ''),
                'project'
            ) AS base_slug
        FROM projects
    ) slugged
) numbered ON numbered.id = p.id
SET p.slug = CASE
    WHEN numbered.rn = 1 THEN numbered.base_slug
    ELSE CONCAT(numbered.base_slug, '-', numbered.rn)
END;

ALTER TABLE projects
    MODIFY slug VARCHAR(255) NOT NULL;

CREATE UNIQUE INDEX idx_projects_slug ON projects (slug);
