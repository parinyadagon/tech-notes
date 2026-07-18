package postgres

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/lib/pq"

	"tech-notes/internal/core/domain"
)

type categoryRepoStub struct{}

func (r categoryRepoStub) FindOrCreate(context.Context, string) (*domain.Tag, error) {
	return &domain.Tag{}, nil
}

func (r categoryRepoStub) FindByArticleID(context.Context, uint) ([]*domain.Tag, error) {
	return nil, nil
}

func (r categoryRepoStub) SyncArticleTags(context.Context, uint, []*domain.Tag) error {
	return nil
}

func TestArticleRepositoryListUsesPostgresPlaceholdersAndILike(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}
	defer db.Close()

	repo := NewArticleRepository(db, categoryRepoStub{})
	where := ` WHERE (a.title ILIKE $1 OR a.description ILIKE $2)`
	term := "%systems%"

	mock.ExpectQuery(articleCountSQL("", where)).
		WithArgs(term, term).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(articleListSQL("", where, "$3", "$4")).
		WithArgs(term, term, 25, 25).
		WillReturnRows(articleRows())

	articles, total, err := repo.List(context.Background(), 2, 25, "", "", "systems")
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if total != 1 || len(articles) != 1 {
		t.Fatalf("expected one postgres search result, total=%d articles=%#v", total, articles)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestArticleRepositoryCreateUsesReturningID(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}
	defer db.Close()

	mock.ExpectQuery(`INSERT INTO articles (slug, title, description, seo_keywords, content, reading_time, date, author_id, status) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id`).
		WithArgs("post", "Post", "Desc", pq.StringArray{"go guide"}, "Content", "3 min read", mustDate(t, "2026-05-31"), ptrUint(7), domain.ArticleStatusPublished).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(uint(42)))

	article := &domain.Article{
		Slug:        "post",
		Title:       "Post",
		Description: "Desc",
		SeoKeywords: []string{"go guide"},
		Content:     "Content",
		ReadingTime: "3 min read",
		Date:        mustDate(t, "2026-05-31"),
		AuthorID:    ptrUint(7),
		Status:      domain.ArticleStatusPublished,
	}
	repo := NewArticleRepository(db, categoryRepoStub{})
	if err := repo.Create(context.Background(), article); err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if article.ID != 42 {
		t.Fatalf("expected assigned ID 42, got %d", article.ID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestArticleRepositoryCreateMapsPostgresUniqueViolation(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}
	defer db.Close()

	mock.ExpectQuery(`INSERT INTO articles (slug, title, description, seo_keywords, content, reading_time, date, author_id, status) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id`).
		WithArgs("post", "Post", "Desc", pq.StringArray{}, "Content", "3 min read", mustDate(t, "2026-05-31"), ptrUint(7), domain.ArticleStatusPublished).
		WillReturnError(&pgconn.PgError{Code: "23505"})

	repo := NewArticleRepository(db, categoryRepoStub{})
	err = repo.Create(context.Background(), &domain.Article{
		Slug:        "post",
		Title:       "Post",
		Description: "Desc",
		Content:     "Content",
		ReadingTime: "3 min read",
		Date:        mustDate(t, "2026-05-31"),
		AuthorID:    ptrUint(7),
		Status:      domain.ArticleStatusPublished,
	})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected ErrConflict, got %v", err)
	}
}

