package service

import (
	"context"
	"strings"
	"time"

	"tech-notes/internal/core/domain"
	"tech-notes/internal/core/port"
)

const articleViewDedupeWindow = 30 * time.Minute

type articleService struct {
	articleRepo  port.ArticleRepository
	categoryRepo port.CategoryRepository
	seriesRepo   port.SeriesRepository
}

// NewArticleService constructs an ArticleService.
func NewArticleService(articleRepo port.ArticleRepository, categoryRepo port.CategoryRepository, seriesRepo port.SeriesRepository) port.ArticleService {
	return &articleService{articleRepo: articleRepo, categoryRepo: categoryRepo, seriesRepo: seriesRepo}
}

func (s *articleService) List(ctx context.Context, page, limit int, tag, status, search string) ([]*domain.Article, int, error) {
	return s.articleRepo.List(ctx, page, limit, tag, status, search)
}

func (s *articleService) ListSecure(ctx context.Context, page, limit int, tag, status, search string, callerID uint, callerRole domain.Role) ([]*domain.Article, int, error) {
	if callerRole == domain.RoleAdmin {
		return s.articleRepo.List(ctx, page, limit, tag, status, search)
	}
	return s.articleRepo.ListByAuthor(ctx, page, limit, tag, status, search, callerID)
}

func (s *articleService) GetBySlug(ctx context.Context, slug string) (*domain.Article, error) {
	article, err := s.articleRepo.FindPublishedBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	return s.withSeriesSummary(ctx, article, true)
}

func (s *articleService) GetSecureBySlug(ctx context.Context, slug string, callerID uint, callerRole domain.Role) (*domain.Article, error) {
	var (
		article *domain.Article
		err     error
	)
	if callerRole == domain.RoleAdmin {
		article, err = s.articleRepo.FindBySlug(ctx, slug)
	} else {
		article, err = s.articleRepo.FindBySlugForAuthor(ctx, slug, callerID)
	}
	if err != nil {
		return nil, err
	}
	return s.withSeriesSummary(ctx, article, false)
}

func (s *articleService) Create(ctx context.Context, input domain.CreateArticleInput) (*domain.Article, error) {
	date, err := time.Parse("2006-01-02", input.Date)
	if err != nil {
		return nil, domain.ErrInvalidInput
	}
	authorID := input.AuthorID
	status := domain.ArticleStatusDraft
	switch input.Status {
	case "", string(domain.ArticleStatusDraft):
	case string(domain.ArticleStatusPublished):
		status = domain.ArticleStatusPublished
	default:
		return nil, domain.ErrInvalidInput
	}
	article := &domain.Article{
		Slug:        input.Slug,
		Title:       input.Title,
		Description: input.Description,
		SeoKeywords: nonNilStrings(uniqueNames(input.SeoKeywords)),
		Content:     input.Content,
		ReadingTime: input.ReadingTime,
		Date:        date,
		AuthorID:    &authorID,
		Status:      status,
	}
	if err := s.articleRepo.Create(ctx, article); err != nil {
		return nil, err
	}
	if len(input.Tags) > 0 {
		tags, err := s.resolveTags(ctx, input.Tags)
		if err != nil {
			return nil, err
		}
		if err := s.categoryRepo.SyncArticleTags(ctx, article.ID, tags); err != nil {
			return nil, err
		}
		article.Tags = dereferTags(tags)
	}
	return article, nil
}

func (s *articleService) Update(ctx context.Context, slug string, input domain.UpdateArticleInput, callerID uint, callerRole domain.Role) (*domain.Article, error) {
	article, err := s.articleRepo.FindBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	if callerRole != domain.RoleAdmin && (article.AuthorID == nil || *article.AuthorID != callerID) {
		return nil, domain.ErrForbidden
	}
	if input.Slug != nil {
		if *input.Slug == "" {
			return nil, domain.ErrInvalidInput
		}
		article.Slug = *input.Slug
	}
	if input.Title != nil {
		article.Title = *input.Title
	}
	if input.Description != nil {
		article.Description = *input.Description
	}
	if input.SeoKeywords != nil {
		article.SeoKeywords = nonNilStrings(uniqueNames(input.SeoKeywords))
	}
	if input.Content != nil {
		article.Content = *input.Content
	}
	if input.ReadingTime != nil {
		article.ReadingTime = *input.ReadingTime
	}
	if input.Date != nil {
		d, err := time.Parse("2006-01-02", *input.Date)
		if err != nil {
			return nil, domain.ErrInvalidInput
		}
		article.Date = d
	}
	if input.Status != nil {
		s := domain.ArticleStatus(*input.Status)
		if s != domain.ArticleStatusDraft && s != domain.ArticleStatusPublished {
			return nil, domain.ErrInvalidInput
		}
		article.Status = s
	}
	if err := s.articleRepo.Update(ctx, article); err != nil {
		return nil, err
	}
	if input.Tags != nil {
		tags, err := s.resolveTags(ctx, input.Tags)
		if err != nil {
			return nil, err
		}
		if err := s.categoryRepo.SyncArticleTags(ctx, article.ID, tags); err != nil {
			return nil, err
		}
		article.Tags = dereferTags(tags)
	}
	return article, nil
}

func (s *articleService) Delete(ctx context.Context, slug string, callerID uint, callerRole domain.Role) error {
	article, err := s.articleRepo.FindBySlug(ctx, slug)
	if err != nil {
		return err
	}
	if callerRole != domain.RoleAdmin && (article.AuthorID == nil || *article.AuthorID != callerID) {
		return domain.ErrForbidden
	}
	return s.articleRepo.Delete(ctx, slug)
}

func (s *articleService) RecordView(ctx context.Context, slug, visitorHash string) (*domain.ArticleViewResult, error) {
	if slug == "" || visitorHash == "" {
		return nil, domain.ErrInvalidInput
	}
	return s.articleRepo.RecordView(ctx, slug, visitorHash, time.Now().UTC(), articleViewDedupeWindow)
}

func (s *articleService) resolveTags(ctx context.Context, names []string) ([]*domain.Tag, error) {
	tags := make([]*domain.Tag, 0, len(names))
	for _, name := range names {
		tag, err := s.categoryRepo.FindOrCreate(ctx, name)
		if err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	return tags, nil
}

func dereferTags(tags []*domain.Tag) []domain.Tag {
	out := make([]domain.Tag, len(tags))
	for i, t := range tags {
		out[i] = *t
	}
	return out
}

func nonNilStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func uniqueNames(values []string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, value := range values {
		name := strings.TrimSpace(value)
		if name == "" {
			continue
		}
		key := strings.ToLower(name)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, name)
	}
	return out
}

func (s *articleService) withSeriesSummary(ctx context.Context, article *domain.Article, publishedOnly bool) (*domain.Article, error) {
	if article.SeriesID == nil || s.seriesRepo == nil {
		return article, nil
	}
	series, err := s.seriesRepo.FindByID(ctx, *article.SeriesID)
	if err != nil {
		return nil, err
	}
	var articles []*domain.Article
	if publishedOnly {
		articles, err = s.seriesRepo.FindPublishedArticles(ctx, series.ID)
	} else {
		articles, err = s.seriesRepo.FindArticles(ctx, series.ID)
	}
	if err != nil {
		return nil, err
	}
	buildSeriesSummary(article, series.Slug, series.Title, articles)
	return article, nil
}
