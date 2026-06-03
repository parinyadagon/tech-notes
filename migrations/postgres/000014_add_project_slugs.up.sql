ALTER TABLE projects
    ADD COLUMN slug VARCHAR(255);

WITH slugged AS (
    SELECT
        id,
        COALESCE(
            NULLIF(TRIM(BOTH '-' FROM regexp_replace(lower(name), '[^a-z0-9]+', '-', 'g')), ''),
            'project'
        ) AS base_slug
    FROM projects
),
numbered AS (
    SELECT
        id,
        base_slug,
        ROW_NUMBER() OVER (PARTITION BY base_slug ORDER BY id) AS rn
    FROM slugged
)
UPDATE projects p
SET slug = CASE
    WHEN numbered.rn = 1 THEN numbered.base_slug
    ELSE numbered.base_slug || '-' || numbered.rn::text
END
FROM numbered
WHERE p.id = numbered.id;

ALTER TABLE projects
    ALTER COLUMN slug SET NOT NULL;

CREATE UNIQUE INDEX idx_projects_slug ON projects (slug);
