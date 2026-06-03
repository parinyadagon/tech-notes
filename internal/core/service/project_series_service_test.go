package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"personal-bloggx/internal/core/domain"
)

type projectRepositoryRecorder struct {
	project       *domain.Project
	created       *domain.Project
	updated       *domain.Project
	deletedSlug   string
	existingSlugs map[string]bool
}

func (r *projectRepositoryRecorder) List(context.Context, int, int) ([]*domain.Project, int, error) {
	return nil, 0, nil
}

func (r *projectRepositoryRecorder) ListSecure(context.Context, int, int) ([]*domain.Project, int, error) {
	return nil, 0, nil
}

func (r *projectRepositoryRecorder) ListSecureByAuthor(context.Context, int, int, uint) ([]*domain.Project, int, error) {
	return nil, 0, nil
}

func (r *projectRepositoryRecorder) FindBySlug(_ context.Context, slug string) (*domain.Project, error) {
	if r.existingSlugs != nil {
		if r.existingSlugs[slug] {
			return &domain.Project{Slug: slug}, nil
		}
		return nil, domain.ErrNotFound
	}
	if r.project == nil {
		return nil, domain.ErrNotFound
	}
	return r.project, nil
}

func (r *projectRepositoryRecorder) FindBySlugForAuthor(context.Context, string, uint) (*domain.Project, error) {
	if r.project == nil {
		return nil, domain.ErrNotFound
	}
	return r.project, nil
}

func (r *projectRepositoryRecorder) FindPublishedBySlug(context.Context, string) (*domain.Project, error) {
	if r.project == nil {
		return nil, domain.ErrNotFound
	}
	return r.project, nil
}

func (r *projectRepositoryRecorder) Create(_ context.Context, project *domain.Project) error {
	r.created = project
	return nil
}

func (r *projectRepositoryRecorder) Update(_ context.Context, project *domain.Project) error {
	r.updated = project
	return nil
}

func (r *projectRepositoryRecorder) Delete(_ context.Context, slug string) error {
	r.deletedSlug = slug
	return nil
}

func TestProjectServiceCreateDefaultsDraftAndSetsAuthor(t *testing.T) {
	repo := &projectRepositoryRecorder{}
	svc := NewProjectService(repo)

	project, err := svc.Create(context.Background(), domain.CreateProjectInput{
		Name:        "tool",
		Description: "Useful tool",
		Year:        "2026",
		AuthorID:    7,
	})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if repo.created == nil {
		t.Fatal("repository Create should be called")
	}
	if project.Status != "draft" {
		t.Fatalf("expected default draft status, got %q", project.Status)
	}
	if project.AuthorID == nil || *project.AuthorID != 7 {
		t.Fatalf("expected author id 7, got %#v", project.AuthorID)
	}
	if project.Slug != "tool" {
		t.Fatalf("expected generated slug tool, got %q", project.Slug)
	}
}

func TestProjectServiceCreateSuffixesDuplicateSlugs(t *testing.T) {
	repo := &projectRepositoryRecorder{existingSlugs: map[string]bool{"tool": true}}
	svc := NewProjectService(repo)

	project, err := svc.Create(context.Background(), domain.CreateProjectInput{
		Name:     "Tool",
		Year:     "2026",
		AuthorID: 7,
	})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if project.Slug != "tool-2" {
		t.Fatalf("expected final duplicate suffix slug, got %q", project.Slug)
	}
}

func TestProjectServicePreventsAuthorUpdatingSomeoneElsesProject(t *testing.T) {
	ownerID := uint(7)
	repo := &projectRepositoryRecorder{project: &domain.Project{Name: "tool", AuthorID: &ownerID}}
	svc := NewProjectService(repo)
	nextName := "renamed"

	_, err := svc.Update(context.Background(), "tool", domain.UpdateProjectInput{Name: &nextName}, 8, domain.RoleAuthor)
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
	if repo.updated != nil {
		t.Fatal("repository Update should not be called when caller is not owner")
	}
}

