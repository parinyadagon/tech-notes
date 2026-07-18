package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"tech-notes/internal/core/domain"
)

type articleRepositoryRecorder struct {
	article        *domain.Article
	created        *domain.Article
	updated        *domain.Article
	deletedSlug    string
	recordedSlug   string
	recordedHash   string
	recordedAt     time.Time
	recordedWindow time.Duration
}

func (r *articleRepositoryRecorder) List(context.Context, int, int, string, string, string) ([]*domain.Article, int, error) {
	return nil, 0, nil
}

func (r *articleRepositoryRecorder) ListByAuthor(context.Context, int, int, string, string, string, uint) ([]*domain.Article, int, error) {
	return nil, 0, nil
}

func (r *articleRepositoryRecorder) FindBySlug(context.Context, string) (*domain.Article, error) {
	if r.article == nil {
		return nil, domain.ErrNotFound
	}
	return r.article, nil
}

func (r *articleRepositoryRecorder) FindBySlugForAuthor(context.Context, string, uint) (*domain.Article, error) {
	if r.article == nil {
		return nil, domain.ErrNotFound
	}
	return r.article, nil
}

func (r *articleRepositoryRecorder) FindPublishedBySlug(context.Context, string) (*domain.Article, error) {
	if r.article == nil {
		return nil, domain.ErrNotFound
	}
	return r.article, nil
}

func (r *articleRepositoryRecorder) Create(_ context.Context, article *domain.Article) error {
	article.ID = 42
	r.created = article
	return nil
}

func (r *articleRepositoryRecorder) Update(_ context.Context, article *domain.Article) error {
	r.updated = article
	return nil
}

func (r *articleRepositoryRecorder) Delete(_ context.Context, slug string) error {
	r.deletedSlug = slug
	return nil
}

func (r *articleRepositoryRecorder) RecordView(_ context.Context, slug, visitorHash string, viewedAt time.Time, dedupeWindow time.Duration) (*domain.ArticleViewResult, error) {
	r.recordedSlug = slug
	r.recordedHash = visitorHash
	r.recordedAt = viewedAt
	r.recordedWindow = dedupeWindow
	return &domain.ArticleViewResult{Counted: true, ViewCount: 2}, nil
}

type articleCategoryRepositoryRecorder struct {
	foundNames      []string
	syncedArticleID uint
	syncedTags      []*domain.Tag
}

func (r *articleCategoryRepositoryRecorder) FindOrCreate(_ context.Context, name string) (*domain.Tag, error) {
	r.foundNames = append(r.foundNames, name)
	return &domain.Tag{ID: uint(len(r.foundNames)), Name: name}, nil
}

func (r *articleCategoryRepositoryRecorder) FindByArticleID(context.Context, uint) ([]*domain.Tag, error) {
	return nil, nil
}

func (r *articleCategoryRepositoryRecorder) SyncArticleTags(_ context.Context, articleID uint, tags []*domain.Tag) error {
	r.syncedArticleID = articleID
	r.syncedTags = tags
	return nil
}

