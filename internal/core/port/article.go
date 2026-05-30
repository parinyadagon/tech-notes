package port

import (
	"context"
	"time"

	"personal-bloggx/internal/core/domain"
)

// ArticleService is the input port for article management.
type ArticleService interface {
	List(ctx context.Context, page, limit int, tag, status, search string) ([]*domain.Article, int, error)
	ListSecure(ctx context.Context, page, limit int, tag, status, search string, callerID uint, callerRole domain.Role) ([]*domain.Article, int, error)
	GetBySlug(ctx context.Context, slug string) (*domain.Article, error)
	GetSecureBySlug(ctx context.Context, slug string, callerID uint, callerRole domain.Role) (*domain.Article, error)
	Create(ctx context.Context, input domain.CreateArticleInput) (*domain.Article, error)
	Update(ctx context.Context, slug string, input domain.UpdateArticleInput, callerID uint, callerRole domain.Role) (*domain.Article, error)
	Delete(ctx context.Context, slug string, callerID uint, callerRole domain.Role) error
	RecordView(ctx context.Context, slug, visitorHash string) (*domain.ArticleViewResult, error)
}

// ArticleRepository is the output port for article persistence.
type ArticleRepository interface {
	List(ctx context.Context, page, limit int, tag, status, search string) ([]*domain.Article, int, error)
	ListByAuthor(ctx context.Context, page, limit int, tag, status, search string, authorID uint) ([]*domain.Article, int, error)
	FindBySlug(ctx context.Context, slug string) (*domain.Article, error)
	FindBySlugForAuthor(ctx context.Context, slug string, authorID uint) (*domain.Article, error)
	FindPublishedBySlug(ctx context.Context, slug string) (*domain.Article, error)
	Create(ctx context.Context, article *domain.Article) error
	Update(ctx context.Context, article *domain.Article) error
	Delete(ctx context.Context, slug string) error
	RecordView(ctx context.Context, slug, visitorHash string, viewedAt time.Time, dedupeWindow time.Duration) (*domain.ArticleViewResult, error)
}

// CategoryRepository is the output port for tag/category persistence.
type CategoryRepository interface {
	FindOrCreate(ctx context.Context, name string) (*domain.Tag, error)
	FindByArticleID(ctx context.Context, articleID uint) ([]*domain.Tag, error)
	SyncArticleTags(ctx context.Context, articleID uint, tags []*domain.Tag) error
}
