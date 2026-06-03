package service

import (
	"context"
	"testing"
	"time"

	"personal-bloggx/internal/core/domain"
)

type articleRepoSpy struct {
	publishedCalled bool
	secureCalled    bool
	authorListID    uint
	authorFindID    uint
}

func (r *articleRepoSpy) List(context.Context, int, int, string, string, string) ([]*domain.Article, int, error) {
	return nil, 0, nil
}

func (r *articleRepoSpy) ListByAuthor(_ context.Context, _ int, _ int, _ string, _ string, _ string, authorID uint) ([]*domain.Article, int, error) {
	r.authorListID = authorID
	return []*domain.Article{{Slug: "draft", Status: domain.ArticleStatusDraft}}, 1, nil
}

func (r *articleRepoSpy) FindBySlug(context.Context, string) (*domain.Article, error) {
	r.secureCalled = true
	return &domain.Article{Slug: "draft", Status: domain.ArticleStatusDraft}, nil
}

func (r *articleRepoSpy) FindBySlugForAuthor(_ context.Context, _ string, authorID uint) (*domain.Article, error) {
	r.authorFindID = authorID
	return &domain.Article{Slug: "draft", Status: domain.ArticleStatusDraft}, nil
}

func (r *articleRepoSpy) FindPublishedBySlug(context.Context, string) (*domain.Article, error) {
	r.publishedCalled = true
	return &domain.Article{Slug: "published", Status: domain.ArticleStatusPublished}, nil
}

func (r *articleRepoSpy) Create(context.Context, *domain.Article) error { return nil }
func (r *articleRepoSpy) Update(context.Context, *domain.Article) error { return nil }
func (r *articleRepoSpy) Delete(context.Context, string) error          { return nil }
func (r *articleRepoSpy) RecordView(context.Context, string, string, time.Time, time.Duration) (*domain.ArticleViewResult, error) {
	return &domain.ArticleViewResult{}, nil
}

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

func TestArticleServiceSeparatesPublicAndAdminReads(t *testing.T) {
	repo := &articleRepoSpy{}
	svc := NewArticleService(repo, categoryRepoStub{}, nil)

	publicArticle, err := svc.GetBySlug(context.Background(), "draft")
	if err != nil {
		t.Fatalf("GetBySlug returned error: %v", err)
	}
	if !repo.publishedCalled || publicArticle.Status != domain.ArticleStatusPublished {
		t.Fatalf("public read should use published-only lookup, got %#v", publicArticle)
	}

	secureArticle, err := svc.GetSecureBySlug(context.Background(), "draft", 1, domain.RoleAdmin)
	if err != nil {
		t.Fatalf("GetSecureBySlug returned error: %v", err)
	}
	if !repo.secureCalled || secureArticle.Status != domain.ArticleStatusDraft {
		t.Fatalf("secure read should use unrestricted lookup, got %#v", secureArticle)
	}
}

func TestArticleServiceScopesSecureReadsForAuthors(t *testing.T) {
	repo := &articleRepoSpy{}
	svc := NewArticleService(repo, categoryRepoStub{}, nil)

	articles, total, err := svc.ListSecure(context.Background(), 1, 10, "", string(domain.ArticleStatusDraft), "notes", 7, domain.RoleAuthor)
	if err != nil {
		t.Fatalf("ListSecure returned error: %v", err)
	}
	if total != 1 || len(articles) != 1 || repo.authorListID != 7 {
		t.Fatalf("expected author-scoped list, total=%d articles=%#v author=%d", total, articles, repo.authorListID)
	}

	article, err := svc.GetSecureBySlug(context.Background(), "draft", 7, domain.RoleAuthor)
	if err != nil {
		t.Fatalf("GetSecureBySlug returned error: %v", err)
	}
	if article.Slug != "draft" || repo.authorFindID != 7 {
		t.Fatalf("expected author-scoped detail, article=%#v author=%d", article, repo.authorFindID)
	}
	if repo.secureCalled {
		t.Fatal("author secure reads should not use unrestricted lookup")
	}
}

