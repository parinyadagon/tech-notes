package port

import (
	"context"

	"personal-bloggx/internal/core/domain"
)

// SeriesService is the input port for series management.
type SeriesService interface {
	List(ctx context.Context) ([]*domain.Series, error)
	ListSecure(ctx context.Context) ([]*domain.Series, error)
	GetBySlug(ctx context.Context, slug string) (*domain.Series, error)
	GetSecureBySlug(ctx context.Context, slug string) (*domain.Series, error)
	Create(ctx context.Context, input domain.CreateSeriesInput) (*domain.Series, error)
	Update(ctx context.Context, slug string, input domain.UpdateSeriesInput) (*domain.Series, error)
	Delete(ctx context.Context, slug string) error
	AssignArticle(ctx context.Context, articleSlug string, input domain.AssignSeriesInput, callerID uint, callerRole domain.Role) error
	BatchAssignArticles(ctx context.Context, input domain.BatchAssignArticlesInput, callerID uint, callerRole domain.Role) error
}

// SeriesRepository is the output port for series persistence.
type SeriesRepository interface {
	List(ctx context.Context) ([]*domain.Series, error)
	ListPublished(ctx context.Context) ([]*domain.Series, error)
	FindBySlug(ctx context.Context, slug string) (*domain.Series, error)
	FindByID(ctx context.Context, id uint) (*domain.Series, error)
	Create(ctx context.Context, s *domain.Series) error
	Update(ctx context.Context, s *domain.Series) error
	Delete(ctx context.Context, slug string) error
	// FindArticles returns all articles in a series ordered by position.
	FindArticles(ctx context.Context, seriesID uint) ([]*domain.Article, error)
	// FindPublishedArticles returns published articles in a series ordered by position.
	FindPublishedArticles(ctx context.Context, seriesID uint) ([]*domain.Article, error)
}
