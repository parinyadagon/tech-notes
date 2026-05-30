package service

import (
	"context"

	"personal-bloggx/internal/core/domain"
	"personal-bloggx/internal/core/port"
)

type seriesService struct {
	seriesRepo  port.SeriesRepository
	articleRepo port.ArticleRepository
}

// NewSeriesService constructs a SeriesService.
func NewSeriesService(seriesRepo port.SeriesRepository, articleRepo port.ArticleRepository) port.SeriesService {
	return &seriesService{seriesRepo: seriesRepo, articleRepo: articleRepo}
}

func (s *seriesService) List(ctx context.Context) ([]*domain.Series, error) {
	return s.seriesRepo.ListPublished(ctx)
}

func (s *seriesService) ListSecure(ctx context.Context) ([]*domain.Series, error) {
	return s.seriesRepo.List(ctx)
}

func (s *seriesService) GetBySlug(ctx context.Context, slug string) (*domain.Series, error) {
	return s.getBySlug(ctx, slug, true)
}

func (s *seriesService) GetSecureBySlug(ctx context.Context, slug string) (*domain.Series, error) {
	return s.getBySlug(ctx, slug, false)
}

func (s *seriesService) getBySlug(ctx context.Context, slug string, publishedOnly bool) (*domain.Series, error) {
	series, err := s.seriesRepo.FindBySlug(ctx, slug)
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
	for _, a := range articles {
		series.Articles = append(series.Articles, *a)
	}
	return series, nil
}

func (s *seriesService) Create(ctx context.Context, input domain.CreateSeriesInput) (*domain.Series, error) {
	if input.Slug == "" || input.Title == "" {
		return nil, domain.ErrInvalidInput
	}
	series := &domain.Series{
		Slug:        input.Slug,
		Title:       input.Title,
		Description: input.Description,
	}
	if err := s.seriesRepo.Create(ctx, series); err != nil {
		return nil, err
	}
	return series, nil
}

func (s *seriesService) Update(ctx context.Context, slug string, input domain.UpdateSeriesInput) (*domain.Series, error) {
	series, err := s.seriesRepo.FindBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	if input.Title != nil {
		series.Title = *input.Title
	}
	if input.Description != nil {
		series.Description = *input.Description
	}
	if err := s.seriesRepo.Update(ctx, series); err != nil {
		return nil, err
	}
	return series, nil
}

func (s *seriesService) Delete(ctx context.Context, slug string) error {
	_, err := s.seriesRepo.FindBySlug(ctx, slug)
	if err != nil {
		return err
	}
	return s.seriesRepo.Delete(ctx, slug)
}

func (s *seriesService) AssignArticle(ctx context.Context, articleSlug string, input domain.AssignSeriesInput, callerID uint, callerRole domain.Role) error {
	article, err := s.articleRepo.FindBySlug(ctx, articleSlug)
	if err != nil {
		return err
	}
	if !canManageArticle(article, callerID, callerRole) {
		return domain.ErrForbidden
	}

	if input.SeriesSlug == nil || *input.SeriesSlug == "" {
		// Remove from series
		article.SeriesID = nil
		article.SeriesPosition = nil
		return s.articleRepo.Update(ctx, article)
	}

	series, err := s.seriesRepo.FindBySlug(ctx, *input.SeriesSlug)
	if err != nil {
		return err
	}

	article.SeriesID = &series.ID
	if input.Position != nil {
		article.SeriesPosition = input.Position
	} else {
		// Append at the end
		existing, err := s.seriesRepo.FindArticles(ctx, series.ID)
		if err != nil {
			return err
		}
		pos := len(existing) + 1
		// If article is already in this series, don't increment
		for _, a := range existing {
			if a.Slug == articleSlug {
				pos = len(existing)
				break
			}
		}
		article.SeriesPosition = &pos
	}
	return s.articleRepo.Update(ctx, article)
}

func (s *seriesService) BatchAssignArticles(ctx context.Context, input domain.BatchAssignArticlesInput, callerID uint, callerRole domain.Role) error {
	series, err := s.seriesRepo.FindBySlug(ctx, input.SeriesSlug)
	if err != nil {
		return err
	}
	articles := make([]*domain.Article, 0, len(input.Articles))
	for _, item := range input.Articles {
		article, err := s.articleRepo.FindBySlug(ctx, item.ArticleSlug)
		if err != nil {
			return err
		}
		if !canManageArticle(article, callerID, callerRole) {
			return domain.ErrForbidden
		}
		articles = append(articles, article)
	}
	for i, item := range input.Articles {
		article := articles[i]
		pos := item.Position
		article.SeriesID = &series.ID
		article.SeriesPosition = &pos
		if err := s.articleRepo.Update(ctx, article); err != nil {
			return err
		}
	}
	return nil
}

func canManageArticle(article *domain.Article, callerID uint, callerRole domain.Role) bool {
	if callerRole == domain.RoleAdmin {
		return true
	}
	return article.AuthorID != nil && *article.AuthorID == callerID
}

// buildSeriesSummary populates SeriesSummary on an article given all series articles.
func buildSeriesSummary(article *domain.Article, seriesSlug, seriesTitle string, all []*domain.Article) {
	total := len(all)
	var pos int
	var prev, next *domain.SeriesNav
	for i, a := range all {
		if a.Slug == article.Slug {
			pos = i + 1
			if i > 0 {
				prev = &domain.SeriesNav{Slug: all[i-1].Slug, Title: all[i-1].Title}
			}
			if i < total-1 {
				next = &domain.SeriesNav{Slug: all[i+1].Slug, Title: all[i+1].Title}
			}
			break
		}
	}
	if pos == 0 {
		return
	}
	article.Series = &domain.SeriesSummary{
		Slug:     seriesSlug,
		Title:    seriesTitle,
		Position: pos,
		Total:    total,
		Prev:     prev,
		Next:     next,
	}
}
