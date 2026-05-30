package service

import (
	"context"

	"personal-bloggx/internal/core/domain"
	"personal-bloggx/internal/core/port"
)

type projectService struct {
	projectRepo port.ProjectRepository
}

// NewProjectService constructs a ProjectService.
func NewProjectService(projectRepo port.ProjectRepository) port.ProjectService {
	return &projectService{projectRepo: projectRepo}
}

func (s *projectService) List(ctx context.Context, page, limit int) ([]*domain.Project, int, error) {
	return s.projectRepo.List(ctx, page, limit)
}

func (s *projectService) ListSecure(ctx context.Context, page, limit int, callerID uint, callerRole domain.Role) ([]*domain.Project, int, error) {
	if callerRole != domain.RoleAdmin {
		return s.projectRepo.ListSecureByAuthor(ctx, page, limit, callerID)
	}
	return s.projectRepo.ListSecure(ctx, page, limit)
}

func (s *projectService) GetByName(ctx context.Context, name string) (*domain.Project, error) {
	return s.projectRepo.FindPublishedByName(ctx, name)
}

func (s *projectService) GetSecureByName(ctx context.Context, name string, callerID uint, callerRole domain.Role) (*domain.Project, error) {
	if callerRole != domain.RoleAdmin {
		return s.projectRepo.FindByNameForAuthor(ctx, name, callerID)
	}
	return s.projectRepo.FindByName(ctx, name)
}

func (s *projectService) Create(ctx context.Context, input domain.CreateProjectInput) (*domain.Project, error) {
	authorID := input.AuthorID
	status := input.Status
	if status == "" {
		status = "draft"
	}
	project := &domain.Project{
		Name:        input.Name,
		Description: input.Description,
		Href:        input.Href,
		DemoHref:    input.DemoHref,
		Year:        input.Year,
		Status:      status,
		AuthorID:    &authorID,
	}
	if err := s.projectRepo.Create(ctx, project); err != nil {
		return nil, err
	}
	return project, nil
}

func (s *projectService) Update(ctx context.Context, name string, input domain.UpdateProjectInput, callerID uint, callerRole domain.Role) (*domain.Project, error) {
	project, err := s.projectRepo.FindByName(ctx, name)
	if err != nil {
		return nil, err
	}
	if callerRole != domain.RoleAdmin && (project.AuthorID == nil || *project.AuthorID != callerID) {
		return nil, domain.ErrForbidden
	}
	if input.Description != nil {
		project.Description = *input.Description
	}
	if input.Name != nil {
		project.Name = *input.Name
	}
	if input.Href != nil {
		project.Href = *input.Href
	}
	if input.DemoHref != nil {
		project.DemoHref = *input.DemoHref
	}
	if input.Year != nil {
		project.Year = *input.Year
	}
	if input.Status != nil {
		project.Status = *input.Status
	}
	if err := s.projectRepo.Update(ctx, project); err != nil {
		return nil, err
	}
	return project, nil
}

func (s *projectService) Delete(ctx context.Context, name string, callerID uint, callerRole domain.Role) error {
	project, err := s.projectRepo.FindByName(ctx, name)
	if err != nil {
		return err
	}
	if callerRole != domain.RoleAdmin && (project.AuthorID == nil || *project.AuthorID != callerID) {
		return domain.ErrForbidden
	}
	return s.projectRepo.Delete(ctx, name)
}
