package postgres

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"tech-notes/internal/core/domain"
)

type briefSummaryJSONArg struct {
	outlineStyle string
	depth        string
}

func (a briefSummaryJSONArg) Match(value driver.Value) bool {
	data, ok := value.([]byte)
	if !ok {
		return false
	}
	var summary domain.ArticleBriefSummary
	if err := json.Unmarshal(data, &summary); err != nil {
		return false
	}
	return summary.OutlineStyle == a.outlineStyle && summary.Depth == a.depth
}

func TestArticleJobRepositoryMarkCompletedStoresInformationalMetadata(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}
	defer db.Close()

	mock.ExpectExec(`UPDATE article_jobs
		 SET status='completed', progress_pct=100, current_step='completed', error='', article_id=$2, article_slug=$3, slug_suggestion=$4, brief_summary=$5, updated_at=NOW(), finished_at=NOW()
		 WHERE job_id=$1 AND status NOT IN ('completed', 'failed')`).
		WithArgs(
			"job-1",
			uint(42),
			"generated-draft",
			"generated-go-guide",
			briefSummaryJSONArg{outlineStyle: "how_to", depth: "deep_dive"},
		).
		WillReturnResult(sqlmock.NewResult(0, 1))

	repo := NewArticleJobRepository(db)
	err = repo.MarkCompleted(context.Background(), "job-1", 42, "generated-draft", "generated-go-guide", &domain.ArticleBriefSummary{
		OutlineStyle: "how_to",
		Depth:        "deep_dive",
	})
	if err != nil {
		t.Fatalf("MarkCompleted returned error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestArticleJobRepositoryMarkCompletedReturnsConflictWhenTerminal(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}
	defer db.Close()

	now := time.Date(2026, 6, 12, 9, 0, 0, 0, time.UTC)
	mock.ExpectExec(`UPDATE article_jobs
		 SET status='completed', progress_pct=100, current_step='completed', error='', article_id=$2, article_slug=$3, slug_suggestion=$4, brief_summary=$5, updated_at=NOW(), finished_at=NOW()
		 WHERE job_id=$1 AND status NOT IN ('completed', 'failed')`).
		WithArgs("job-1", uint(42), "generated-draft", "", nil).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery(`SELECT job_id, topic, category, language, instructions, status, current_step, progress_pct, error, article_id, article_slug, slug_suggestion, brief_summary, created_by_user_id, created_at, updated_at, finished_at
		 FROM article_jobs WHERE job_id=$1`).
		WithArgs("job-1").
		WillReturnRows(sqlmock.NewRows([]string{
			"job_id",
			"topic",
			"category",
			"language",
			"instructions",
			"status",
			"current_step",
			"progress_pct",
			"error",
			"article_id",
			"article_slug",
			"slug_suggestion",
			"brief_summary",
			"created_by_user_id",
			"created_at",
			"updated_at",
			"finished_at",
		}).AddRow(
			"job-1",
			"Generated",
			"tech",
			"en",
			"",
			string(domain.ArticleJobStatusFailed),
			"completed",
			100,
			"article generation canceled",
			nil,
			"",
			"",
			[]byte(`{}`),
			uint(7),
			now,
			now,
			now,
		))

	repo := NewArticleJobRepository(db)
	err = repo.MarkCompleted(context.Background(), "job-1", 42, "generated-draft", "", nil)
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected conflict, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestArticleJobRepositoryFindByIDScansInformationalMetadata(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}
	defer db.Close()

	now := time.Date(2026, 6, 12, 9, 0, 0, 0, time.UTC)
	briefSummary := []byte(`{"audience":"Go developers","reader_level":"advanced","mood":"practical","tone":"direct","depth":"deep_dive","outline_style":"how_to","content_goal":"teach","seo_intent":"informational","special_format":["checklist"]}`)
	mock.ExpectQuery(`SELECT job_id, topic, category, language, instructions, status, current_step, progress_pct, error, article_id, article_slug, slug_suggestion, brief_summary, created_by_user_id, created_at, updated_at, finished_at
		 FROM article_jobs WHERE job_id=$1`).
		WithArgs("job-1").
		WillReturnRows(sqlmock.NewRows([]string{
			"job_id",
			"topic",
			"category",
			"language",
			"instructions",
			"status",
			"current_step",
			"progress_pct",
			"error",
			"article_id",
			"article_slug",
			"slug_suggestion",
			"brief_summary",
			"created_by_user_id",
			"created_at",
			"updated_at",
			"finished_at",
		}).AddRow(
			"job-1",
			"Generated",
			"tech",
			"en",
			"Write a how-to",
			string(domain.ArticleJobStatusCompleted),
			"completed",
			100,
			"",
			uint(42),
			"generated-draft",
			"generated-go-guide",
			briefSummary,
			uint(7),
			now,
			now,
			now,
		))

	repo := NewArticleJobRepository(db)
	job, err := repo.FindByID(context.Background(), "job-1")
	if err != nil {
		t.Fatalf("FindByID returned error: %v", err)
	}
	if job.SlugSuggestion != "generated-go-guide" {
		t.Fatalf("expected slug suggestion to round-trip, got %q", job.SlugSuggestion)
	}
	if job.BriefSummary == nil {
		t.Fatal("expected brief summary to round-trip")
	}
	if job.BriefSummary.OutlineStyle != "how_to" || job.BriefSummary.Depth != "deep_dive" || job.BriefSummary.ReaderLevel != "advanced" {
		t.Fatalf("unexpected brief summary: %#v", job.BriefSummary)
	}
	if len(job.BriefSummary.SpecialFormat) != 1 || job.BriefSummary.SpecialFormat[0] != "checklist" {
		t.Fatalf("unexpected special format: %#v", job.BriefSummary.SpecialFormat)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestArticleJobRepositoryFindByArticleSlugFiltersByAuthor(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("new sql mock: %v", err)
	}
	defer db.Close()

	now := time.Date(2026, 6, 12, 9, 0, 0, 0, time.UTC)
	authorID := uint(7)
	mock.ExpectQuery(`SELECT job_id, topic, category, language, instructions, status, current_step, progress_pct, error, article_id, article_slug, slug_suggestion, brief_summary, created_by_user_id, created_at, updated_at, finished_at
		 FROM article_jobs WHERE article_slug=$1 AND created_by_user_id=$2 ORDER BY finished_at DESC NULLS LAST, updated_at DESC LIMIT 1`).
		WithArgs("generated-draft", authorID).
		WillReturnRows(sqlmock.NewRows([]string{
			"job_id",
			"topic",
			"category",
			"language",
			"instructions",
			"status",
			"current_step",
			"progress_pct",
			"error",
			"article_id",
			"article_slug",
			"slug_suggestion",
			"brief_summary",
			"created_by_user_id",
			"created_at",
			"updated_at",
			"finished_at",
		}).AddRow(
			"job-1",
			"Generated",
			"tech",
			"en",
			"Write a how-to",
			string(domain.ArticleJobStatusCompleted),
			"completed",
			100,
			"",
			uint(42),
			"generated-draft",
			"generated-go-guide",
			[]byte(`{"tone":"clear"}`),
			authorID,
			now,
			now,
			now,
		))

	repo := NewArticleJobRepository(db)
	job, err := repo.FindByArticleSlug(context.Background(), "generated-draft", &authorID)
	if err != nil {
		t.Fatalf("FindByArticleSlug returned error: %v", err)
	}
	if job.JobID != "job-1" || job.BriefSummary == nil || job.BriefSummary.Tone != "clear" {
		t.Fatalf("unexpected job: %#v", job)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}
