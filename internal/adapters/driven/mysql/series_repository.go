package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"personal-bloggx/internal/core/domain"
	"personal-bloggx/internal/core/port"
)

type seriesRepository struct {
	db *sql.DB
}

func NewSeriesRepository(db *sql.DB) port.SeriesRepository {
	return &seriesRepository{db: db}
}

func (r *seriesRepository) List(ctx context.Context) ([]*domain.Series, error) {
	return r.list(ctx, false)
}

func (r *seriesRepository) ListPublished(ctx context.Context) ([]*domain.Series, error) {
	return r.list(ctx, true)
}

func (r *seriesRepository) list(ctx context.Context, publishedOnly bool) ([]*domain.Series, error) {
	articleJoin := `LEFT JOIN articles a ON a.series_id = s.id`
	if publishedOnly {
		articleJoin += ` AND a.status = 'published'`
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT s.id, s.slug, s.title, s.description, s.created_at, s.updated_at,
		        COUNT(a.id) AS article_count
		 FROM series s
		 `+articleJoin+`
		 GROUP BY s.id, s.slug, s.title, s.description, s.created_at, s.updated_at
		 ORDER BY s.title ASC`)
	if err != nil {
		return nil, fmt.Errorf("list series: %w", err)
	}
	defer rows.Close()

	var list []*domain.Series
	for rows.Next() {
		s := &domain.Series{}
		var count int
		if err := rows.Scan(&s.ID, &s.Slug, &s.Title, &s.Description, &s.CreatedAt, &s.UpdatedAt, &count); err != nil {
			return nil, fmt.Errorf("scan series row: %w", err)
		}
		s.Articles = make([]domain.Article, count)
		list = append(list, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate series rows: %w", err)
	}
	return list, nil
}

func (r *seriesRepository) FindBySlug(ctx context.Context, slug string) (*domain.Series, error) {
	s := &domain.Series{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, slug, title, description, created_at, updated_at FROM series WHERE slug=?`, slug,
	).Scan(&s.ID, &s.Slug, &s.Title, &s.Description, &s.CreatedAt, &s.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find series: %w", err)
	}
	return s, nil
}

func (r *seriesRepository) FindByID(ctx context.Context, id uint) (*domain.Series, error) {
	s := &domain.Series{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, slug, title, description, created_at, updated_at FROM series WHERE id=?`, id,
	).Scan(&s.ID, &s.Slug, &s.Title, &s.Description, &s.CreatedAt, &s.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find series by id: %w", err)
	}
	return s, nil
}

func (r *seriesRepository) Create(ctx context.Context, s *domain.Series) error {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO series (slug, title, description) VALUES (?, ?, ?)`,
		s.Slug, s.Title, s.Description,
	)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") {
			return domain.ErrConflict
		}
		return fmt.Errorf("create series: %w", err)
	}
	id, _ := res.LastInsertId()
	s.ID = uint(id)
	return nil
}

func (r *seriesRepository) Update(ctx context.Context, s *domain.Series) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE series SET title=?, description=?, updated_at=NOW() WHERE id=?`,
		s.Title, s.Description, s.ID,
	)
	if err != nil {
		return fmt.Errorf("update series: %w", err)
	}
	return nil
}

func (r *seriesRepository) Delete(ctx context.Context, slug string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM series WHERE slug=?`, slug)
	if err != nil {
		return fmt.Errorf("delete series: %w", err)
	}
	return nil
}

func (r *seriesRepository) FindArticles(ctx context.Context, seriesID uint) ([]*domain.Article, error) {
	return r.findArticles(ctx, seriesID, false)
}

func (r *seriesRepository) FindPublishedArticles(ctx context.Context, seriesID uint) ([]*domain.Article, error) {
	return r.findArticles(ctx, seriesID, true)
}

func (r *seriesRepository) findArticles(ctx context.Context, seriesID uint, publishedOnly bool) ([]*domain.Article, error) {
	where := `series_id=?`
	if publishedOnly {
		where += ` AND status='published'`
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, slug, title, description, reading_time, date, author_id, status, series_id, series_position, created_at, updated_at
		 FROM articles WHERE `+where+` ORDER BY series_position ASC`, seriesID,
	)
	if err != nil {
		return nil, fmt.Errorf("find series articles: %w", err)
	}
	defer rows.Close()

	var articles []*domain.Article
	for rows.Next() {
		a := &domain.Article{}
		var authorID sql.NullInt64
		var sID sql.NullInt64
		var sPos sql.NullInt16
		if err := rows.Scan(&a.ID, &a.Slug, &a.Title, &a.Description, &a.ReadingTime, &a.Date, &authorID, &a.Status, &sID, &sPos, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan series article row: %w", err)
		}
		if authorID.Valid {
			uid := uint(authorID.Int64)
			a.AuthorID = &uid
		}
		if sID.Valid {
			id := uint(sID.Int64)
			a.SeriesID = &id
		}
		if sPos.Valid {
			p := int(sPos.Int16)
			a.SeriesPosition = &p
		}
		articles = append(articles, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate series article rows: %w", err)
	}
	return articles, nil
}