func TestArticleServiceBuildsSeriesSummaryWithCorrectVisibility(t *testing.T) {
	seriesID := uint(1)
	repo := &articleRepoSpyWithSeries{seriesID: seriesID}
	seriesRepo := &seriesRepoSpy{}
	svc := NewArticleService(repo, categoryRepoStub{}, seriesRepo)

	publicArticle, err := svc.GetBySlug(context.Background(), "published")
	if err != nil {
		t.Fatalf("GetBySlug returned error: %v", err)
	}
	if publicArticle.Series == nil {
		t.Fatal("public article should include series summary")
	}
	if !seriesRepo.articlesPublishedCalled || publicArticle.Series.Total != 1 || publicArticle.Series.Prev != nil || publicArticle.Series.Next != nil {
		t.Fatalf("public summary should use published-only series articles, got %#v", publicArticle.Series)
	}

	secureArticle, err := svc.GetSecureBySlug(context.Background(), "draft", 1, domain.RoleAdmin)
	if err != nil {
		t.Fatalf("GetSecureBySlug returned error: %v", err)
	}
	if secureArticle.Series == nil {
		t.Fatal("admin article should include series summary")
	}
	if !seriesRepo.articlesSecureCalled || secureArticle.Series.Total != 2 || secureArticle.Series.Next == nil || secureArticle.Series.Next.Slug != "published" {
		t.Fatalf("secure summary should use unrestricted series articles, got %#v", secureArticle.Series)
	}
}

type articleRepoSpyWithSeries struct {
	seriesID uint
}

func (r *articleRepoSpyWithSeries) List(context.Context, int, int, string, string, string) ([]*domain.Article, int, error) {
	return nil, 0, nil
}
func (r *articleRepoSpyWithSeries) ListByAuthor(context.Context, int, int, string, string, string, uint) ([]*domain.Article, int, error) {
	return nil, 0, nil
}
func (r *articleRepoSpyWithSeries) FindBySlug(context.Context, string) (*domain.Article, error) {
	return &domain.Article{Slug: "draft", Title: "Draft", Status: domain.ArticleStatusDraft, SeriesID: &r.seriesID}, nil
}
func (r *articleRepoSpyWithSeries) FindBySlugForAuthor(context.Context, string, uint) (*domain.Article, error) {
	return &domain.Article{Slug: "draft", Title: "Draft", Status: domain.ArticleStatusDraft, SeriesID: &r.seriesID}, nil
}
func (r *articleRepoSpyWithSeries) FindPublishedBySlug(context.Context, string) (*domain.Article, error) {
	return &domain.Article{Slug: "published", Title: "Published", Status: domain.ArticleStatusPublished, SeriesID: &r.seriesID}, nil
}
func (r *articleRepoSpyWithSeries) Create(context.Context, *domain.Article) error { return nil }
func (r *articleRepoSpyWithSeries) Update(context.Context, *domain.Article) error { return nil }
func (r *articleRepoSpyWithSeries) Delete(context.Context, string) error          { return nil }
func (r *articleRepoSpyWithSeries) RecordView(context.Context, string, string, time.Time, time.Duration) (*domain.ArticleViewResult, error) {
	return &domain.ArticleViewResult{}, nil
}

type projectRepoSpy struct {
	publishedCalled bool
	secureCalled    bool
	authorListID    uint
	authorFindID    uint
}

func (r *projectRepoSpy) List(context.Context, int, int) ([]*domain.Project, int, error) {
	return nil, 0, nil
}
func (r *projectRepoSpy) ListSecure(context.Context, int, int) ([]*domain.Project, int, error) {
	return nil, 0, nil
}
func (r *projectRepoSpy) ListSecureByAuthor(_ context.Context, _ int, _ int, authorID uint) ([]*domain.Project, int, error) {
	r.authorListID = authorID
	return []*domain.Project{{Name: "draft", Status: "draft"}}, 1, nil
}
func (r *projectRepoSpy) FindBySlug(context.Context, string) (*domain.Project, error) {
	r.secureCalled = true
	return &domain.Project{Slug: "draft", Name: "draft", Status: "draft"}, nil
}
func (r *projectRepoSpy) FindBySlugForAuthor(_ context.Context, _ string, authorID uint) (*domain.Project, error) {
	r.authorFindID = authorID
	return &domain.Project{Slug: "draft", Name: "draft", Status: "draft"}, nil
}
func (r *projectRepoSpy) FindPublishedBySlug(context.Context, string) (*domain.Project, error) {
	r.publishedCalled = true
	return &domain.Project{Slug: "published", Name: "published", Status: "published"}, nil
}
func (r *projectRepoSpy) Create(context.Context, *domain.Project) error { return nil }
func (r *projectRepoSpy) Update(context.Context, *domain.Project) error { return nil }
func (r *projectRepoSpy) Delete(context.Context, string) error          { return nil }

func TestProjectServiceSeparatesPublicAndAdminReads(t *testing.T) {
	repo := &projectRepoSpy{}
	svc := NewProjectService(repo)

	publicProject, err := svc.GetBySlug(context.Background(), "draft")
	if err != nil {
		t.Fatalf("GetBySlug returned error: %v", err)
	}
	if !repo.publishedCalled || publicProject.Status != "published" {
		t.Fatalf("public read should use published-only lookup, got %#v", publicProject)
	}

	secureProject, err := svc.GetSecureBySlug(context.Background(), "draft", 1, domain.RoleAdmin)
	if err != nil {
		t.Fatalf("GetSecureBySlug returned error: %v", err)
	}
	if !repo.secureCalled || secureProject.Status != "draft" {
		t.Fatalf("secure read should use unrestricted lookup, got %#v", secureProject)
	}
}

