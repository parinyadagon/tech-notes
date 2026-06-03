package service

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"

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

func (s *projectService) GetBySlug(ctx context.Context, slug string) (*domain.Project, error) {
	return s.projectRepo.FindPublishedBySlug(ctx, slug)
}

func (s *projectService) GetSecureBySlug(ctx context.Context, slug string, callerID uint, callerRole domain.Role) (*domain.Project, error) {
	if callerRole != domain.RoleAdmin {
		return s.projectRepo.FindBySlugForAuthor(ctx, slug, callerID)
	}
	return s.projectRepo.FindBySlug(ctx, slug)
}

func (s *projectService) Create(ctx context.Context, input domain.CreateProjectInput) (*domain.Project, error) {
	authorID := input.AuthorID
	status := input.Status
	if status == "" {
		status = "draft"
	}
	slug, err := s.uniqueSlug(ctx, input.Name)
	if err != nil {
		return nil, err
	}
	project := &domain.Project{
		Slug:        slug,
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

func (s *projectService) Update(ctx context.Context, slug string, input domain.UpdateProjectInput, callerID uint, callerRole domain.Role) (*domain.Project, error) {
	project, err := s.projectRepo.FindBySlug(ctx, slug)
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

func (s *projectService) Delete(ctx context.Context, slug string, callerID uint, callerRole domain.Role) error {
	project, err := s.projectRepo.FindBySlug(ctx, slug)
	if err != nil {
		return err
	}
	if callerRole != domain.RoleAdmin && (project.AuthorID == nil || *project.AuthorID != callerID) {
		return domain.ErrForbidden
	}
	return s.projectRepo.Delete(ctx, slug)
}

func (s *projectService) uniqueSlug(ctx context.Context, name string) (string, error) {
	base := projectSlugify(name)
	for i := 0; i < 100; i++ {
		candidate := base
		if i > 0 {
			candidate = base + "-" + strconv.Itoa(i+1)
		}
		if _, err := s.projectRepo.FindBySlug(ctx, candidate); errors.Is(err, domain.ErrNotFound) {
			return candidate, nil
		} else if err != nil {
			return "", err
		}
	}
	return "", domain.ErrConflict
}

var projectSlugUnsafe = regexp.MustCompile(`[^a-z0-9]+`)

func projectSlugify(value string) string {
	slug := strings.ToLower(strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			return r
		}
		return '-'
	}, value))
	slug = strings.Trim(projectSlugUnsafe.ReplaceAllString(slug, "-"), "-")
	if slug == "" {
		return "project"
	}
	return slug
}
