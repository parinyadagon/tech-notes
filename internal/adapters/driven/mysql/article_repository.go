package mysql

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"tech-notes/internal/core/domain"
	"tech-notes/internal/core/port"
)

type articleRepository struct {
	db           *sql.DB
	categoryRepo port.CategoryRepository
}

func NewArticleRepository(db *sql.DB, categoryRepo port.CategoryRepository) port.ArticleRepository {
	return &articleRepository{db: db, categoryRepo: categoryRepo}
}

func (r *articleRepository) List(ctx context.Context, page, limit int, tag, status, search string) ([]*domain.Article, int, error) {
	return r.list(ctx, page, limit, tag, status, search, nil)
}

func (r *articleRepository) ListByAuthor(ctx context.Context, page, limit int, tag, status, search string, authorID uint) ([]*domain.Article, int, error) {
	return r.list(ctx, page, limit, tag, status, search, &authorID)
}

func (r *articleRepository) list(ctx context.Context, page, limit int, tag, status, search string, authorID *uint) ([]*domain.Article, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	var (
		join  string
		where string
		fargs []interface{}
	)
	if tag != "" {
		join = ` JOIN article_tags atag ON atag.article_id = a.id JOIN tags t ON t.id = atag.tag_id`
		where = ` WHERE t.name = ?`
		fargs = []interface{}{tag}
	}
	if authorID != nil {
		if where == "" {
			where = ` WHERE a.author_id = ?`
		} else {
			where += ` AND a.author_id = ?`
		}
		fargs = append(fargs, *authorID)
	}
	if status != "" {
		if where == "" {
			where = ` WHERE a.status = ?`
		} else {
			where += ` AND a.status = ?`
		}
		fargs = append(fargs, status)
	}
	if search != "" {
		if where == "" {
			where = ` WHERE (a.title LIKE ? OR a.description LIKE ?)`
		} else {
			where += ` AND (a.title LIKE ? OR a.description LIKE ?)`
		}
		term := "%" + search + "%"
		fargs = append(fargs, term, term)
	}

	var total int
	countSQL := `SELECT COUNT(DISTINCT a.id) FROM articles a` + join + where
	if err := r.db.QueryRowContext(ctx, countSQL, fargs...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count articles: %w", err)
	}

	listSQL := `SELECT DISTINCT a.id, a.slug, a.title, a.description, a.seo_keywords, a.reading_time, a.date, a.author_id, u.id, u.username, a.status, a.view_count, a.series_id, a.series_position, s.slug, s.title, a.created_at, a.updated_at` +
		` FROM articles a LEFT JOIN users u ON u.id = a.author_id LEFT JOIN series s ON s.id = a.series_id` + join + where + ` ORDER BY a.date DESC LIMIT ? OFFSET ?`
	largs := append(append([]interface{}{}, fargs...), limit, offset)
	rows, err := r.db.QueryContext(ctx, listSQL, largs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list articles: %w", err)
	}
	defer rows.Close()

	var articles []*domain.Article
	for rows.Next() {
		a := &domain.Article{}
		var authorID sql.NullInt64
		var authorSummaryID sql.NullInt64
		var authorUsername sql.NullString
		var seriesID sql.NullInt64
		var seriesPos sql.NullInt16
		var seriesSlug sql.NullString
		var seriesTitle sql.NullString
		var seoKeywordsRaw []byte
		if err := rows.Scan(&a.ID, &a.Slug, &a.Title, &a.Description, &seoKeywordsRaw, &a.ReadingTime, &a.Date, &authorID, &authorSummaryID, &authorUsername, &a.Status, &a.ViewCount, &seriesID, &seriesPos, &seriesSlug, &seriesTitle, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan article row: %w", err)
		}
		seoKeywords, err := scanSeoKeywords(seoKeywordsRaw)
		if err != nil {
			return nil, 0, fmt.Errorf("scan article seo keywords: %w", err)
		}
		a.SeoKeywords = seoKeywords
		hydrateArticleAuthor(a, authorID, authorSummaryID, authorUsername)
		if seriesID.Valid {
			id := uint(seriesID.Int64)
			a.SeriesID = &id
		}
		if seriesPos.Valid {
			p := int(seriesPos.Int16)
			a.SeriesPosition = &p
			if seriesSlug.Valid {
				a.Series = &domain.SeriesSummary{
					Slug:     seriesSlug.String,
					Title:    seriesTitle.String,
					Position: p,
				}
			}
		}
		tags, tagErr := r.categoryRepo.FindByArticleID(ctx, a.ID)
		if tagErr != nil {
			return nil, 0, fmt.Errorf("load tags for article %d: %w", a.ID, tagErr)
		}
		a.Tags = dereferDomainTags(tags)
		articles = append(articles, a)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate article rows: %w", err)
	}
	return articles, total, nil
}

