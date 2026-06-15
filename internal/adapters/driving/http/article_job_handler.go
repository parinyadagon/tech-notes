package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"tech-notes/internal/adapters/driving/http/httphelper"
	"tech-notes/internal/adapters/driving/http/middleware"
	"tech-notes/internal/core/domain"
	"tech-notes/internal/core/port"
)

type ArticleJobHandler struct {
	articleJobSvc port.ArticleJobService
	log           *zap.Logger
}

func NewArticleJobHandler(articleJobSvc port.ArticleJobService, log *zap.Logger) *ArticleJobHandler {
	return &ArticleJobHandler{articleJobSvc: articleJobSvc, log: log}
}

type createArticleJobRequest struct {
	Topic        string `json:"topic" validate:"required,min=1,max=500"`
	Category     string `json:"category" validate:"required,min=1,max=100"`
	Language     string `json:"language" validate:"required,oneof=en th"`
	Instructions string `json:"instructions"`
}

type suggestArticleBriefsRequest struct {
	Topic    string `json:"topic" validate:"required,min=1,max=200"`
	Language string `json:"language" validate:"required,oneof=en th"`
	Limit    int    `json:"limit"`
}

func (h *ArticleJobHandler) Create(c echo.Context) error {
	var req createArticleJobRequest
	if err := httphelper.BindAndValidate(c, &req); err != nil {
		return err
	}
	user := middleware.CurrentUser(c)
	job, err := h.articleJobSvc.Create(c.Request().Context(), domain.CreateArticleJobInput{
		Topic:        req.Topic,
		Category:     req.Category,
		Language:     req.Language,
		Instructions: req.Instructions,
		AuthorID:     user.ID,
	})
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.Accepted(c, job)
}

func (h *ArticleJobHandler) SuggestBriefs(c echo.Context) error {
	var req suggestArticleBriefsRequest
	if err := httphelper.BindAndValidate(c, &req); err != nil {
		return err
	}
	user := middleware.CurrentUser(c)
	suggestions, err := h.articleJobSvc.SuggestBriefs(c.Request().Context(), domain.SuggestArticleBriefsInput{
		Topic:    req.Topic,
		Language: req.Language,
		Limit:    req.Limit,
		AuthorID: user.ID,
	})
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, suggestions)
}

func (h *ArticleJobHandler) Cancel(c echo.Context) error {
	user := middleware.CurrentUser(c)
	job, err := h.articleJobSvc.Cancel(c.Request().Context(), c.Param("job_id"), user.ID, user.Role)
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, job)
}

func (h *ArticleJobHandler) List(c echo.Context) error {
	page, limit := httphelper.ParsePagination(c)
	status := c.QueryParam("status")
	search := c.QueryParam("search")
	user := middleware.CurrentUser(c)
	jobs, total, err := h.articleJobSvc.List(c.Request().Context(), page, limit, status, search, user.ID, user.Role)
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.Paged(c, jobs, total, page, limit)
}

func (h *ArticleJobHandler) Get(c echo.Context) error {
	user := middleware.CurrentUser(c)
	job, err := h.articleJobSvc.Get(c.Request().Context(), c.Param("job_id"), user.ID, user.Role)
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, job)
}

func (h *ArticleJobHandler) GetByArticleSlug(c echo.Context) error {
	user := middleware.CurrentUser(c)
	job, err := h.articleJobSvc.GetByArticleSlug(c.Request().Context(), c.Param("slug"), user.ID, user.Role)
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, job)
}

func (h *ArticleJobHandler) Events(c echo.Context) error {
	user := middleware.CurrentUser(c)
	jobID := c.Param("job_id")
	events, err := h.articleJobSvc.ListEvents(c.Request().Context(), jobID, user.ID, user.Role)
	if err != nil {
		return httphelper.HandleError(c, err)
	}

	res := c.Response()
	res.Header().Set(echo.HeaderContentType, "text/event-stream")
	res.Header().Set(echo.HeaderCacheControl, "no-cache")
	res.Header().Set(echo.HeaderConnection, "keep-alive")
	res.WriteHeader(http.StatusOK)

	for _, event := range events {
		if err := writeSSE(res, "article-job-event", event); err != nil {
			return nil
		}
	}
	res.Flush()

	ch, cancel := h.articleJobSvc.Subscribe(jobID)
	defer cancel()
	heartbeat := time.NewTicker(25 * time.Second)
	defer heartbeat.Stop()

	ctx := c.Request().Context()
	for {
		select {
		case <-ctx.Done():
			return nil
		case event, ok := <-ch:
			if !ok {
				return nil
			}
			if err := writeSSE(res, "article-job-event", event); err != nil {
				h.log.Debug("sse write failed", zap.Error(err))
				return nil
			}
			res.Flush()
		case <-heartbeat.C:
			if _, err := fmt.Fprint(res, ": keep-alive\n\n"); err != nil {
				return nil
			}
			res.Flush()
		}
	}
}

func writeSSE(res *echo.Response, eventName string, data any) error {
	payload, err := json.Marshal(data)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(res, "event: %s\ndata: %s\n\n", eventName, payload)
	return err
}
