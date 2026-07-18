package mysql

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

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

func TestArticleRepositoryListSearchesTitleAndDescription(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}
	defer db.Close()

	repo := NewArticleRepository(db, categoryRepoStub{})
	where := ` WHERE (a.title LIKE ? OR a.description LIKE ?)`
	term := "%systems%"

	mock.ExpectQuery(articleCountSQL("", where)).
		WithArgs(term, term).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(articleListSQL("", where)).
		WithArgs(term, term, 25, 25).
		WillReturnRows(articleRows())

	articles, total, err := repo.List(context.Background(), 2, 25, "", "", "systems")
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if total != 1 {
		t.Fatalf("expected total 1, got %d", total)
	}
	if len(articles) != 1 || articles[0].Slug != "search-result" {
		t.Fatalf("expected hydrated article row, got %#v", articles)
	}
	if articles[0].Author == nil || articles[0].Author.ID != 7 || articles[0].Author.Username != "parinya" {
		t.Fatalf("expected hydrated author summary, got %#v", articles[0].Author)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestArticleRepositoryListPreservesFilterArgsBeforeSearchArgs(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}
	defer db.Close()

	repo := NewArticleRepository(db, categoryRepoStub{})
	join := ` JOIN article_tags atag ON atag.article_id = a.id JOIN tags t ON t.id = atag.tag_id`
	where := ` WHERE t.name = ? AND a.status = ? AND (a.title LIKE ? OR a.description LIKE ?)`
	term := "%ai%"

	mock.ExpectQuery(articleCountSQL(join, where)).
		WithArgs("go", string(domain.ArticleStatusPublished), term, term).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(articleListSQL(join, where)).
		WithArgs("go", string(domain.ArticleStatusPublished), term, term, 10, 0).
		WillReturnRows(articleRows())

	if _, _, err := repo.List(context.Background(), 1, 10, "go", string(domain.ArticleStatusPublished), "ai"); err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestArticleRepositoryListByAuthorScopesCountAndList(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}
	defer db.Close()

	repo := NewArticleRepository(db, categoryRepoStub{})
	where := ` WHERE a.author_id = ? AND a.status = ? AND (a.title LIKE ? OR a.description LIKE ?)`
	term := "%draft%"

	mock.ExpectQuery(articleCountSQL("", where)).
		WithArgs(uint(7), string(domain.ArticleStatusDraft), term, term).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(articleListSQL("", where)).
		WithArgs(uint(7), string(domain.ArticleStatusDraft), term, term, 10, 0).
		WillReturnRows(articleRows())

	if _, _, err := repo.ListByAuthor(context.Background(), 1, 10, "", string(domain.ArticleStatusDraft), "draft", 7); err != nil {
		t.Fatalf("ListByAuthor returned error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestArticleRepositoryFindPublishedBySlugHydratesAuthor(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}
	defer db.Close()

	repo := NewArticleRepository(db, categoryRepoStub{})
	mock.ExpectQuery(articleFindSQL(` AND a.status=?`)).
		WithArgs("post", string(domain.ArticleStatusPublished)).
		WillReturnRows(articleDetailRows())

	article, err := repo.FindPublishedBySlug(context.Background(), "post")
	if err != nil {
		t.Fatalf("FindPublishedBySlug returned error: %v", err)
	}
	if article.AuthorID == nil || *article.AuthorID != 7 {
		t.Fatalf("expected author_id 7, got %#v", article.AuthorID)
	}
	if article.Author == nil || article.Author.ID != 7 || article.Author.Username != "parinya" {
		t.Fatalf("expected hydrated author summary, got %#v", article.Author)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestArticleRepositoryUpdatePersistsSlug(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}
	defer db.Close()

	mock.ExpectExec(`UPDATE articles SET slug=?, title=?, description=?, seo_keywords=?, content=?, reading_time=?, date=?, status=?, series_id=?, series_position=?, updated_at=NOW() WHERE id=?`).
		WithArgs("updated-post", "Post", "Desc", []byte(`["go guide"]`), "Content", "3 min read", mustDate(t, "2026-05-31"), domain.ArticleStatusPublished, nil, nil, uint(42)).
		WillReturnResult(sqlmock.NewResult(0, 1))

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

func articleCountSQL(join, where string) string {
	return `SELECT COUNT(DISTINCT a.id) FROM articles a` + join + where
}

func articleListSQL(join, where string) string {
	return `SELECT DISTINCT a.id, a.slug, a.title, a.description, a.seo_keywords, a.reading_time, a.date, a.author_id, u.id, u.username, a.status, a.view_count, a.series_id, a.series_position, s.slug, s.title, a.created_at, a.updated_at` +
		` FROM articles a LEFT JOIN users u ON u.id = a.author_id LEFT JOIN series s ON s.id = a.series_id` + join + where + ` ORDER BY a.date DESC LIMIT ? OFFSET ?`
}

func articleFindSQL(extraWhere string) string {
	return `SELECT a.id, a.slug, a.title, a.description, a.seo_keywords, a.content, a.reading_time, a.date, a.author_id, u.id, u.username, a.status, a.view_count, a.series_id, a.series_position, a.created_at, a.updated_at FROM articles a LEFT JOIN users u ON u.id = a.author_id WHERE a.slug=?` + extraWhere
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
		[]byte(`["systems"]`),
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

func articleDetailRows() *sqlmock.Rows {
	now := time.Date(2026, 5, 30, 12, 0, 0, 0, time.UTC)
	return sqlmock.NewRows([]string{
		"id",
		"slug",
		"title",
		"description",
		"seo_keywords",
		"content",
		"reading_time",
		"date",
		"author_id",
		"author_user_id",
		"author_username",
		"status",
		"view_count",
		"series_id",
		"series_position",
		"created_at",
		"updated_at",
	}).AddRow(
		uint(1),
		"post",
		"Post",
		"Description",
		[]byte(`["go guide"]`),
		"Content",
		"3 min read",
		now,
		uint(7),
		uint(7),
		"parinya",
		string(domain.ArticleStatusPublished),
		uint64(7),
		nil,
		nil,
		now,
		now,
	)
}
