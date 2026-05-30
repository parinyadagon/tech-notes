package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"personal-bloggx/internal/core/domain"
)

type seriesServiceHandlerStub struct {
	assignSlug  string
	assignInput domain.AssignSeriesInput
	batchInput  domain.BatchAssignArticlesInput
}

func (s *seriesServiceHandlerStub) List(context.Context) ([]*domain.Series, error) {
	return []*domain.Series{{Slug: "series"}}, nil
}

func (s *seriesServiceHandlerStub) ListSecure(context.Context) ([]*domain.Series, error) {
	return []*domain.Series{{Slug: "series"}}, nil
}

func (s *seriesServiceHandlerStub) GetBySlug(context.Context, string) (*domain.Series, error) {
	return &domain.Series{Slug: "series"}, nil
}

func (s *seriesServiceHandlerStub) GetSecureBySlug(context.Context, string) (*domain.Series, error) {
	return &domain.Series{Slug: "series"}, nil
}

func (s *seriesServiceHandlerStub) Create(context.Context, domain.CreateSeriesInput) (*domain.Series, error) {
	return &domain.Series{Slug: "series"}, nil
}

func (s *seriesServiceHandlerStub) Update(context.Context, string, domain.UpdateSeriesInput) (*domain.Series, error) {
	return &domain.Series{Slug: "series"}, nil
}

func (s *seriesServiceHandlerStub) Delete(context.Context, string) error {
	return nil
}

func (s *seriesServiceHandlerStub) AssignArticle(_ context.Context, articleSlug string, input domain.AssignSeriesInput) error {
	s.assignSlug = articleSlug
	s.assignInput = input
	return nil
}

func (s *seriesServiceHandlerStub) BatchAssignArticles(_ context.Context, input domain.BatchAssignArticlesInput) error {
	s.batchInput = input
	return nil
}

func TestSeriesAssignArticlePassesPayloadToService(t *testing.T) {
	e := echo.New()
	svc := &seriesServiceHandlerStub{}
	h := NewSeriesHandler(svc, zap.NewNop())
	body := `{"series_slug":"series","position":3}`
	req := httptest.NewRequest(http.MethodPatch, "/api/articles/post/series", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("slug")
	c.SetParamValues("post")

	if err := h.AssignArticle(c); err != nil {
		t.Fatalf("AssignArticle returned error: %v", err)
	}
	if svc.assignSlug != "post" {
		t.Fatalf("expected article slug post, got %q", svc.assignSlug)
	}
	if svc.assignInput.SeriesSlug == nil || *svc.assignInput.SeriesSlug != "series" {
		t.Fatalf("expected series slug payload, got %#v", svc.assignInput.SeriesSlug)
	}
	if svc.assignInput.Position == nil || *svc.assignInput.Position != 3 {
		t.Fatalf("expected position payload, got %#v", svc.assignInput.Position)
	}
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rec.Code)
	}
}

func TestSeriesBatchAssignMapsArticlesToDomainInput(t *testing.T) {
	e := echo.New()
	svc := &seriesServiceHandlerStub{}
	h := NewSeriesHandler(svc, zap.NewNop())
	body := `{"articles":[{"slug":"first","position":1},{"slug":"second","position":2}]}`
	req := httptest.NewRequest(http.MethodPatch, "/api/series/series/articles", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("slug")
	c.SetParamValues("series")

	if err := h.BatchAssignArticles(c); err != nil {
		t.Fatalf("BatchAssignArticles returned error: %v", err)
	}
	if svc.batchInput.SeriesSlug != "series" {
		t.Fatalf("expected series slug series, got %q", svc.batchInput.SeriesSlug)
	}
	if len(svc.batchInput.Articles) != 2 {
		t.Fatalf("expected two articles, got %#v", svc.batchInput.Articles)
	}
	if svc.batchInput.Articles[0].ArticleSlug != "first" || svc.batchInput.Articles[0].Position != 1 {
		t.Fatalf("unexpected first item: %#v", svc.batchInput.Articles[0])
	}
	if svc.batchInput.Articles[1].ArticleSlug != "second" || svc.batchInput.Articles[1].Position != 2 {
		t.Fatalf("unexpected second item: %#v", svc.batchInput.Articles[1])
	}
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rec.Code)
	}
}
