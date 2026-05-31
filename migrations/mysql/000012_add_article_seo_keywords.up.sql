ALTER TABLE articles
ADD COLUMN seo_keywords JSON NULL;

UPDATE articles
SET seo_keywords = JSON_ARRAY()
WHERE seo_keywords IS NULL;

ALTER TABLE articles
MODIFY COLUMN seo_keywords JSON NOT NULL;
