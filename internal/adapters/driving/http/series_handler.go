package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"personal-bloggx/internal/adapters/driving/http/httphelper"
	"personal-bloggx/internal/adapters/driving/http/middleware"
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

func (h *SeriesHandler) List(c echo.Context) error {
	list, err := h.seriesSvc.List(c.Request().Context())
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, list)
}

func (h *SeriesHandler) ListSecure(c echo.Context) error {
	list, err := h.seriesSvc.ListSecure(c.Request().Context())
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, list)
}

func (h *SeriesHandler) GetBySlug(c echo.Context) error {
	s, err := h.seriesSvc.GetBySlug(c.Request().Context(), c.Param("slug"))
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, s)
}

func (h *SeriesHandler) GetSecureBySlug(c echo.Context) error {
	s, err := h.seriesSvc.GetSecureBySlug(c.Request().Context(), c.Param("slug"))
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, s)
}

type createSeriesRequest struct {
	Slug        string `json:"slug"        validate:"required"`
	Title       string `json:"title"       validate:"required"`
	Description string `json:"description"`
}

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
		return httphelper.HandleError(c, err)
	}
	return c.JSON(http.StatusCreated, s)
}

type updateSeriesRequest struct {
	Title       *string `json:"title" validate:"omitempty,min=1"`
	Description *string `json:"description"`
}

func (h *SeriesHandler) Update(c echo.Context) error {
	var req updateSeriesRequest
	if err := httphelper.BindAndValidate(c, &req); err != nil {
		return err
	}
	s, err := h.seriesSvc.Update(c.Request().Context(), c.Param("slug"), domain.UpdateSeriesInput{
		Title:       req.Title,
		Description: req.Description,
	})
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, s)
}

func (h *SeriesHandler) Delete(c echo.Context) error {
	if err := h.seriesSvc.Delete(c.Request().Context(), c.Param("slug")); err != nil {
		return httphelper.HandleError(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}

type assignSeriesRequest struct {
	SeriesSlug *string `json:"series_slug"`
	Position   *int    `json:"position" validate:"omitempty,min=1"`
}

func (h *SeriesHandler) AssignArticle(c echo.Context) error {
	var req assignSeriesRequest
	if err := httphelper.BindAndValidate(c, &req); err != nil {
		return err
	}
	user := middleware.CurrentUser(c)
	if err := h.seriesSvc.AssignArticle(c.Request().Context(), c.Param("slug"), domain.AssignSeriesInput{
		SeriesSlug: req.SeriesSlug,
		Position:   req.Position,
	}, user.ID, user.Role); err != nil {
		return httphelper.HandleError(c, err)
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

func (h *SeriesHandler) BatchAssignArticles(c echo.Context) error {
	var req batchAssignArticlesRequest
	if err := httphelper.BindAndValidate(c, &req); err != nil {
		return err
	}
	user := middleware.CurrentUser(c)
	items := make([]domain.BatchAssignItem, len(req.Articles))
	for i, a := range req.Articles {
		items[i] = domain.BatchAssignItem{ArticleSlug: a.Slug, Position: a.Position}
	}
	if err := h.seriesSvc.BatchAssignArticles(c.Request().Context(), domain.BatchAssignArticlesInput{
		SeriesSlug: c.Param("slug"),
		Articles:   items,
	}, user.ID, user.Role); err != nil {
		return httphelper.HandleError(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}