func (r *articleRepository) FindBySlug(ctx context.Context, slug string) (*domain.Article, error) {
	return r.findBySlug(ctx, slug, "", nil)
}

func (r *articleRepository) FindBySlugForAuthor(ctx context.Context, slug string, authorID uint) (*domain.Article, error) {
	return r.findBySlug(ctx, slug, "", &authorID)
}

func (r *articleRepository) FindPublishedBySlug(ctx context.Context, slug string) (*domain.Article, error) {
	return r.findBySlug(ctx, slug, string(domain.ArticleStatusPublished), nil)
}

func (r *articleRepository) findBySlug(ctx context.Context, slug, status string, authorID *uint) (*domain.Article, error) {
	a := &domain.Article{}
	var authorIDValue sql.NullInt64
	var authorSummaryID sql.NullInt64
	var authorUsername sql.NullString
	var seriesID sql.NullInt64
	var seriesPos sql.NullInt16
	query := `SELECT a.id, a.slug, a.title, a.description, a.seo_keywords, a.content, a.reading_time, a.date, a.author_id, u.id, u.username, a.status, a.view_count, a.series_id, a.series_position, a.created_at, a.updated_at FROM articles a LEFT JOIN users u ON u.id = a.author_id WHERE a.slug=?`
	args := []interface{}{slug}
	if status != "" {
		query += ` AND a.status=?`
		args = append(args, status)
	}
	if authorID != nil {
		query += ` AND a.author_id=?`
		args = append(args, *authorID)
	}
	var seoKeywordsRaw []byte
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&a.ID, &a.Slug, &a.Title, &a.Description, &seoKeywordsRaw, &a.Content, &a.ReadingTime, &a.Date, &authorIDValue, &authorSummaryID, &authorUsername, &a.Status, &a.ViewCount, &seriesID, &seriesPos, &a.CreatedAt, &a.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find article: %w", err)
	}
	seoKeywords, err := scanSeoKeywords(seoKeywordsRaw)
	if err != nil {
		return nil, fmt.Errorf("scan article seo keywords: %w", err)
	}
	a.SeoKeywords = seoKeywords
	hydrateArticleAuthor(a, authorIDValue, authorSummaryID, authorUsername)
	if seriesID.Valid {
		id := uint(seriesID.Int64)
		a.SeriesID = &id
	}
	if seriesPos.Valid {
		p := int(seriesPos.Int16)
		a.SeriesPosition = &p
	}
	tags, tagErr := r.categoryRepo.FindByArticleID(ctx, a.ID)
	if tagErr != nil {
		return nil, fmt.Errorf("load tags for article %d: %w", a.ID, tagErr)
	}
	a.Tags = dereferDomainTags(tags)
	return a, nil
}

func (r *articleRepository) Create(ctx context.Context, article *domain.Article) error {
	seoKeywords, err := marshalSeoKeywords(article.SeoKeywords)
	if err != nil {
		return err
	}
	err = insertAndAssignID(ctx, r.db, &article.ID,
		`INSERT INTO articles (slug, title, description, seo_keywords, content, reading_time, date, author_id, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		article.Slug, article.Title, article.Description, seoKeywords, article.Content, article.ReadingTime, article.Date, article.AuthorID, article.Status,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.ErrConflict
		}
		return fmt.Errorf("create article: %w", err)
	}
	return nil
}

func (r *articleRepository) Update(ctx context.Context, article *domain.Article) error {
	seoKeywords, err := marshalSeoKeywords(article.SeoKeywords)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx,
		`UPDATE articles SET slug=?, title=?, description=?, seo_keywords=?, content=?, reading_time=?, date=?, status=?, series_id=?, series_position=?, updated_at=NOW() WHERE id=?`,
		article.Slug, article.Title, article.Description, seoKeywords, article.Content, article.ReadingTime, article.Date, article.Status,
		article.SeriesID, article.SeriesPosition, article.ID,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.ErrConflict
		}
		return fmt.Errorf("update article: %w", err)
	}
	return nil
}

func (r *articleRepository) Delete(ctx context.Context, slug string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM articles WHERE slug=?`, slug)
	if err != nil {
		return fmt.Errorf("delete article: %w", err)
	}
	return nil
}