func TestArticleServiceCreateDefaultsDraftAndSyncsTags(t *testing.T) {
	articleRepo := &articleRepositoryRecorder{}
	categoryRepo := &articleCategoryRepositoryRecorder{}
	svc := NewArticleService(articleRepo, categoryRepo, nil)

	article, err := svc.Create(context.Background(), domain.CreateArticleInput{
		Slug:        "post",
		Title:       "Post",
		Description: "Description",
		SeoKeywords: []string{"go guide", "testing guide", "go guide"},
		Content:     "Body",
		ReadingTime: "3 min read",
		Date:        "2026-05-30",
		Tags:        []string{"go", "testing"},
		AuthorID:    7,
	})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	if articleRepo.created == nil {
		t.Fatal("repository Create should be called")
	}
	if article.Status != domain.ArticleStatusDraft {
		t.Fatalf("expected default draft status, got %q", article.Status)
	}
	if article.AuthorID == nil || *article.AuthorID != 7 {
		t.Fatalf("expected author id 7, got %#v", article.AuthorID)
	}
	if article.Date.Format("2006-01-02") != "2026-05-30" {
		t.Fatalf("expected parsed date, got %s", article.Date.Format("2006-01-02"))
	}
	if len(article.SeoKeywords) != 2 || article.SeoKeywords[0] != "go guide" || article.SeoKeywords[1] != "testing guide" {
		t.Fatalf("expected SEO keywords deduped on create, got %#v", article.SeoKeywords)
	}
	if categoryRepo.syncedArticleID != 42 {
		t.Fatalf("expected tags synced to created article id 42, got %d", categoryRepo.syncedArticleID)
	}
	if len(categoryRepo.foundNames) != 2 || categoryRepo.foundNames[0] != "go" || categoryRepo.foundNames[1] != "testing" {
		t.Fatalf("expected tag lookup order preserved, got %#v", categoryRepo.foundNames)
	}
	if len(article.Tags) != 2 || article.Tags[0].Name != "go" || article.Tags[1].Name != "testing" {
		t.Fatalf("expected returned article tags, got %#v", article.Tags)
	}
}

func TestArticleServiceRejectsInvalidCreateStatus(t *testing.T) {
	articleRepo := &articleRepositoryRecorder{}
	svc := NewArticleService(articleRepo, &articleCategoryRepositoryRecorder{}, nil)

	_, err := svc.Create(context.Background(), domain.CreateArticleInput{
		Slug:     "post",
		Title:    "Post",
		Content:  "Body",
		Date:     "2026-05-30",
		AuthorID: 7,
		Status:   "archived",
	})
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
	if articleRepo.created != nil {
		t.Fatal("repository Create should not be called for invalid status")
	}
}

func TestArticleServicePreventsAuthorUpdatingSomeoneElsesArticle(t *testing.T) {
	ownerID := uint(7)
	articleRepo := &articleRepositoryRecorder{
		article: &domain.Article{ID: 42, Slug: "post", AuthorID: &ownerID},
	}
	svc := NewArticleService(articleRepo, &articleCategoryRepositoryRecorder{}, nil)
	nextTitle := "New title"

	_, err := svc.Update(context.Background(), "post", domain.UpdateArticleInput{Title: &nextTitle}, 8, domain.RoleAuthor)
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
	if articleRepo.updated != nil {
		t.Fatal("repository Update should not be called when caller is not owner")
	}
}

func TestArticleServiceUpdateAppliesFieldsStatusAndTags(t *testing.T) {
	ownerID := uint(7)
	articleRepo := &articleRepositoryRecorder{
		article: &domain.Article{
			ID:          42,
			Slug:        "post",
			Title:       "Old title",
			Description: "Old description",
			Content:     "Old body",
			ReadingTime: "2 min read",
			Date:        time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC),
			AuthorID:    &ownerID,
			Status:      domain.ArticleStatusDraft,
		},
	}
	categoryRepo := &articleCategoryRepositoryRecorder{}
	svc := NewArticleService(articleRepo, categoryRepo, nil)
	title := "Updated title"
	slug := "updated-post"
	description := "Updated description"
	content := "Updated body"
	seoKeywords := []string{"updated keyword"}
	readingTime := "5 min read"
	date := "2026-05-30"
	status := string(domain.ArticleStatusPublished)

	article, err := svc.Update(context.Background(), "post", domain.UpdateArticleInput{
		Slug:        &slug,
		Title:       &title,
		Description: &description,
		SeoKeywords: seoKeywords,
		Content:     &content,
		ReadingTime: &readingTime,
		Date:        &date,
		Tags:        []string{"go", "testing"},
		Status:      &status,
	}, 7, domain.RoleAuthor)
	if err != nil {
		t.Fatalf("Update returned error: %v", err)
	}
	if articleRepo.updated == nil {
		t.Fatal("repository Update should be called")
	}
	if article.Slug != slug || article.Title != title || article.Description != description || article.Content != content || article.ReadingTime != readingTime {
		t.Fatalf("expected updated text fields, got %#v", article)
	}
	if len(article.SeoKeywords) != 1 || article.SeoKeywords[0] != "updated keyword" {
		t.Fatalf("expected updated SEO keywords, got %#v", article.SeoKeywords)
	}
	if article.Date.Format("2006-01-02") != date {
		t.Fatalf("expected updated date %s, got %s", date, article.Date.Format("2006-01-02"))
	}
	if article.Status != domain.ArticleStatusPublished {
		t.Fatalf("expected published status, got %q", article.Status)
	}
	if categoryRepo.syncedArticleID != 42 {
		t.Fatalf("expected tags synced to article 42, got %d", categoryRepo.syncedArticleID)
	}
	if len(article.Tags) != 2 || article.Tags[0].Name != "go" || article.Tags[1].Name != "testing" {
		t.Fatalf("expected returned tags, got %#v", article.Tags)
	}
}

