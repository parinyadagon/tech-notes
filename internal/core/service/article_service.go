package service

import (
	"context"
	"time"

	"personal-bloggx/internal/core/domain"
	"personal-bloggx/internal/core/port"
)

type articleService struct {
	articleRepo  port.ArticleRepository
	categoryRepo port.CategoryRepository
}

// NewArticleService constructs an ArticleService.
func NewArticleService(articleRepo port.ArticleRepository, categoryRepo port.CategoryRepository) port.ArticleService {
	return &articleService{articleRepo: articleRepo, categoryRepo: categoryRepo}
}

func (s *articleService) List(ctx context.Context, page, limit int, tag, status string) ([]*domain.Post, int, error) {
	return s.articleRepo.List(ctx, page, limit, tag, status)
}

func (s *articleService) GetBySlug(ctx context.Context, slug string) (*domain.Post, error) {
	return s.articleRepo.FindBySlug(ctx, slug)
}

func (s *articleService) Create(ctx context.Context, input domain.CreateArticleInput) (*domain.Post, error) {
	date, err := time.Parse("2006-01-02", input.Date)
	if err != nil {
		return nil, domain.ErrInvalidInput
	}
	authorID := input.AuthorID
	status := domain.PostStatusDraft
	if input.Status == string(domain.PostStatusPublished) {
		status = domain.PostStatusPublished
	}
	post := &domain.Post{
		Slug:        input.Slug,
		Title:       input.Title,
		Description: input.Description,
		Content:     input.Content,
		ReadingTime: input.ReadingTime,
		Date:        date,
		AuthorID:    &authorID,
		Status:      status,
	}
	if err := s.articleRepo.Create(ctx, post); err != nil {
		return nil, err
	}
	if len(input.Tags) > 0 {
		tags, err := s.resolveTags(ctx, input.Tags)
		if err != nil {
			return nil, err
		}
		if err := s.categoryRepo.SyncArticleTags(ctx, post.ID, tags); err != nil {
			return nil, err
		}
		post.Tags = dereferTags(tags)
	}
	return post, nil
}

func (s *articleService) Update(ctx context.Context, slug string, input domain.UpdateArticleInput, callerID uint, callerRole domain.Role) (*domain.Post, error) {
	post, err := s.articleRepo.FindBySlug(ctx, slug)
	if err != nil {
		return nil, domain.ErrNotFound
	}
	if callerRole != domain.RoleAdmin && (post.AuthorID == nil || *post.AuthorID != callerID) {
		return nil, domain.ErrForbidden
	}
	if input.Title != nil {
		post.Title = *input.Title
	}
	if input.Description != nil {
		post.Description = *input.Description
	}
	if input.Content != nil {
		post.Content = *input.Content
	}
	if input.ReadingTime != nil {
		post.ReadingTime = *input.ReadingTime
	}
	if input.Date != nil {
		d, err := time.Parse("2006-01-02", *input.Date)
		if err != nil {
			return nil, domain.ErrInvalidInput
		}
		post.Date = d
	}
	if input.Status != nil {
		s := domain.PostStatus(*input.Status)
		if s != domain.PostStatusDraft && s != domain.PostStatusPublished {
			return nil, domain.ErrInvalidInput
		}
		post.Status = s
	}
	if err := s.articleRepo.Update(ctx, post); err != nil {
		return nil, err
	}
	if input.Tags != nil {
		tags, err := s.resolveTags(ctx, input.Tags)
		if err != nil {
			return nil, err
		}
		if err := s.categoryRepo.SyncArticleTags(ctx, post.ID, tags); err != nil {
			return nil, err
		}
		post.Tags = dereferTags(tags)
	}
	return post, nil
}

func (s *articleService) Delete(ctx context.Context, slug string, callerID uint, callerRole domain.Role) error {
	post, err := s.articleRepo.FindBySlug(ctx, slug)
	if err != nil {
		return domain.ErrNotFound
	}
	if callerRole != domain.RoleAdmin && (post.AuthorID == nil || *post.AuthorID != callerID) {
		return domain.ErrForbidden
	}
	return s.articleRepo.Delete(ctx, slug)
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
