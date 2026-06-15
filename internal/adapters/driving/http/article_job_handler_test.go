package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"tech-notes/internal/adapters/driving/http/middleware"
	"tech-notes/internal/core/domain"
)

type articleJobServiceStub struct {
	createCalled  bool
	createInput   domain.CreateArticleJobInput
	suggestCalled bool
	suggestInput  domain.SuggestArticleBriefsInput
	cancelCalled  bool
	cancelJobID   string
	cancelUserID  uint
	cancelRole    domain.Role
	listPage      int
	listLimit     int
	listStatus    string
	listSearch    string
	listUserID    uint
	listRole      domain.Role
}

func (s *articleJobServiceStub) Create(_ context.Context, input domain.CreateArticleJobInput) (*domain.ArticleJob, error) {
	s.createCalled = true
	s.createInput = input
	return &domain.ArticleJob{JobID: "job-1", Status: domain.ArticleJobStatusPending}, nil
}

func (s *articleJobServiceStub) SuggestBriefs(_ context.Context, input domain.SuggestArticleBriefsInput) (*domain.ArticleBriefSuggestions, error) {
	s.suggestCalled = true
	s.suggestInput = input
	return &domain.ArticleBriefSuggestions{
		Suggestions: []domain.ArticleBriefSuggestion{
			{
				Title:        "Practical guide",
				Topic:        "Building NATS-backed draft generation",
				Category:     "backend",
				Language:     "en",
				Instructions: "Audience: backend engineers",
			},
			{
				Title:        "Deep dive",
				Topic:        "NATS request/reply for article tooling",
				Category:     "tech",
				Language:     "en",
				Instructions: "Depth: deep_dive",
			},
			{
				Title:        "Failure modes",
				Topic:        "Handling worker failures in article generation",
				Category:     "devops",
				Language:     "en",
				Instructions: "Focus on retries and timeouts.",
			},
		},
	}, nil
}

func (s *articleJobServiceStub) Cancel(_ context.Context, jobID string, callerID uint, callerRole domain.Role) (*domain.ArticleJob, error) {
	s.cancelCalled = true
	s.cancelJobID = jobID
	s.cancelUserID = callerID
	s.cancelRole = callerRole
	return &domain.ArticleJob{JobID: jobID, Status: domain.ArticleJobStatusFailed, Error: "article generation canceled"}, nil
}

func (s *articleJobServiceStub) List(_ context.Context, page, limit int, status, search string, callerID uint, callerRole domain.Role) ([]*domain.ArticleJob, int, error) {
	s.listPage = page
	s.listLimit = limit
	s.listStatus = status
	s.listSearch = search
	s.listUserID = callerID
	s.listRole = callerRole
	return []*domain.ArticleJob{{JobID: "job-1", Status: domain.ArticleJobStatusCompleted}}, 1, nil
}

func (s *articleJobServiceStub) Get(context.Context, string, uint, domain.Role) (*domain.ArticleJob, error) {
	return nil, nil
}

func (s *articleJobServiceStub) GetByArticleSlug(context.Context, string, uint, domain.Role) (*domain.ArticleJob, error) {
	return nil, nil
}

func (s *articleJobServiceStub) ListEvents(context.Context, string, uint, domain.Role) ([]*domain.ArticleJobEvent, error) {
	return nil, nil
}

func (s *articleJobServiceStub) Subscribe(string) (<-chan *domain.ArticleJobEvent, func()) {
	ch := make(chan *domain.ArticleJobEvent)
	close(ch)
	return ch, func() {}
}

func (s *articleJobServiceStub) HandleProgress(context.Context, string, json.RawMessage, domain.ArticleProgressEvent) error {
	return nil
}

func (s *articleJobServiceStub) HandleDone(context.Context, string, json.RawMessage, domain.ArticleDoneEvent) error {
	return nil
}

func (s *articleJobServiceStub) RecordInvalidEvent(context.Context, string, json.RawMessage, string, string) error {
	return nil
}

func (s *articleJobServiceStub) SweepStaleJobs(context.Context, time.Time, time.Duration) (int, error) {
	return 0, nil
}

