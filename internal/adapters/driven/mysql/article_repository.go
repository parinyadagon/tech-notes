package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"

	"personal-bloggx/internal/core/domain"
	"personal-bloggx/internal/core/port"
)

type articleRepository struct {
	db           *sql.DB
	categoryRepo port.CategoryRepository
}

func NewArticleRepository(db *sql.DB, categoryRepo port.CategoryRepository) port.ArticleRepository {
	return &articleRepository{db: db, categoryRepo: categoryRepo}
}

func (r *articleRepository) List(ctx context.Context, page, limit int, tag, status string) ([]*domain.Post, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	var (
		join   string
		where  string
		fargs  []interface{}
	)
	if tag != "" {
		join = ` JOIN post_tags atag ON atag.article_id = a.id JOIN tags t ON t.id = atag.tag_id`
		where = ` WHERE t.name = ?`
		fargs = []interface{}{tag}
	}
	if status != "" {
		if where == "" {
			where = ` WHERE a.status = ?`
		} else {
			where += ` AND a.status = ?`
		}
		fargs = append(fargs, status)
	}

	var total int
	countSQL := `SELECT COUNT(DISTINCT a.id) FROM posts a` + join + where
	if err := r.db.QueryRowContext(ctx, countSQL, fargs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	listSQL := `SELECT DISTINCT a.id, a.slug, a.title, a.description, a.reading_time, a.date, a.author_id, a.status, a.created_at, a.updated_at` +
		` FROM posts a` + join + where + ` ORDER BY a.date DESC LIMIT ? OFFSET ?`
	largs := append(append([]interface{}{}, fargs...), limit, offset)
	rows, err := r.db.QueryContext(ctx, listSQL, largs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var posts []*domain.Post
	for rows.Next() {
		a := &domain.Post{}
		var authorID sql.NullInt64
		if err := rows.Scan(&a.ID, &a.Slug, &a.Title, &a.Description, &a.ReadingTime, &a.Date, &authorID, &a.Status, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, 0, err
		}
		if authorID.Valid {
			uid := uint(authorID.Int64)
			a.AuthorID = &uid
		}
		tags, tagErr := r.categoryRepo.FindByArticleID(ctx, a.ID)
		if tagErr != nil {
			log.Printf("warn: load tags for post %d: %v", a.ID, tagErr)
		} else {
			a.Tags = dereferDomainTags(tags)
		}
		posts = append(posts, a)
	}
	return posts, total, rows.Err()
}

func (r *articleRepository) FindBySlug(ctx context.Context, slug string) (*domain.Post, error) {
	a := &domain.Post{}
	var authorID sql.NullInt64
	err := r.db.QueryRowContext(ctx,
		`SELECT id, slug, title, description, content, reading_time, date, author_id, status, created_at, updated_at FROM posts WHERE slug=?`, slug,
	).Scan(&a.ID, &a.Slug, &a.Title, &a.Description, &a.Content, &a.ReadingTime, &a.Date, &authorID, &a.Status, &a.CreatedAt, &a.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find post: %w", err)
	}
	if authorID.Valid {
		uid := uint(authorID.Int64)
		a.AuthorID = &uid
	}
	tags, tagErr := r.categoryRepo.FindByArticleID(ctx, a.ID)
	if tagErr != nil {
		log.Printf("warn: load tags for post %d: %v", a.ID, tagErr)
	} else {
		a.Tags = dereferDomainTags(tags)
	}
	return a, nil
}

func (r *articleRepository) Create(ctx context.Context, post *domain.Post) error {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO posts (slug, title, description, content, reading_time, date, author_id, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		post.Slug, post.Title, post.Description, post.Content, post.ReadingTime, post.Date, post.AuthorID, post.Status,
	)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") {
			return domain.ErrConflict
		}
		return fmt.Errorf("create post: %w", err)
	}
	id, _ := res.LastInsertId()
	post.ID = uint(id)
	return nil
}

func (r *articleRepository) Update(ctx context.Context, post *domain.Post) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE posts SET title=?, description=?, content=?, reading_time=?, date=?, status=?, updated_at=NOW() WHERE id=?`,
		post.Title, post.Description, post.Content, post.ReadingTime, post.Date, post.Status, post.ID,
	)
	return err
}

func (r *articleRepository) Delete(ctx context.Context, slug string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM posts WHERE slug=?`, slug)
	return err
}

func dereferDomainTags(tags []*domain.Tag) []domain.Tag {
	out := make([]domain.Tag, len(tags))
	for i, t := range tags {
		out[i] = *t
	}
	return out
}