func TestArticleServiceRejectsInvalidUpdateStatus(t *testing.T) {
	ownerID := uint(7)
	articleRepo := &articleRepositoryRecorder{
		article: &domain.Article{ID: 42, Slug: "post", AuthorID: &ownerID, Status: domain.ArticleStatusDraft},
	}
	svc := NewArticleService(articleRepo, &articleCategoryRepositoryRecorder{}, nil)
	status := "archived"

	_, err := svc.Update(context.Background(), "post", domain.UpdateArticleInput{Status: &status}, 7, domain.RoleAuthor)
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
	if articleRepo.updated != nil {
		t.Fatal("repository Update should not be called for invalid status")
	}
}

func TestArticleServiceDeleteAllowsOwnerAndPreventsOtherAuthors(t *testing.T) {
	ownerID := uint(7)
	articleRepo := &articleRepositoryRecorder{
		article: &domain.Article{ID: 42, Slug: "post", AuthorID: &ownerID},
	}
	svc := NewArticleService(articleRepo, &articleCategoryRepositoryRecorder{}, nil)

	if err := svc.Delete(context.Background(), "post", 8, domain.RoleAuthor); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected forbidden for non-owner author, got %v", err)
	}
	if articleRepo.deletedSlug != "" {
		t.Fatalf("delete should not be called for forbidden caller, got %q", articleRepo.deletedSlug)
	}

	if err := svc.Delete(context.Background(), "post", 7, domain.RoleAuthor); err != nil {
		t.Fatalf("Delete returned error for owner: %v", err)
	}
	if articleRepo.deletedSlug != "post" {
		t.Fatalf("expected deleted slug post, got %q", articleRepo.deletedSlug)
	}
}

func TestArticleServiceRecordViewValidatesInputAndUsesDedupeWindow(t *testing.T) {
	articleRepo := &articleRepositoryRecorder{}
	svc := NewArticleService(articleRepo, &articleCategoryRepositoryRecorder{}, nil)

	if _, err := svc.RecordView(context.Background(), "", "hash"); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected invalid input for blank slug, got %v", err)
	}
	if _, err := svc.RecordView(context.Background(), "post", ""); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected invalid input for blank visitor hash, got %v", err)
	}

	result, err := svc.RecordView(context.Background(), "post", "visitor-hash")
	if err != nil {
		t.Fatalf("RecordView returned error: %v", err)
	}
	if !result.Counted || result.ViewCount != 2 {
		t.Fatalf("unexpected result: %#v", result)
	}
	if articleRepo.recordedSlug != "post" || articleRepo.recordedHash != "visitor-hash" {
		t.Fatalf("expected slug/hash passed to repository, got %q/%q", articleRepo.recordedSlug, articleRepo.recordedHash)
	}
	if articleRepo.recordedWindow != articleViewDedupeWindow {
		t.Fatalf("expected dedupe window %s, got %s", articleViewDedupeWindow, articleRepo.recordedWindow)
	}
	if articleRepo.recordedAt.IsZero() || articleRepo.recordedAt.Location() != time.UTC {
		t.Fatalf("expected UTC viewedAt timestamp, got %v", articleRepo.recordedAt)
	}
}
