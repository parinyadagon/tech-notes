package mysql

import (
	"context"
	"database/sql"
	"fmt"

	"personal-bloggx/internal/core/domain"
	"personal-bloggx/internal/core/port"
)

type categoryRepository struct{ db *sql.DB }

func NewCategoryRepository(db *sql.DB) port.CategoryRepository {
	return &categoryRepository{db: db}
}

func (r *categoryRepository) FindOrCreate(ctx context.Context, name string) (*domain.Tag, error) {
	tag := &domain.Tag{}
	err := r.db.QueryRowContext(ctx, `SELECT id, name FROM tags WHERE name=?`, name).Scan(&tag.ID, &tag.Name)
	if err == sql.ErrNoRows {
		res, err := r.db.ExecContext(ctx, `INSERT INTO tags (name) VALUES (?)`, name)
		if err != nil {
			return nil, fmt.Errorf("create tag: %w", err)
		}
		id, _ := res.LastInsertId()
		tag.ID = uint(id)
		tag.Name = name
		return tag, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find tag: %w", err)
	}
	return tag, nil
}

func (r *categoryRepository) FindByArticleID(ctx context.Context, articleID uint) ([]*domain.Tag, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT t.id, t.name FROM tags t JOIN article_tags atag ON atag.tag_id = t.id WHERE atag.article_id = ?`,
		articleID,
	)
	if err != nil {
		return nil, fmt.Errorf("find tags for article %d: %w", articleID, err)
	}
	defer rows.Close()
	var tags []*domain.Tag
	for rows.Next() {
		t := &domain.Tag{}
		if err := rows.Scan(&t.ID, &t.Name); err != nil {
			return nil, fmt.Errorf("scan tag row: %w", err)
		}
		tags = append(tags, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tag rows: %w", err)
	}
	return tags, nil
}

func (r *categoryRepository) SyncArticleTags(ctx context.Context, articleID uint, tags []*domain.Tag) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck

	if _, err := tx.ExecContext(ctx, `DELETE FROM article_tags WHERE article_id=?`, articleID); err != nil {
		return fmt.Errorf("clear article_tags: %w", err)
	}
	for _, tag := range tags {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO article_tags (article_id, tag_id) VALUES (?, ?)`, articleID, tag.ID,
		); err != nil {
			return fmt.Errorf("insert article_tag: %w", err)
		}
	}
	return tx.Commit()
}
