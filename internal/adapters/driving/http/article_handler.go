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

type ArticleHandler struct {
	articleSvc port.ArticleService
	log        *zap.Logger
}

func NewArticleHandler(articleSvc port.ArticleService, log *zap.Logger) *ArticleHandler {
	return &ArticleHandler{articleSvc: articleSvc, log: log}
}

func (h *ArticleHandler) List(c echo.Context) error {
	page, limit := httphelper.ParsePagination(c)
	tag := c.QueryParam("tag")
	search := c.QueryParam("search")
	articles, total, err := h.articleSvc.List(c.Request().Context(), page, limit, tag, string(domain.ArticleStatusPublished), search)
	if err != nil {
		return httphelper.HandleError(c, err, h.log)
	}
	return httphelper.Paged(c, articles, total, page, limit)
}

func (h *ArticleHandler) ListAdmin(c echo.Context) error {
	page, limit := httphelper.ParsePagination(c)
	tag := c.QueryParam("tag")
	status := c.QueryParam("status") // "draft", "published", or "" for all
	search := c.QueryParam("search")
	articles, total, err := h.articleSvc.List(c.Request().Context(), page, limit, tag, status, search)
	if err != nil {
		return httphelper.HandleError(c, err, h.log)
	}
	return httphelper.Paged(c, articles, total, page, limit)
}

func (h *ArticleHandler) GetBySlug(c echo.Context) error {
	article, err := h.articleSvc.GetBySlug(c.Request().Context(), c.Param("slug"))
	if err != nil {
		return httphelper.HandleError(c, err, h.log)
	}
	return httphelper.OK(c, article)
}

type createArticleRequest struct {
	Slug        string   `json:"slug"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Content     string   `json:"content"`
	ReadingTime string   `json:"reading_time"`
	Date        string   `json:"date"`
	Tags        []string `json:"tags"`
	Status      string   `json:"status"`
}

func (h *ArticleHandler) Create(c echo.Context) error {
	var req createArticleRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	user := middleware.CurrentUser(c)
	article, err := h.articleSvc.Create(c.Request().Context(), domain.CreateArticleInput{
		Slug:        req.Slug,
		Title:       req.Title,
		Description: req.Description,
		Content:     req.Content,
		ReadingTime: req.ReadingTime,
		Date:        req.Date,
		Tags:        req.Tags,
		AuthorID:    user.ID,
		Status:      req.Status,
	})
	if err != nil {
		return httphelper.HandleError(c, err, h.log)
	}
	return httphelper.Created(c, article)
}

type updateArticleRequest struct {
	Title       *string  `json:"title"`
	Description *string  `json:"description"`
	Content     *string  `json:"content"`
	ReadingTime *string  `json:"reading_time"`
	Date        *string  `json:"date"`
	Tags        []string `json:"tags"`
	Status      *string  `json:"status"`
}

func (h *ArticleHandler) Update(c echo.Context) error {
	var req updateArticleRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	user := middleware.CurrentUser(c)
	article, err := h.articleSvc.Update(
		c.Request().Context(),
		c.Param("slug"),
		domain.UpdateArticleInput{
			Title:       req.Title,
			Description: req.Description,
			Content:     req.Content,
			ReadingTime: req.ReadingTime,
			Date:        req.Date,
			Tags:        req.Tags,
			Status:      req.Status,
		},
		user.ID,
		user.Role,
	)
	if err != nil {
		return httphelper.HandleError(c, err, h.log)
	}
	return httphelper.OK(c, article)
}

func (h *ArticleHandler) Delete(c echo.Context) error {
	user := middleware.CurrentUser(c)
	if err := h.articleSvc.Delete(c.Request().Context(), c.Param("slug"), user.ID, user.Role); err != nil {
		return httphelper.HandleError(c, err, h.log)
	}
	return httphelper.OK(c, map[string]string{"message": "article deleted"})
}