func (r *articleRepository) RecordView(ctx context.Context, slug, visitorHash string, viewedAt time.Time, dedupeWindow time.Duration) (*domain.ArticleViewResult, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin record article view: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck

	var articleID uint
	var viewCount uint64
	err = tx.QueryRowContext(
		ctx,
		`SELECT id, view_count FROM articles WHERE slug=? AND status=? FOR UPDATE`,
		slug,
		domain.ArticleStatusPublished,
	).Scan(&articleID, &viewCount)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find article for view: %w", err)
	}

	var lastViewedAt time.Time
	err = tx.QueryRowContext(
		ctx,
		`SELECT last_viewed_at FROM article_view_dedupe WHERE article_id=? AND visitor_hash=? FOR UPDATE`,
		articleID,
		visitorHash,
	).Scan(&lastViewedAt)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("find article view dedupe: %w", err)
	}
	if err == nil && lastViewedAt.Add(dedupeWindow).After(viewedAt) {
		if err := tx.Commit(); err != nil {
			return nil, fmt.Errorf("commit skipped article view: %w", err)
		}
		return &domain.ArticleViewResult{Counted: false, ViewCount: viewCount}, nil
	}

	if _, err := tx.ExecContext(ctx, `UPDATE articles SET view_count=view_count+1 WHERE id=?`, articleID); err != nil {
		return nil, fmt.Errorf("increment article view count: %w", err)
	}
	dailyViewSQL := `INSERT INTO article_view_daily (article_id, view_date, view_count) VALUES (?, ?, 1)
		 ON DUPLICATE KEY UPDATE view_count=view_count+1`
	if _, err := tx.ExecContext(
		ctx,
		dailyViewSQL,
		articleID,
		viewedAt.UTC().Format("2006-01-02"),
	); err != nil {
		return nil, fmt.Errorf("increment daily article view count: %w", err)
	}
	dedupeSQL := `INSERT INTO article_view_dedupe (article_id, visitor_hash, last_viewed_at) VALUES (?, ?, ?)
		 ON DUPLICATE KEY UPDATE last_viewed_at=VALUES(last_viewed_at)`
	if _, err := tx.ExecContext(
		ctx,
		dedupeSQL,
		articleID,
		visitorHash,
		viewedAt.UTC(),
	); err != nil {
		return nil, fmt.Errorf("upsert article view dedupe: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit article view: %w", err)
	}
	return &domain.ArticleViewResult{Counted: true, ViewCount: viewCount + 1}, nil
}

func dereferDomainTags(tags []*domain.Tag) []domain.Tag {
	out := make([]domain.Tag, len(tags))
	for i, t := range tags {
		out[i] = *t
	}
	return out
}

func marshalSeoKeywords(values []string) ([]byte, error) {
	if values == nil {
		values = []string{}
	}
	out, err := json.Marshal(values)
	if err != nil {
		return nil, fmt.Errorf("marshal seo keywords: %w", err)
	}
	return out, nil
}

func scanSeoKeywords(raw []byte) ([]string, error) {
	if len(raw) == 0 {
		return []string{}, nil
	}
	var values []string
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, err
	}
	if values == nil {
		return []string{}, nil
	}
	return values, nil
}

func hydrateArticleAuthor(a *domain.Article, authorID, authorSummaryID sql.NullInt64, authorUsername sql.NullString) {
	if authorID.Valid {
		uid := uint(authorID.Int64)
		a.AuthorID = &uid
	}
	if authorSummaryID.Valid && authorUsername.Valid {
		a.Author = &domain.ArticleAuthor{
			ID:       uint(authorSummaryID.Int64),
			Username: authorUsername.String,
		}
	}
}
