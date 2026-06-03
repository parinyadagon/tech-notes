package mysql

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestProjectRepositoryListSecureByAuthorScopesCountAndList(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}
	defer db.Close()

	repo := NewProjectRepository(db)
	where := ` WHERE author_id=?`

	mock.ExpectQuery(`SELECT COUNT(*) FROM projects` + where).
		WithArgs(uint(7)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(projectListSQL(where)).
		WithArgs(uint(7), 10, 0).
		WillReturnRows(projectRows())

	projects, total, err := repo.ListSecureByAuthor(context.Background(), 1, 10, 7)
	if err != nil {
		t.Fatalf("ListSecureByAuthor returned error: %v", err)
	}
	if total != 1 || len(projects) != 1 || projects[0].AuthorID == nil || *projects[0].AuthorID != 7 {
		t.Fatalf("expected author-scoped project row, total=%d projects=%#v", total, projects)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestProjectRepositoryFindBySlugForAuthorScopesLookup(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}
	defer db.Close()

	repo := NewProjectRepository(db)

	mock.ExpectQuery(`SELECT id, slug, name, description, href, demo_href, year, status, author_id, created_at, updated_at FROM projects WHERE slug=? AND author_id=?`).
		WithArgs("tool", uint(7)).
		WillReturnRows(projectRows())

	project, err := repo.FindBySlugForAuthor(context.Background(), "tool", 7)
	if err != nil {
		t.Fatalf("FindBySlugForAuthor returned error: %v", err)
	}
	if project.Slug != "tool" || project.Name != "tool" || project.AuthorID == nil || *project.AuthorID != 7 {
		t.Fatalf("expected author-scoped project, got %#v", project)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func projectListSQL(where string) string {
	return `SELECT id, slug, name, description, href, demo_href, year, status, author_id, created_at, updated_at FROM projects` + where + ` ORDER BY year DESC LIMIT ? OFFSET ?`
}

func projectRows() *sqlmock.Rows {
	now := time.Date(2026, 5, 30, 12, 0, 0, 0, time.UTC)
	return sqlmock.NewRows([]string{
		"id",
		"slug",
		"name",
		"description",
		"href",
		"demo_href",
		"year",
		"status",
		"author_id",
		"created_at",
		"updated_at",
	}).AddRow(
		uint(1),
		"tool",
		"tool",
		"Useful tool",
		"https://github.com/example/tool",
		nil,
		"2026",
		"draft",
		uint(7),
		now,
		now,
	)
}
