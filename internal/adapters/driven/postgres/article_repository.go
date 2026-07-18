package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/lib/pq"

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
	addWhere := func(condition string, args ...interface{}) {
		if where == "" {
			where = ` WHERE ` + condition
		} else {
			where += ` AND ` + condition
		}
		fargs = append(fargs, args...)
	}
	if tag != "" {
		join = ` JOIN article_tags atag ON atag.article_id = a.id JOIN tags t ON t.id = atag.tag_id`
		addWhere(fmt.Sprintf(`t.name = $%d`, len(fargs)+1), tag)
	}
	if authorID != nil {
		addWhere(fmt.Sprintf(`a.author_id = $%d`, len(fargs)+1), *authorID)
	}
	if status != "" {
		addWhere(fmt.Sprintf(`a.status = $%d`, len(fargs)+1), status)
	}
	if search != "" {
		term := "%" + search + "%"
		addWhere(fmt.Sprintf(`(a.title ILIKE $%d OR a.description ILIKE $%d)`, len(fargs)+1, len(fargs)+2), term, term)
	}

	var total int
	countSQL := `SELECT COUNT(DISTINCT a.id) FROM articles a` + join + where
	if err := r.db.QueryRowContext(ctx, countSQL, fargs...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count articles: %w", err)
	}

	limitPlaceholder := fmt.Sprintf("$%d", len(fargs)+1)
	offsetPlaceholder := fmt.Sprintf("$%d", len(fargs)+2)
	listSQL := `SELECT DISTINCT a.id, a.slug, a.title, a.description, a.seo_keywords, a.reading_time, a.date, a.author_id, u.id, u.username, a.status, a.view_count, a.series_id, a.series_position, s.slug, s.title, a.created_at, a.updated_at` +
		` FROM articles a LEFT JOIN users u ON u.id = a.author_id LEFT JOIN series s ON s.id = a.series_id` + join + where + ` ORDER BY a.date DESC LIMIT ` + limitPlaceholder + ` OFFSET ` + offsetPlaceholder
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
		var seoKeywords pq.StringArray
		if err := rows.Scan(&a.ID, &a.Slug, &a.Title, &a.Description, &seoKeywords, &a.ReadingTime, &a.Date, &authorID, &authorSummaryID, &authorUsername, &a.Status, &a.ViewCount, &seriesID, &seriesPos, &seriesSlug, &seriesTitle, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan article row: %w", err)
		}
		a.SeoKeywords = []string(seoKeywords)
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
	query := `SELECT a.id, a.slug, a.title, a.description, a.seo_keywords, a.content, a.reading_time, a.date, a.author_id, u.id, u.username, a.status, a.view_count, a.series_id, a.series_position, a.created_at, a.updated_at FROM articles a LEFT JOIN users u ON u.id = a.author_id WHERE a.slug=$1`
	args := []interface{}{slug}
	if status != "" {
		query += fmt.Sprintf(` AND a.status=$%d`, len(args)+1)
		args = append(args, status)
	}
	if authorID != nil {
		query += fmt.Sprintf(` AND a.author_id=$%d`, len(args)+1)
		args = append(args, *authorID)
	}
	var seoKeywords pq.StringArray
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&a.ID, &a.Slug, &a.Title, &a.Description, &seoKeywords, &a.Content, &a.ReadingTime, &a.Date, &authorIDValue, &authorSummaryID, &authorUsername, &a.Status, &a.ViewCount, &seriesID, &seriesPos, &a.CreatedAt, &a.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find article: %w", err)
	}
	a.SeoKeywords = []string(seoKeywords)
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
	err := insertAndAssignID(ctx, r.db, &article.ID,
		`INSERT INTO articles (slug, title, description, seo_keywords, content, reading_time, date, author_id, status) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		article.Slug, article.Title, article.Description, seoKeywordsArray(article.SeoKeywords), article.Content, article.ReadingTime, article.Date, article.AuthorID, article.Status,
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
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin update article: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck

	_, err = tx.ExecContext(ctx,
		`UPDATE articles SET slug=$1, title=$2, description=$3, seo_keywords=$4, content=$5, reading_time=$6, date=$7, status=$8, series_id=$9, series_position=$10, updated_at=NOW() WHERE id=$11`,
		article.Slug, article.Title, article.Description, seoKeywordsArray(article.SeoKeywords), article.Content, article.ReadingTime, article.Date, article.Status,
		article.SeriesID, article.SeriesPosition, article.ID,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.ErrConflict
		}
		return fmt.Errorf("update article: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE article_jobs SET article_slug=$1 WHERE article_id=$2`, article.Slug, article.ID); err != nil {
		return fmt.Errorf("sync article job slug: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit update article: %w", err)
	}
	return nil
}

func (r *articleRepository) Delete(ctx context.Context, slug string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM articles WHERE slug=$1`, slug)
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
		`SELECT id, view_count FROM articles WHERE slug=$1 AND status=$2 FOR UPDATE`,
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
		`SELECT last_viewed_at FROM article_view_dedupe WHERE article_id=$1 AND visitor_hash=$2 FOR UPDATE`,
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

	if _, err := tx.ExecContext(ctx, `UPDATE articles SET view_count=view_count+1 WHERE id=$1`, articleID); err != nil {
		return nil, fmt.Errorf("increment article view count: %w", err)
	}
	dailyViewSQL := `INSERT INTO article_view_daily (article_id, view_date, view_count) VALUES ($1, $2, 1)
		 ON CONFLICT (article_id, view_date) DO UPDATE SET view_count=article_view_daily.view_count+1, updated_at=NOW()`
	if _, err := tx.ExecContext(
		ctx,
		dailyViewSQL,
		articleID,
		viewedAt.UTC().Format("2006-01-02"),
	); err != nil {
		return nil, fmt.Errorf("increment daily article view count: %w", err)
	}
	dedupeSQL := `INSERT INTO article_view_dedupe (article_id, visitor_hash, last_viewed_at) VALUES ($1, $2, $3)
		 ON CONFLICT (article_id, visitor_hash) DO UPDATE SET last_viewed_at=EXCLUDED.last_viewed_at, updated_at=NOW()`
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

func seoKeywordsArray(values []string) pq.StringArray {
	if values == nil {
		values = []string{}
	}
	return pq.StringArray(values)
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