func TestArticleRepositoryUpdatePersistsSlug(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE articles SET slug=$1, title=$2, description=$3, seo_keywords=$4, content=$5, reading_time=$6, date=$7, status=$8, series_id=$9, series_position=$10, updated_at=NOW() WHERE id=$11`).
		WithArgs("updated-post", "Post", "Desc", pq.StringArray{"go guide"}, "Content", "3 min read", mustDate(t, "2026-05-31"), domain.ArticleStatusPublished, nil, nil, uint(42)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE article_jobs SET article_slug=$1 WHERE article_id=$2`).
		WithArgs("updated-post", uint(42)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	repo := NewArticleRepository(db, categoryRepoStub{})
	err = repo.Update(context.Background(), &domain.Article{
		ID:          42,
		Slug:        "updated-post",
		Title:       "Post",
		Description: "Desc",
		SeoKeywords: []string{"go guide"},
		Content:     "Content",
		ReadingTime: "3 min read",
		Date:        mustDate(t, "2026-05-31"),
		Status:      domain.ArticleStatusPublished,
	})
	if err != nil {
		t.Fatalf("Update returned error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestArticleRepositoryUpdateMapsPostgresUniqueViolation(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE articles SET slug=$1, title=$2, description=$3, seo_keywords=$4, content=$5, reading_time=$6, date=$7, status=$8, series_id=$9, series_position=$10, updated_at=NOW() WHERE id=$11`).
		WithArgs("existing-post", "Post", "Desc", pq.StringArray{}, "Content", "3 min read", mustDate(t, "2026-05-31"), domain.ArticleStatusPublished, nil, nil, uint(42)).
		WillReturnError(&pgconn.PgError{Code: "23505"})
	mock.ExpectRollback()

	repo := NewArticleRepository(db, categoryRepoStub{})
	err = repo.Update(context.Background(), &domain.Article{
		ID:          42,
		Slug:        "existing-post",
		Title:       "Post",
		Description: "Desc",
		Content:     "Content",
		ReadingTime: "3 min read",
		Date:        mustDate(t, "2026-05-31"),
		Status:      domain.ArticleStatusPublished,
	})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected ErrConflict, got %v", err)
	}
}

func TestArticleRepositoryRecordViewUsesOnConflict(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}
	defer db.Close()

	viewedAt := time.Date(2026, 5, 31, 12, 0, 0, 0, time.UTC)
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT id, view_count FROM articles WHERE slug=$1 AND status=$2 FOR UPDATE`).
		WithArgs("post", domain.ArticleStatusPublished).
		WillReturnRows(sqlmock.NewRows([]string{"id", "view_count"}).AddRow(uint(1), uint64(5)))
	mock.ExpectQuery(`SELECT last_viewed_at FROM article_view_dedupe WHERE article_id=$1 AND visitor_hash=$2 FOR UPDATE`).
		WithArgs(uint(1), "hash").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectExec(`UPDATE articles SET view_count=view_count+1 WHERE id=$1`).
		WithArgs(uint(1)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO article_view_daily (article_id, view_date, view_count) VALUES ($1, $2, 1)
		 ON CONFLICT (article_id, view_date) DO UPDATE SET view_count=article_view_daily.view_count+1, updated_at=NOW()`).
		WithArgs(uint(1), "2026-05-31").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO article_view_dedupe (article_id, visitor_hash, last_viewed_at) VALUES ($1, $2, $3)
		 ON CONFLICT (article_id, visitor_hash) DO UPDATE SET last_viewed_at=EXCLUDED.last_viewed_at, updated_at=NOW()`).
		WithArgs(uint(1), "hash", viewedAt).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	repo := NewArticleRepository(db, categoryRepoStub{})
	result, err := repo.RecordView(context.Background(), "post", "hash", viewedAt, time.Hour)
	if err != nil {
		t.Fatalf("RecordView returned error: %v", err)
	}
	if !result.Counted || result.ViewCount != 6 {
		t.Fatalf("expected counted view result, got %#v", result)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func articleCountSQL(join, where string) string {
	return `SELECT COUNT(DISTINCT a.id) FROM articles a` + join + where
}

func articleListSQL(join, where, limitPlaceholder, offsetPlaceholder string) string {
	return `SELECT DISTINCT a.id, a.slug, a.title, a.description, a.seo_keywords, a.reading_time, a.date, a.author_id, u.id, u.username, a.status, a.view_count, a.series_id, a.series_position, s.slug, s.title, a.created_at, a.updated_at` +
		` FROM articles a LEFT JOIN users u ON u.id = a.author_id LEFT JOIN series s ON s.id = a.series_id` + join + where + ` ORDER BY a.date DESC LIMIT ` + limitPlaceholder + ` OFFSET ` + offsetPlaceholder
}

func articleRows() *sqlmock.Rows {
	now := time.Date(2026, 5, 30, 12, 0, 0, 0, time.UTC)
	return sqlmock.NewRows([]string{
		"id",
		"slug",
		"title",
		"description",
		"seo_keywords",
		"reading_time",
		"date",
		"author_id",
		"author_user_id",
		"author_username",
		"status",
		"view_count",
		"series_id",
		"series_position",
		"series_slug",
		"series_title",
		"created_at",
		"updated_at",
	}).AddRow(
		uint(1),
		"search-result",
		"Search Result",
		"Description match",
		pq.StringArray{"systems"},
		"3 min read",
		now,
		uint(7),
		uint(7),
		"parinya",
		string(domain.ArticleStatusPublished),
		uint64(7),
		nil,
		nil,
		nil,
		nil,
		now,
		now,
	)
}

func mustDate(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		t.Fatalf("parse date: %v", err)
	}
	return parsed
}

func ptrUint(v uint) *uint {
	return &v
}
