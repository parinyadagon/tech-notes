package mysql

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"personal-bloggx/internal/core/domain"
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

func articleCountSQL(join, where string) string {
	return `SELECT COUNT(DISTINCT a.id) FROM articles a` + join + where
}

func articleListSQL(join, where string) string {
	return `SELECT DISTINCT a.id, a.slug, a.title, a.description, a.reading_time, a.date, a.author_id, a.status, a.view_count, a.series_id, a.series_position, s.slug, s.title, a.created_at, a.updated_at` +
		` FROM articles a LEFT JOIN series s ON s.id = a.series_id` + join + where + ` ORDER BY a.date DESC LIMIT ? OFFSET ?`
}

func articleRows() *sqlmock.Rows {
	now := time.Date(2026, 5, 30, 12, 0, 0, 0, time.UTC)
	return sqlmock.NewRows([]string{
		"id",
		"slug",
		"title",
		"description",
		"reading_time",
		"date",
		"author_id",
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
		"3 min read",
		now,
		nil,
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
