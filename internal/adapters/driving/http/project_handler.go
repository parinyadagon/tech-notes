package handler

import (
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"personal-bloggx/internal/adapters/driving/http/httphelper"
	"personal-bloggx/internal/adapters/driving/http/middleware"
	"personal-bloggx/internal/core/domain"
	"personal-bloggx/internal/core/port"
)

type ProjectHandler struct {
	projectSvc port.ProjectService
	log        *zap.Logger
}

func NewProjectHandler(projectSvc port.ProjectService, log *zap.Logger) *ProjectHandler {
	return &ProjectHandler{projectSvc: projectSvc, log: log}
}

func (h *ProjectHandler) List(c echo.Context) error {
	page, limit := httphelper.ParsePagination(c)
	projects, total, err := h.projectSvc.List(c.Request().Context(), page, limit)
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.Paged(c, projects, total, page, limit)
}

func (h *ProjectHandler) ListSecure(c echo.Context) error {
	page, limit := httphelper.ParsePagination(c)
	user := middleware.CurrentUser(c)
	projects, total, err := h.projectSvc.ListSecure(c.Request().Context(), page, limit, user.ID, user.Role)
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.Paged(c, projects, total, page, limit)
}

func (h *ProjectHandler) GetBySlug(c echo.Context) error {
	project, err := h.projectSvc.GetBySlug(c.Request().Context(), c.Param("slug"))
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, project)
}

func (h *ProjectHandler) GetSecureBySlug(c echo.Context) error {
	user := middleware.CurrentUser(c)
	project, err := h.projectSvc.GetSecureBySlug(c.Request().Context(), c.Param("slug"), user.ID, user.Role)
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, project)
}

type createProjectRequest struct {
	Name        string `json:"name"        validate:"required,min=1,max=255"`
	Description string `json:"description" validate:"max=2000"`
	Href        string `json:"href"        validate:"max=512"`
	DemoHref    string `json:"demo_href"   validate:"max=512"`
	Year        string `json:"year"        validate:"len=4"`
	Status      string `json:"status"      validate:"omitempty,oneof=draft published"`
}

func (h *ProjectHandler) Create(c echo.Context) error {
	var req createProjectRequest
	if err := httphelper.BindAndValidate(c, &req); err != nil {
		return err
	}
	user := middleware.CurrentUser(c)
	project, err := h.projectSvc.Create(c.Request().Context(), domain.CreateProjectInput{
		Name:        req.Name,
		Description: req.Description,
		Href:        req.Href,
		DemoHref:    req.DemoHref,
		Year:        req.Year,
		Status:      req.Status,
		AuthorID:    user.ID,
	})
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.Created(c, project)
}

type updateProjectRequest struct {
	Name        *string `json:"name"        validate:"omitempty,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=2000"`
	Href        *string `json:"href"        validate:"omitempty,max=512"`
	DemoHref    *string `json:"demo_href"   validate:"omitempty,max=512"`
	Year        *string `json:"year"        validate:"omitempty,len=4"`
	Status      *string `json:"status"      validate:"omitempty,oneof=draft published"`
}

func (h *ProjectHandler) Update(c echo.Context) error {
	var req updateProjectRequest
	if err := httphelper.BindAndValidate(c, &req); err != nil {
		return err
	}
	user := middleware.CurrentUser(c)
	project, err := h.projectSvc.Update(c.Request().Context(), c.Param("slug"), domain.UpdateProjectInput{
		Name:        req.Name,
		Description: req.Description,
		Href:        req.Href,
		DemoHref:    req.DemoHref,
		Year:        req.Year,
		Status:      req.Status,
	}, user.ID, user.Role)
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, project)
}

func (h *ProjectHandler) Delete(c echo.Context) error {
	user := middleware.CurrentUser(c)
	if err := h.projectSvc.Delete(c.Request().Context(), c.Param("slug"), user.ID, user.Role); err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, map[string]string{"message": "project deleted"})
}
