package port

import (
	"context"

	"personal-bloggx/internal/core/domain"
)

// ProjectService is the input port for project management.
type ProjectService interface {
	List(ctx context.Context, page, limit int) ([]*domain.Project, int, error)
	ListSecure(ctx context.Context, page, limit int, callerID uint, callerRole domain.Role) ([]*domain.Project, int, error)
	GetBySlug(ctx context.Context, slug string) (*domain.Project, error)
	GetSecureBySlug(ctx context.Context, slug string, callerID uint, callerRole domain.Role) (*domain.Project, error)
	Create(ctx context.Context, input domain.CreateProjectInput) (*domain.Project, error)
	Update(ctx context.Context, slug string, input domain.UpdateProjectInput, callerID uint, callerRole domain.Role) (*domain.Project, error)
	Delete(ctx context.Context, slug string, callerID uint, callerRole domain.Role) error
}

// ProjectRepository is the output port for project persistence.
type ProjectRepository interface {
	List(ctx context.Context, page, limit int) ([]*domain.Project, int, error)
	ListSecure(ctx context.Context, page, limit int) ([]*domain.Project, int, error)
	ListSecureByAuthor(ctx context.Context, page, limit int, authorID uint) ([]*domain.Project, int, error)
	FindBySlug(ctx context.Context, slug string) (*domain.Project, error)
	FindBySlugForAuthor(ctx context.Context, slug string, authorID uint) (*domain.Project, error)
	FindPublishedBySlug(ctx context.Context, slug string) (*domain.Project, error)
	Create(ctx context.Context, project *domain.Project) error
	Update(ctx context.Context, project *domain.Project) error
	Delete(ctx context.Context, slug string) error
}