func TestProjectServiceScopesSecureReadsForAuthors(t *testing.T) {
	repo := &projectRepoSpy{}
	svc := NewProjectService(repo)

	projects, total, err := svc.ListSecure(context.Background(), 1, 10, 7, domain.RoleAuthor)
	if err != nil {
		t.Fatalf("ListSecure returned error: %v", err)
	}
	if total != 1 || len(projects) != 1 || repo.authorListID != 7 {
		t.Fatalf("expected author-scoped list, total=%d projects=%#v author=%d", total, projects, repo.authorListID)
	}

	project, err := svc.GetSecureBySlug(context.Background(), "draft", 7, domain.RoleAuthor)
	if err != nil {
		t.Fatalf("GetSecureBySlug returned error: %v", err)
	}
	if project.Name != "draft" || repo.authorFindID != 7 {
		t.Fatalf("expected author-scoped detail, project=%#v author=%d", project, repo.authorFindID)
	}
	if repo.secureCalled {
		t.Fatal("author secure reads should not use unrestricted lookup")
	}
}

type seriesRepoSpy struct {
	listPublishedCalled     bool
	listSecureCalled        bool
	articlesPublishedCalled bool
	articlesSecureCalled    bool
}

func (r *seriesRepoSpy) List(context.Context) ([]*domain.Series, error) {
	r.listSecureCalled = true
	return []*domain.Series{{Slug: "all", Articles: []domain.Article{{Status: domain.ArticleStatusDraft}}}}, nil
}
func (r *seriesRepoSpy) ListPublished(context.Context) ([]*domain.Series, error) {
	r.listPublishedCalled = true
	return []*domain.Series{{Slug: "published", Articles: []domain.Article{{Status: domain.ArticleStatusPublished}}}}, nil
}
func (r *seriesRepoSpy) FindBySlug(context.Context, string) (*domain.Series, error) {
	return &domain.Series{ID: 1, Slug: "series", Title: "Series"}, nil
}
func (r *seriesRepoSpy) FindByID(context.Context, uint) (*domain.Series, error) {
	return &domain.Series{ID: 1, Slug: "series", Title: "Series"}, nil
}
func (r *seriesRepoSpy) Create(context.Context, *domain.Series) error { return nil }
func (r *seriesRepoSpy) Update(context.Context, *domain.Series) error { return nil }
func (r *seriesRepoSpy) Delete(context.Context, string) error         { return nil }
func (r *seriesRepoSpy) FindArticles(context.Context, uint) ([]*domain.Article, error) {
	r.articlesSecureCalled = true
	return []*domain.Article{
		{Slug: "draft", Title: "Draft", Status: domain.ArticleStatusDraft},
		{Slug: "published", Title: "Published", Status: domain.ArticleStatusPublished},
	}, nil
}
func (r *seriesRepoSpy) FindPublishedArticles(context.Context, uint) ([]*domain.Article, error) {
	r.articlesPublishedCalled = true
	return []*domain.Article{{Slug: "published", Status: domain.ArticleStatusPublished}}, nil
}

func TestSeriesServiceSeparatesPublicAndAdminReads(t *testing.T) {
	repo := &seriesRepoSpy{}
	svc := NewSeriesService(repo, &articleRepoSpy{})

	if _, err := svc.List(context.Background()); err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if !repo.listPublishedCalled {
		t.Fatal("public series list should use published-only list")
	}

	publicSeries, err := svc.GetBySlug(context.Background(), "series")
	if err != nil {
		t.Fatalf("GetBySlug returned error: %v", err)
	}
	if !repo.articlesPublishedCalled || publicSeries.Articles[0].Status != domain.ArticleStatusPublished {
		t.Fatalf("public series detail should use published-only articles, got %#v", publicSeries.Articles)
	}

	if _, err := svc.ListSecure(context.Background()); err != nil {
		t.Fatalf("ListSecure returned error: %v", err)
	}
	if !repo.listSecureCalled {
		t.Fatal("secure series list should use unrestricted list")
	}

	secureSeries, err := svc.GetSecureBySlug(context.Background(), "series")
	if err != nil {
		t.Fatalf("GetSecureBySlug returned error: %v", err)
	}
	if !repo.articlesSecureCalled || secureSeries.Articles[0].Status != domain.ArticleStatusDraft {
		t.Fatalf("secure series detail should use unrestricted articles, got %#v", secureSeries.Articles)
	}
}
