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

	"tech-notes/internal/adapters/driving/http/middleware"
	"tech-notes/internal/core/domain"
)

type articleServiceStub struct {
	createCalled     bool
	createInput      domain.CreateArticleInput
	recordViewCalled bool
	recordViewHash   string
	listPage         int
	listLimit        int
	listTag          string
	listStatus       string
	listSearch       string
	listCallerID     uint
	listCallerRole   domain.Role
	updateSlug       string
	updateInput      domain.UpdateArticleInput
	updateCallerID   uint
	updateCallerRole domain.Role
	deleteSlug       string
	deleteCallerID   uint
	deleteCallerRole domain.Role
}

func (s *articleServiceStub) List(_ context.Context, page, limit int, tag, status, search string) ([]*domain.Article, int, error) {
	s.listPage = page
	s.listLimit = limit
	s.listTag = tag
	s.listStatus = status
	s.listSearch = search
	return []*domain.Article{{ID: 1, Slug: "post"}}, 1, nil
}
func (s *articleServiceStub) ListSecure(_ context.Context, page, limit int, tag, status, search string, callerID uint, callerRole domain.Role) ([]*domain.Article, int, error) {
	s.listPage = page
	s.listLimit = limit
	s.listTag = tag
	s.listStatus = status
	s.listSearch = search
	s.listCallerID = callerID
	s.listCallerRole = callerRole
	return []*domain.Article{{ID: 1, Slug: "post"}}, 1, nil
}
func (s *articleServiceStub) GetBySlug(context.Context, string) (*domain.Article, error) {
	return nil, domain.ErrNotFound
}
func (s *articleServiceStub) GetSecureBySlug(context.Context, string, uint, domain.Role) (*domain.Article, error) {
	return nil, domain.ErrNotFound
}
func (s *articleServiceStub) Create(_ context.Context, input domain.CreateArticleInput) (*domain.Article, error) {
	s.createCalled = true
	s.createInput = input
	return &domain.Article{}, nil
}
func (s *articleServiceStub) Update(_ context.Context, slug string, input domain.UpdateArticleInput, callerID uint, callerRole domain.Role) (*domain.Article, error) {
	s.updateSlug = slug
	s.updateInput = input
	s.updateCallerID = callerID
	s.updateCallerRole = callerRole
	return &domain.Article{}, nil
}
func (s *articleServiceStub) Delete(_ context.Context, slug string, callerID uint, callerRole domain.Role) error {
	s.deleteSlug = slug
	s.deleteCallerID = callerID
	s.deleteCallerRole = callerRole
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

func TestArticleListUsesPublishedStatusAndSearch(t *testing.T) {
	e := echo.New()
	svc := &articleServiceStub{}
	h := NewArticleHandler(svc, zap.NewNop())
	req := httptest.NewRequest(http.MethodGet, "/api/articles?page=2&limit=25&tag=go&search=systems", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if err := h.List(c); err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if svc.listPage != 2 || svc.listLimit != 25 || svc.listTag != "go" || svc.listStatus != string(domain.ArticleStatusPublished) || svc.listSearch != "systems" {
		t.Fatalf("unexpected List args: page=%d limit=%d tag=%q status=%q search=%q", svc.listPage, svc.listLimit, svc.listTag, svc.listStatus, svc.listSearch)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestArticleListSecureForwardsStatusAndSearch(t *testing.T) {
	e := echo.New()
	svc := &articleServiceStub{}
	h := NewArticleHandler(svc, zap.NewNop())
	req := httptest.NewRequest(http.MethodGet, "/api/secure/articles?status=draft&search=notes", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set(middleware.UserContextKey, &domain.User{ID: 7, Role: domain.RoleAuthor})

	if err := h.ListSecure(c); err != nil {
		t.Fatalf("ListSecure returned error: %v", err)
	}
	if svc.listStatus != string(domain.ArticleStatusDraft) || svc.listSearch != "notes" {
		t.Fatalf("unexpected ListSecure status/search: %q/%q", svc.listStatus, svc.listSearch)
	}
	if svc.listCallerID != 7 || svc.listCallerRole != domain.RoleAuthor {
		t.Fatalf("unexpected ListSecure caller: %d/%q", svc.listCallerID, svc.listCallerRole)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestArticleCreateAcceptsValidPayload(t *testing.T) {
	e := echo.New()
	svc := &articleServiceStub{}
	h := NewArticleHandler(svc, zap.NewNop())
	body := `{"slug":"post","title":"Post","content":"Body","date":"2026-05-28","status":"published","seo_keywords":["go guide","backend"]}`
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
	if len(svc.createInput.SeoKeywords) != 2 || svc.createInput.SeoKeywords[0] != "go guide" {
		t.Fatalf("expected SEO keywords forwarded, got %#v", svc.createInput.SeoKeywords)
	}
}

func TestArticleUpdatePassesCallerAndPayloadToService(t *testing.T) {
	e := echo.New()
	svc := &articleServiceStub{}
	h := NewArticleHandler(svc, zap.NewNop())
	body := `{"slug":"updated-post","title":"Updated","content":"Body","date":"2026-05-30","status":"published","seo_keywords":[]}`
	req := httptest.NewRequest(http.MethodPut, "/api/articles/post", bytes.NewBufferString(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("slug")
	c.SetParamValues("post")
	c.Set(middleware.UserContextKey, &domain.User{ID: 7, Role: domain.RoleAuthor})

	if err := h.Update(c); err != nil {
		t.Fatalf("Update returned error: %v", err)
	}
	if svc.updateSlug != "post" || svc.updateCallerID != 7 || svc.updateCallerRole != domain.RoleAuthor {
		t.Fatalf("unexpected Update routing args: slug=%q caller=%d/%q", svc.updateSlug, svc.updateCallerID, svc.updateCallerRole)
	}
	if svc.updateInput.Title == nil || *svc.updateInput.Title != "Updated" {
		t.Fatalf("expected title payload forwarded, got %#v", svc.updateInput.Title)
	}
	if svc.updateInput.Slug == nil || *svc.updateInput.Slug != "updated-post" {
		t.Fatalf("expected slug payload forwarded, got %#v", svc.updateInput.Slug)
	}
	if svc.updateInput.Status == nil || *svc.updateInput.Status != string(domain.ArticleStatusPublished) {
		t.Fatalf("expected status payload forwarded, got %#v", svc.updateInput.Status)
	}
	if svc.updateInput.SeoKeywords == nil || len(svc.updateInput.SeoKeywords) != 0 {
		t.Fatalf("expected empty SEO keywords forwarded for clearing, got %#v", svc.updateInput.SeoKeywords)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestArticleDeletePassesCallerToService(t *testing.T) {
	e := echo.New()
	svc := &articleServiceStub{}
	h := NewArticleHandler(svc, zap.NewNop())
	req := httptest.NewRequest(http.MethodDelete, "/api/articles/post", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("slug")
	c.SetParamValues("post")
	c.Set(middleware.UserContextKey, &domain.User{ID: 7, Role: domain.RoleAdmin})

	if err := h.Delete(c); err != nil {
		t.Fatalf("Delete returned error: %v", err)
	}
	if svc.deleteSlug != "post" || svc.deleteCallerID != 7 || svc.deleteCallerRole != domain.RoleAdmin {
		t.Fatalf("unexpected Delete args: slug=%q caller=%d/%q", svc.deleteSlug, svc.deleteCallerID, svc.deleteCallerRole)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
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
