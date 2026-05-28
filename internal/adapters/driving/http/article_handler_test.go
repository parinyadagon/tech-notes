package handler

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"personal-bloggx/internal/adapters/driving/http/middleware"
	"personal-bloggx/internal/core/domain"
)

type articleServiceStub struct {
	createCalled     bool
	recordViewCalled bool
	recordViewHash   string
}

func (s *articleServiceStub) List(context.Context, int, int, string, string, string) ([]*domain.Article, int, error) {
	return nil, 0, nil
}
func (s *articleServiceStub) GetBySlug(context.Context, string) (*domain.Article, error) {
	return nil, domain.ErrNotFound
}
func (s *articleServiceStub) GetSecureBySlug(context.Context, string) (*domain.Article, error) {
	return nil, domain.ErrNotFound
}
func (s *articleServiceStub) Create(context.Context, domain.CreateArticleInput) (*domain.Article, error) {
	s.createCalled = true
	return &domain.Article{}, nil
}
func (s *articleServiceStub) Update(context.Context, string, domain.UpdateArticleInput, uint, domain.Role) (*domain.Article, error) {
	return &domain.Article{}, nil
}
func (s *articleServiceStub) Delete(context.Context, string, uint, domain.Role) error {
	return nil
}
func (s *articleServiceStub) RecordView(_ context.Context, _ string, visitorHash string) (*domain.ArticleViewResult, error) {
	s.recordViewCalled = true
	s.recordViewHash = visitorHash
	return &domain.ArticleViewResult{Counted: true, ViewCount: 1}, nil
}

func TestArticleCreateRejectsInvalidPayloadBeforeService(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "missing required fields", body: `{}`},
		{name: "invalid date", body: `{"slug":"post","title":"Post","content":"Body","date":"2026/05/28"}`},
		{name: "invalid status", body: `{"slug":"post","title":"Post","content":"Body","date":"2026-05-28","status":"archived"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			svc := &articleServiceStub{}
			h := NewArticleHandler(svc, zap.NewNop())
			req := httptest.NewRequest(http.MethodPost, "/api/articles", bytes.NewBufferString(tt.body))
			req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)
			c.Set(middleware.UserContextKey, &domain.User{ID: 1, Role: domain.RoleAdmin})

			err := h.Create(c)
			if err == nil {
				t.Fatal("expected validation error")
			}
			httpErr, ok := err.(*echo.HTTPError)
			if !ok {
				t.Fatalf("expected echo.HTTPError, got %T", err)
			}
			if httpErr.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d", httpErr.Code)
			}
			if svc.createCalled {
				t.Fatal("service should not be called for invalid payload")
			}
		})
	}
}

func TestArticleCreateAcceptsValidPayload(t *testing.T) {
	e := echo.New()
	svc := &articleServiceStub{}
	h := NewArticleHandler(svc, zap.NewNop())
	body := `{"slug":"post","title":"Post","content":"Body","date":"2026-05-28","status":"published"}`
	req := httptest.NewRequest(http.MethodPost, "/api/articles", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set(middleware.UserContextKey, &domain.User{ID: 1, Role: domain.RoleAdmin})

	if err := h.Create(c); err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if !svc.createCalled {
		t.Fatal("service should be called for valid payload")
	}
}

func TestArticleRecordViewSendsHashedVisitor(t *testing.T) {
	e := echo.New()
	svc := &articleServiceStub{}
	h := NewArticleHandler(svc, zap.NewNop(), "test-salt")
	req := httptest.NewRequest(http.MethodPost, "/api/articles/post/views", nil)
	req.Header.Set("User-Agent", "test-agent")
	req.RemoteAddr = "192.0.2.1:12345"
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("slug")
	c.SetParamValues("post")

	if err := h.RecordView(c); err != nil {
		t.Fatalf("RecordView returned error: %v", err)
	}
	if !svc.recordViewCalled {
		t.Fatal("service should be called")
	}
	if len(svc.recordViewHash) != 64 || strings.Contains(svc.recordViewHash, "192.0.2.1") || strings.Contains(svc.recordViewHash, "test-agent") {
		t.Fatalf("expected sha256 visitor hash, got %q", svc.recordViewHash)
	}
}
