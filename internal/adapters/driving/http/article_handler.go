package handler

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"tech-notes/internal/adapters/driving/http/httphelper"
	"tech-notes/internal/adapters/driving/http/middleware"
	"tech-notes/internal/core/domain"
	"tech-notes/internal/core/port"
)

type ArticleHandler struct {
	articleSvc      port.ArticleService
	log             *zap.Logger
	articleViewSalt string
}

func NewArticleHandler(articleSvc port.ArticleService, log *zap.Logger, articleViewSalt ...string) *ArticleHandler {
	salt := "development-article-view-salt"
	if len(articleViewSalt) > 0 && articleViewSalt[0] != "" {
		salt = articleViewSalt[0]
	}
	return &ArticleHandler{articleSvc: articleSvc, log: log, articleViewSalt: salt}
}

func (h *ArticleHandler) List(c echo.Context) error {
	page, limit := httphelper.ParsePagination(c)
	tag := c.QueryParam("tag")
	search := c.QueryParam("search")
	articles, total, err := h.articleSvc.List(c.Request().Context(), page, limit, tag, string(domain.ArticleStatusPublished), search)
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.Paged(c, articles, total, page, limit)
}

func (h *ArticleHandler) ListSecure(c echo.Context) error {
	page, limit := httphelper.ParsePagination(c)
	tag := c.QueryParam("tag")
	status := c.QueryParam("status") // "draft", "published", or "" for all
	search := c.QueryParam("search")
	user := middleware.CurrentUser(c)
	articles, total, err := h.articleSvc.ListSecure(c.Request().Context(), page, limit, tag, status, search, user.ID, user.Role)
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.Paged(c, articles, total, page, limit)
}

func (h *ArticleHandler) GetBySlug(c echo.Context) error {
	article, err := h.articleSvc.GetBySlug(c.Request().Context(), c.Param("slug"))
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, article)
}

func (h *ArticleHandler) GetSecureBySlug(c echo.Context) error {
	user := middleware.CurrentUser(c)
	article, err := h.articleSvc.GetSecureBySlug(c.Request().Context(), c.Param("slug"), user.ID, user.Role)
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, article)
}

func (h *ArticleHandler) RecordView(c echo.Context) error {
	result, err := h.articleSvc.RecordView(c.Request().Context(), c.Param("slug"), h.visitorHash(c))
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, result)
}

type createArticleRequest struct {
	Slug        string   `json:"slug" validate:"required,min=1,max=255"`
	Title       string   `json:"title" validate:"required,min=1,max=500"`
	Description string   `json:"description"`
	SeoKeywords []string `json:"seo_keywords"`
	Content     string   `json:"content" validate:"required"`
	ReadingTime string   `json:"reading_time"`
	Date        string   `json:"date" validate:"required,datetime=2006-01-02"`
	Tags        []string `json:"tags"`
	Status      string   `json:"status" validate:"omitempty,oneof=draft published"`
}

func (h *ArticleHandler) Create(c echo.Context) error {
	var req createArticleRequest
	if err := httphelper.BindAndValidate(c, &req); err != nil {
		return err
	}
	user := middleware.CurrentUser(c)
	article, err := h.articleSvc.Create(c.Request().Context(), domain.CreateArticleInput{
		Slug:        req.Slug,
		Title:       req.Title,
		Description: req.Description,
		SeoKeywords: req.SeoKeywords,
		Content:     req.Content,
		ReadingTime: req.ReadingTime,
		Date:        req.Date,
		Tags:        req.Tags,
		AuthorID:    user.ID,
		Status:      req.Status,
	})
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.Created(c, article)
}

type updateArticleRequest struct {
	Slug        *string  `json:"slug" validate:"omitempty,min=1,max=255"`
	Title       *string  `json:"title" validate:"omitempty,min=1,max=500"`
	Description *string  `json:"description"`
	SeoKeywords []string `json:"seo_keywords"`
	Content     *string  `json:"content" validate:"omitempty,min=1"`
	ReadingTime *string  `json:"reading_time"`
	Date        *string  `json:"date" validate:"omitempty,datetime=2006-01-02"`
	Tags        []string `json:"tags"`
	Status      *string  `json:"status" validate:"omitempty,oneof=draft published"`
}

func (h *ArticleHandler) Update(c echo.Context) error {
	var req updateArticleRequest
	if err := httphelper.BindAndValidate(c, &req); err != nil {
		return err
	}
	user := middleware.CurrentUser(c)
	article, err := h.articleSvc.Update(
		c.Request().Context(),
		c.Param("slug"),
		domain.UpdateArticleInput{
			Slug:        req.Slug,
			Title:       req.Title,
			Description: req.Description,
			SeoKeywords: req.SeoKeywords,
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
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, article)
}

func (h *ArticleHandler) Delete(c echo.Context) error {
	user := middleware.CurrentUser(c)
	if err := h.articleSvc.Delete(c.Request().Context(), c.Param("slug"), user.ID, user.Role); err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, map[string]string{"message": "article deleted"})
}

func (h *ArticleHandler) visitorHash(c echo.Context) string {
	identity := strings.Join([]string{
		h.articleViewSalt,
		c.RealIP(),
		c.Request().UserAgent(),
	}, "|")
	sum := sha256.Sum256([]byte(identity))
	return hex.EncodeToString(sum[:])
}