func TestProjectServiceUpdateAppliesFieldsAndStatusForOwner(t *testing.T) {
	ownerID := uint(7)
	repo := &projectRepositoryRecorder{
		project: &domain.Project{
			Name:        "tool",
			Description: "Old description",
			Href:        "https://github.com/old/tool",
			DemoHref:    "",
			Year:        "2025",
			Status:      "draft",
			AuthorID:    &ownerID,
		},
	}
	svc := NewProjectService(repo)
	name := "new-tool"
	description := "New description"
	href := "https://github.com/new/tool"
	demoHref := "https://example.com"
	year := "2026"
	status := "published"

	project, err := svc.Update(context.Background(), "tool", domain.UpdateProjectInput{
		Name:        &name,
		Description: &description,
		Href:        &href,
		DemoHref:    &demoHref,
		Year:        &year,
		Status:      &status,
	}, 7, domain.RoleAuthor)
	if err != nil {
		t.Fatalf("Update returned error: %v", err)
	}
	if repo.updated == nil {
		t.Fatal("repository Update should be called")
	}
	if project.Name != name || project.Description != description || project.Href != href || project.DemoHref != demoHref || project.Year != year {
		t.Fatalf("expected updated project fields, got %#v", project)
	}
	if project.Status != "published" {
		t.Fatalf("expected published status, got %q", project.Status)
	}
}

func TestProjectServiceAllowsOwnerDelete(t *testing.T) {
	ownerID := uint(7)
	repo := &projectRepositoryRecorder{project: &domain.Project{Name: "tool", AuthorID: &ownerID}}
	svc := NewProjectService(repo)

	if err := svc.Delete(context.Background(), "tool", 7, domain.RoleAuthor); err != nil {
		t.Fatalf("Delete returned error: %v", err)
	}
	if repo.deletedSlug != "tool" {
		t.Fatalf("expected project deleted by slug, got %q", repo.deletedSlug)
	}
}

func TestProjectServicePreventsAuthorDeletingSomeoneElsesProject(t *testing.T) {
	ownerID := uint(7)
	repo := &projectRepositoryRecorder{project: &domain.Project{Name: "tool", AuthorID: &ownerID}}
	svc := NewProjectService(repo)

	err := svc.Delete(context.Background(), "tool", 8, domain.RoleAuthor)
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
	if repo.deletedSlug != "" {
		t.Fatalf("repository Delete should not be called, got %q", repo.deletedSlug)
	}
}

type seriesRepositoryRecorder struct {
	series         *domain.Series
	articles       []*domain.Article
	created        *domain.Series
	updated        *domain.Series
	deletedSlug    string
	findArticlesID uint
}

func (r *seriesRepositoryRecorder) List(context.Context) ([]*domain.Series, error) {
	return nil, nil
}

func (r *seriesRepositoryRecorder) ListPublished(context.Context) ([]*domain.Series, error) {
	return nil, nil
}

func (r *seriesRepositoryRecorder) FindBySlug(context.Context, string) (*domain.Series, error) {
	if r.series == nil {
		return nil, domain.ErrNotFound
	}
	return r.series, nil
}

func (r *seriesRepositoryRecorder) FindByID(context.Context, uint) (*domain.Series, error) {
	if r.series == nil {
		return nil, domain.ErrNotFound
	}
	return r.series, nil
}

func (r *seriesRepositoryRecorder) Create(_ context.Context, series *domain.Series) error {
	r.created = series
	return nil
}

func (r *seriesRepositoryRecorder) Update(_ context.Context, series *domain.Series) error {
	r.updated = series
	return nil
}

func (r *seriesRepositoryRecorder) Delete(_ context.Context, slug string) error {
	r.deletedSlug = slug
	return nil
}

func (r *seriesRepositoryRecorder) FindArticles(_ context.Context, seriesID uint) ([]*domain.Article, error) {
	r.findArticlesID = seriesID
	return r.articles, nil
}

func (r *seriesRepositoryRecorder) FindPublishedArticles(context.Context, uint) ([]*domain.Article, error) {
	return nil, nil
}

func TestSeriesServiceCreateRequiresSlugAndTitle(t *testing.T) {
	repo := &seriesRepositoryRecorder{}
	svc := NewSeriesService(repo, &articleRepositoryRecorder{})

	if _, err := svc.Create(context.Background(), domain.CreateSeriesInput{Title: "Series"}); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected invalid input for missing slug, got %v", err)
	}
	if repo.created != nil {
		t.Fatal("repository Create should not be called for invalid input")
	}
}

