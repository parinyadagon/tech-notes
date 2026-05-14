package handler

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"personal-bloggx/internal/adapters/driving/http/httphelper"
	"personal-bloggx/internal/adapters/driving/http/middleware"
	"personal-bloggx/internal/core/domain"
	"personal-bloggx/internal/core/port"
)

type ProjectHandler struct {
	projectSvc port.ProjectService
}

func NewProjectHandler(projectSvc port.ProjectService) *ProjectHandler {
	return &ProjectHandler{projectSvc: projectSvc}
}

func (h *ProjectHandler) List(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	projects, total, err := h.projectSvc.List(c.Request().Context(), page, limit)
	if err != nil {
		return httphelper.MapError(err)
	}
	return httphelper.Paged(c, projects, total, page, limit)
}

func (h *ProjectHandler) GetByName(c echo.Context) error {
	project, err := h.projectSvc.GetByName(c.Request().Context(), c.Param("name"))
	if err != nil {
		return httphelper.MapError(err)
	}
	return httphelper.OK(c, project)
}

type createProjectRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Href        string `json:"href"`
	Year        string `json:"year"`
}

func (h *ProjectHandler) Create(c echo.Context) error {
	var req createProjectRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	user := middleware.CurrentUser(c)
	project, err := h.projectSvc.Create(c.Request().Context(), domain.CreateProjectInput{
		Name:        req.Name,
		Description: req.Description,
		Href:        req.Href,
		Year:        req.Year,
		AuthorID:    user.ID,
	})
	if err != nil {
		return httphelper.MapError(err)
	}
	return httphelper.Created(c, project)
}

type updateProjectRequest struct {
	Description *string `json:"description"`
	Href        *string `json:"href"`
	Year        *string `json:"year"`
}

func (h *ProjectHandler) Update(c echo.Context) error {
	var req updateProjectRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	project, err := h.projectSvc.Update(c.Request().Context(), c.Param("name"), domain.UpdateProjectInput{
		Description: req.Description,
		Href:        req.Href,
		Year:        req.Year,
	})
	if err != nil {
		return httphelper.MapError(err)
	}
	return httphelper.OK(c, project)
}

func (h *ProjectHandler) Delete(c echo.Context) error {
	if err := h.projectSvc.Delete(c.Request().Context(), c.Param("name")); err != nil {
		return httphelper.MapError(err)
	}
	return httphelper.OK(c, map[string]string{"message": "project deleted"})
}
