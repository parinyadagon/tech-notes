package port

import (
	"context"

	"personal-bloggx/internal/core/domain"
)

// ProjectService is the input port for project management.
type ProjectService interface {
	List(ctx context.Context, page, limit int) ([]*domain.Project, int, error)
	ListSecure(ctx context.Context, page, limit int, callerID uint, callerRole domain.Role) ([]*domain.Project, int, error)
	GetByName(ctx context.Context, name string) (*domain.Project, error)
	GetSecureByName(ctx context.Context, name string, callerID uint, callerRole domain.Role) (*domain.Project, error)
	Create(ctx context.Context, input domain.CreateProjectInput) (*domain.Project, error)
	Update(ctx context.Context, name string, input domain.UpdateProjectInput, callerID uint, callerRole domain.Role) (*domain.Project, error)
	Delete(ctx context.Context, name string, callerID uint, callerRole domain.Role) error
}

// ProjectRepository is the output port for project persistence.
type ProjectRepository interface {
	List(ctx context.Context, page, limit int) ([]*domain.Project, int, error)
	ListSecure(ctx context.Context, page, limit int) ([]*domain.Project, int, error)
	ListSecureByAuthor(ctx context.Context, page, limit int, authorID uint) ([]*domain.Project, int, error)
	FindByName(ctx context.Context, name string) (*domain.Project, error)
	FindByNameForAuthor(ctx context.Context, name string, authorID uint) (*domain.Project, error)
	FindPublishedByName(ctx context.Context, name string) (*domain.Project, error)
	Create(ctx context.Context, project *domain.Project) error
	Update(ctx context.Context, project *domain.Project) error
	Delete(ctx context.Context, name string) error
}