func TestArticleJobSuggestBriefsPassesCallerInput(t *testing.T) {
	e := echo.New()
	svc := &articleJobServiceStub{}
	h := NewArticleJobHandler(svc, zap.NewNop())
	body := `{"topic":"NATS workers","language":"en","limit":100}`
	req := httptest.NewRequest(http.MethodPost, "/api/article-jobs/suggestions", bytes.NewBufferString(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set(middleware.UserContextKey, &domain.User{ID: 7, Role: domain.RoleAuthor})

	if err := h.SuggestBriefs(c); err != nil {
		t.Fatalf("SuggestBriefs returned error: %v", err)
	}
	if !svc.suggestCalled {
		t.Fatal("service should be called")
	}
	if svc.suggestInput.Topic != "NATS workers" || svc.suggestInput.Language != "en" || svc.suggestInput.Limit != 100 || svc.suggestInput.AuthorID != 7 {
		t.Fatalf("unexpected suggest input: %#v", svc.suggestInput)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestArticleJobSuggestBriefsRejectsInvalidLanguage(t *testing.T) {
	e := echo.New()
	svc := &articleJobServiceStub{}
	h := NewArticleJobHandler(svc, zap.NewNop())
	req := httptest.NewRequest(http.MethodPost, "/api/article-jobs/suggestions", bytes.NewBufferString(`{"topic":"NATS","language":"both"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set(middleware.UserContextKey, &domain.User{ID: 7, Role: domain.RoleAuthor})

	err := h.SuggestBriefs(c)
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
	if svc.suggestCalled {
		t.Fatal("service should not be called")
	}
}

func TestArticleJobListPassesPaginationStatusAndSearch(t *testing.T) {
	e := echo.New()
	svc := &articleJobServiceStub{}
	h := NewArticleJobHandler(svc, zap.NewNop())
	req := httptest.NewRequest(http.MethodGet, "/api/article-jobs?page=2&limit=25&status=completed&search=NATS", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set(middleware.UserContextKey, &domain.User{ID: 7, Role: domain.RoleAuthor})

	if err := h.List(c); err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if svc.listPage != 2 || svc.listLimit != 25 || svc.listStatus != "completed" || svc.listSearch != "NATS" {
		t.Fatalf("unexpected list filters: page=%d limit=%d status=%q search=%q", svc.listPage, svc.listLimit, svc.listStatus, svc.listSearch)
	}
	if svc.listUserID != 7 || svc.listRole != domain.RoleAuthor {
		t.Fatalf("unexpected list caller: %d/%q", svc.listUserID, svc.listRole)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestArticleJobCreateRejectsBothLanguage(t *testing.T) {
	e := echo.New()
	svc := &articleJobServiceStub{}
	h := NewArticleJobHandler(svc, zap.NewNop())
	body := `{"topic":"NATS workers","category":"tech","language":"both"}`
	req := httptest.NewRequest(http.MethodPost, "/api/article-jobs", bytes.NewBufferString(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set(middleware.UserContextKey, &domain.User{ID: 7, Role: domain.RoleAuthor})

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
		t.Fatal("service should not be called")
	}
}

func TestArticleJobCancelPassesCallerIdentity(t *testing.T) {
	e := echo.New()
	svc := &articleJobServiceStub{}
	h := NewArticleJobHandler(svc, zap.NewNop())
	req := httptest.NewRequest(http.MethodPost, "/api/article-jobs/job-1/cancel", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("job_id")
	c.SetParamValues("job-1")
	c.Set(middleware.UserContextKey, &domain.User{ID: 7, Role: domain.RoleAuthor})

	if err := h.Cancel(c); err != nil {
		t.Fatalf("Cancel returned error: %v", err)
	}
	if !svc.cancelCalled {
		t.Fatal("service should be called")
	}
	if svc.cancelJobID != "job-1" || svc.cancelUserID != 7 || svc.cancelRole != domain.RoleAuthor {
		t.Fatalf("unexpected cancel args: jobID=%q userID=%d role=%q", svc.cancelJobID, svc.cancelUserID, svc.cancelRole)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}