func TestSeriesServiceAssignArticleRemovesSeriesWhenSlugIsEmpty(t *testing.T) {
	seriesID := uint(1)
	ownerID := uint(7)
	position := 2
	articleRepo := &articleRepositoryRecorder{
		article: &domain.Article{Slug: "post", AuthorID: &ownerID, SeriesID: &seriesID, SeriesPosition: &position},
	}
	svc := NewSeriesService(&seriesRepositoryRecorder{}, articleRepo)
	empty := ""

	if err := svc.AssignArticle(context.Background(), "post", domain.AssignSeriesInput{SeriesSlug: &empty}, 7, domain.RoleAuthor); err != nil {
		t.Fatalf("AssignArticle returned error: %v", err)
	}
	if articleRepo.updated == nil {
		t.Fatal("article should be updated")
	}
	if articleRepo.updated.SeriesID != nil || articleRepo.updated.SeriesPosition != nil {
		t.Fatalf("expected series fields cleared, got id=%#v position=%#v", articleRepo.updated.SeriesID, articleRepo.updated.SeriesPosition)
	}
}

func TestSeriesServiceAssignArticleAppendsAfterExistingArticles(t *testing.T) {
	ownerID := uint(7)
	articleRepo := &articleRepositoryRecorder{article: &domain.Article{Slug: "new-post", AuthorID: &ownerID}}
	seriesRepo := &seriesRepositoryRecorder{
		series:   &domain.Series{ID: 9, Slug: "series", Title: "Series"},
		articles: []*domain.Article{{Slug: "first"}, {Slug: "second"}},
	}
	svc := NewSeriesService(seriesRepo, articleRepo)
	seriesSlug := "series"

	if err := svc.AssignArticle(context.Background(), "new-post", domain.AssignSeriesInput{SeriesSlug: &seriesSlug}, 7, domain.RoleAuthor); err != nil {
		t.Fatalf("AssignArticle returned error: %v", err)
	}
	if seriesRepo.findArticlesID != 9 {
		t.Fatalf("expected existing articles loaded for series 9, got %d", seriesRepo.findArticlesID)
	}
	if articleRepo.updated == nil || articleRepo.updated.SeriesID == nil || *articleRepo.updated.SeriesID != 9 {
		t.Fatalf("expected article assigned to series 9, got %#v", articleRepo.updated)
	}
	if articleRepo.updated.SeriesPosition == nil || *articleRepo.updated.SeriesPosition != 3 {
		t.Fatalf("expected appended position 3, got %#v", articleRepo.updated.SeriesPosition)
	}
}

func TestSeriesServicePreventsAuthorAssigningSomeoneElsesArticle(t *testing.T) {
	ownerID := uint(7)
	articleRepo := &articleRepositoryRecorder{
		article: &domain.Article{Slug: "post", AuthorID: &ownerID},
	}
	seriesRepo := &seriesRepositoryRecorder{series: &domain.Series{ID: 9, Slug: "series"}}
	svc := NewSeriesService(seriesRepo, articleRepo)
	seriesSlug := "series"

	err := svc.AssignArticle(context.Background(), "post", domain.AssignSeriesInput{SeriesSlug: &seriesSlug}, 8, domain.RoleAuthor)
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
	if articleRepo.updated != nil {
		t.Fatal("article should not be updated when caller is not owner")
	}
}

func TestSeriesServiceAllowsAdminAssigningSomeoneElsesArticle(t *testing.T) {
	ownerID := uint(7)
	articleRepo := &articleRepositoryRecorder{
		article: &domain.Article{Slug: "post", AuthorID: &ownerID},
	}
	seriesRepo := &seriesRepositoryRecorder{series: &domain.Series{ID: 9, Slug: "series"}}
	svc := NewSeriesService(seriesRepo, articleRepo)
	seriesSlug := "series"

	if err := svc.AssignArticle(context.Background(), "post", domain.AssignSeriesInput{SeriesSlug: &seriesSlug}, 1, domain.RoleAdmin); err != nil {
		t.Fatalf("AssignArticle returned error: %v", err)
	}
	if articleRepo.updated == nil || articleRepo.updated.SeriesID == nil || *articleRepo.updated.SeriesID != 9 {
		t.Fatalf("expected admin assignment to update article, got %#v", articleRepo.updated)
	}
}

