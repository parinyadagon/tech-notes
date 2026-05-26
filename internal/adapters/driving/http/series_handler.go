package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"personal-bloggx/internal/adapters/driving/http/httphelper"
	"personal-bloggx/internal/core/domain"
	"personal-bloggx/internal/core/port"
)

type SeriesHandler struct {
	seriesSvc port.SeriesService
	log       *zap.Logger
}

func NewSeriesHandler(seriesSvc port.SeriesService, log *zap.Logger) *SeriesHandler {
	return &SeriesHandler{seriesSvc: seriesSvc, log: log}
}

// List GET /api/series — public
func (h *SeriesHandler) List(c echo.Context) error {
	list, err := h.seriesSvc.List(c.Request().Context())
	if err != nil {
		return httphelper.HandleError(c, err, h.log)
	}
	return httphelper.OK(c, list)
}

// GetBySlug GET /api/series/:slug — public (includes ordered articles)
func (h *SeriesHandler) GetBySlug(c echo.Context) error {
	s, err := h.seriesSvc.GetBySlug(c.Request().Context(), c.Param("slug"))
	if err != nil {
		return httphelper.HandleError(c, err, h.log)
	}
	return httphelper.OK(c, s)
}

type createSeriesRequest struct {
	Slug        string `json:"slug"        validate:"required"`
	Title       string `json:"title"       validate:"required"`
	Description string `json:"description"`
}

// Create POST /api/series — admin only
func (h *SeriesHandler) Create(c echo.Context) error {
	var req createSeriesRequest
	if err := httphelper.BindAndValidate(c, &req); err != nil {
		return err
	}
	s, err := h.seriesSvc.Create(c.Request().Context(), domain.CreateSeriesInput{
		Slug:        req.Slug,
		Title:       req.Title,
		Description: req.Description,
	})
	if err != nil {
		return httphelper.HandleError(c, err, h.log)
	}
	return c.JSON(http.StatusCreated, s)
}

type updateSeriesRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
}

// Update PUT /api/series/:slug — admin only
func (h *SeriesHandler) Update(c echo.Context) error {
	var req updateSeriesRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	s, err := h.seriesSvc.Update(c.Request().Context(), c.Param("slug"), domain.UpdateSeriesInput{
		Title:       req.Title,
		Description: req.Description,
	})
	if err != nil {
		return httphelper.HandleError(c, err, h.log)
	}
	return httphelper.OK(c, s)
}

// Delete DELETE /api/series/:slug — admin only
func (h *SeriesHandler) Delete(c echo.Context) error {
	if err := h.seriesSvc.Delete(c.Request().Context(), c.Param("slug")); err != nil {
		return httphelper.HandleError(c, err, h.log)
	}
	return c.NoContent(http.StatusNoContent)
}

type assignSeriesRequest struct {
	SeriesSlug *string `json:"series_slug"` // null / "" = remove
	Position   *int    `json:"position"`
}

// AssignArticle PATCH /api/articles/:slug/series — admin/author
func (h *SeriesHandler) AssignArticle(c echo.Context) error {
	var req assignSeriesRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := h.seriesSvc.AssignArticle(c.Request().Context(), c.Param("slug"), domain.AssignSeriesInput{
		SeriesSlug: req.SeriesSlug,
		Position:   req.Position,
	}); err != nil {
		return httphelper.HandleError(c, err, h.log)
	}
	return c.NoContent(http.StatusNoContent)
}

type batchAssignArticleItem struct {
	Slug     string `json:"slug"     validate:"required"`
	Position int    `json:"position" validate:"required"`
}

type batchAssignArticlesRequest struct {
	Articles []batchAssignArticleItem `json:"articles" validate:"required,min=1"`
}

// BatchAssignArticles POST /api/series/:slug/articles/batch — admin/author
func (h *SeriesHandler) BatchAssignArticles(c echo.Context) error {
	var req batchAssignArticlesRequest
	if err := httphelper.BindAndValidate(c, &req); err != nil {
		return err
	}
	items := make([]domain.BatchAssignItem, len(req.Articles))
	for i, a := range req.Articles {
		items[i] = domain.BatchAssignItem{ArticleSlug: a.Slug, Position: a.Position}
	}
	if err := h.seriesSvc.BatchAssignArticles(c.Request().Context(), domain.BatchAssignArticlesInput{
		SeriesSlug: c.Param("slug"),
		Articles:   items,
	}); err != nil {
		return httphelper.HandleError(c, err, h.log)
	}
	return c.NoContent(http.StatusNoContent)
}
