package port

import (
	"context"

	"personal-bloggx/internal/core/domain"
)

// ArticleService is the input port for post management.
type ArticleService interface {
	List(ctx context.Context, page, limit int, tag, status string) ([]*domain.Post, int, error)
	GetBySlug(ctx context.Context, slug string) (*domain.Post, error)
	Create(ctx context.Context, input domain.CreateArticleInput) (*domain.Post, error)
	Update(ctx context.Context, slug string, input domain.UpdateArticleInput, callerID uint, callerRole domain.Role) (*domain.Post, error)
	Delete(ctx context.Context, slug string, callerID uint, callerRole domain.Role) error
}

// ArticleRepository is the output port for post persistence.
type ArticleRepository interface {
	List(ctx context.Context, page, limit int, tag, status string) ([]*domain.Post, int, error)
	FindBySlug(ctx context.Context, slug string) (*domain.Post, error)
	Create(ctx context.Context, post *domain.Post) error
	Update(ctx context.Context, post *domain.Post) error
	Delete(ctx context.Context, slug string) error
}

// CategoryRepository is the output port for tag/category persistence.
type CategoryRepository interface {
	FindOrCreate(ctx context.Context, name string) (*domain.Tag, error)
	FindByArticleID(ctx context.Context, articleID uint) ([]*domain.Tag, error)
	SyncArticleTags(ctx context.Context, articleID uint, tags []*domain.Tag) error
}