func TestSeriesServiceBatchAssignArticlesSetsPositions(t *testing.T) {
	ownerID := uint(7)
	seriesRepo := &seriesRepositoryRecorder{series: &domain.Series{ID: 9, Slug: "series"}}
	articleRepo := &batchArticleRepositoryRecorder{
		articles: map[string]*domain.Article{
			"first":  {Slug: "first", AuthorID: &ownerID},
			"second": {Slug: "second", AuthorID: &ownerID},
		},
	}
	svc := NewSeriesService(seriesRepo, articleRepo)

	err := svc.BatchAssignArticles(context.Background(), domain.BatchAssignArticlesInput{
		SeriesSlug: "series",
		Articles: []domain.BatchAssignItem{
			{ArticleSlug: "first", Position: 1},
			{ArticleSlug: "second", Position: 2},
		},
	}, 7, domain.RoleAuthor)
	if err != nil {
		t.Fatalf("BatchAssignArticles returned error: %v", err)
	}
	if len(articleRepo.updated) != 2 {
		t.Fatalf("expected two article updates, got %d", len(articleRepo.updated))
	}
	for slug, article := range articleRepo.updated {
		if article.SeriesID == nil || *article.SeriesID != 9 {
			t.Fatalf("expected %s assigned to series 9, got %#v", slug, article.SeriesID)
		}
	}
	if articleRepo.updated["first"].SeriesPosition == nil || *articleRepo.updated["first"].SeriesPosition != 1 {
		t.Fatalf("expected first position 1, got %#v", articleRepo.updated["first"].SeriesPosition)
	}
	if articleRepo.updated["second"].SeriesPosition == nil || *articleRepo.updated["second"].SeriesPosition != 2 {
		t.Fatalf("expected second position 2, got %#v", articleRepo.updated["second"].SeriesPosition)
	}
}

func TestSeriesServicePreventsBatchAssigningSomeoneElsesArticle(t *testing.T) {
	ownerID := uint(7)
	articleRepo := &batchArticleRepositoryRecorder{
		articles: map[string]*domain.Article{
			"first":  {Slug: "first", AuthorID: &ownerID},
			"second": {Slug: "second", AuthorID: &ownerID},
		},
	}
	seriesRepo := &seriesRepositoryRecorder{series: &domain.Series{ID: 9, Slug: "series"}}
	svc := NewSeriesService(seriesRepo, articleRepo)

	err := svc.BatchAssignArticles(context.Background(), domain.BatchAssignArticlesInput{
		SeriesSlug: "series",
		Articles: []domain.BatchAssignItem{
			{ArticleSlug: "first", Position: 1},
			{ArticleSlug: "second", Position: 2},
		},
	}, 8, domain.RoleAuthor)
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
	if len(articleRepo.updated) != 0 {
		t.Fatalf("articles should not be updated when caller is not owner, got %#v", articleRepo.updated)
	}
}

type batchArticleRepositoryRecorder struct {
	articles map[string]*domain.Article
	updated  map[string]*domain.Article
}

func (r *batchArticleRepositoryRecorder) List(context.Context, int, int, string, string, string) ([]*domain.Article, int, error) {
	return nil, 0, nil
}

func (r *batchArticleRepositoryRecorder) ListByAuthor(context.Context, int, int, string, string, string, uint) ([]*domain.Article, int, error) {
	return nil, 0, nil
}

func (r *batchArticleRepositoryRecorder) FindBySlug(_ context.Context, slug string) (*domain.Article, error) {
	article := r.articles[slug]
	if article == nil {
		return nil, domain.ErrNotFound
	}
	return article, nil
}

func (r *batchArticleRepositoryRecorder) FindBySlugForAuthor(_ context.Context, slug string, _ uint) (*domain.Article, error) {
	article := r.articles[slug]
	if article == nil {
		return nil, domain.ErrNotFound
	}
	return article, nil
}

func (r *batchArticleRepositoryRecorder) FindPublishedBySlug(context.Context, string) (*domain.Article, error) {
	return nil, domain.ErrNotFound
}

func (r *batchArticleRepositoryRecorder) Create(context.Context, *domain.Article) error {
	return nil
}

func (r *batchArticleRepositoryRecorder) Update(_ context.Context, article *domain.Article) error {
	if r.updated == nil {
		r.updated = make(map[string]*domain.Article)
	}
	copy := *article
	r.updated[article.Slug] = &copy
	return nil
}

func (r *batchArticleRepositoryRecorder) Delete(context.Context, string) error {
	return nil
}

func (r *batchArticleRepositoryRecorder) RecordView(context.Context, string, string, time.Time, time.Duration) (*domain.ArticleViewResult, error) {
	return nil, nil
}
