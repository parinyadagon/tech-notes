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

type ArticleHandler struct {
	articleSvc port.ArticleService
}

func NewArticleHandler(articleSvc port.ArticleService) *ArticleHandler {
	return &ArticleHandler{articleSvc: articleSvc}
}

func (h *ArticleHandler) List(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	tag := c.QueryParam("tag")
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	articles, total, err := h.articleSvc.List(c.Request().Context(), page, limit, tag)
	if err != nil {
		return httphelper.MapError(err)
	}
	return httphelper.Paged(c, articles, total, page, limit)
}

func (h *ArticleHandler) GetBySlug(c echo.Context) error {
	article, err := h.articleSvc.GetBySlug(c.Request().Context(), c.Param("slug"))
	if err != nil {
		return httphelper.MapError(err)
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
	})
	if err != nil {
		return httphelper.MapError(err)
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
		},
		user.ID,
		user.Role,
	)
	if err != nil {
		return httphelper.MapError(err)
	}
	return httphelper.OK(c, article)
}

func (h *ArticleHandler) Delete(c echo.Context) error {
	user := middleware.CurrentUser(c)
	if err := h.articleSvc.Delete(c.Request().Context(), c.Param("slug"), user.ID, user.Role); err != nil {
		return httphelper.MapError(err)
	}
	return httphelper.OK(c, map[string]string{"message": "article deleted"})
}
