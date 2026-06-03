package handler

import (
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

type projectServiceHandlerStub struct {
	createCalled     bool
	updateSlug       string
	updateInput      domain.UpdateProjectInput
	updateCallerID   uint
	updateCallerRole domain.Role
	deleteSlug       string
	deleteCallerID   uint
	deleteCallerRole domain.Role
	listCallerID     uint
	listCallerRole   domain.Role
	getCallerID      uint
	getCallerRole    domain.Role
}

func (s *projectServiceHandlerStub) List(context.Context, int, int) ([]*domain.Project, int, error) {
	return []*domain.Project{{ID: 1, Name: "tool"}}, 1, nil
}

func (s *projectServiceHandlerStub) ListSecure(_ context.Context, _ int, _ int, callerID uint, callerRole domain.Role) ([]*domain.Project, int, error) {
	s.listCallerID = callerID
	s.listCallerRole = callerRole
	return []*domain.Project{{ID: 1, Name: "tool"}}, 1, nil
}

func (s *projectServiceHandlerStub) GetBySlug(context.Context, string) (*domain.Project, error) {
	return &domain.Project{Slug: "tool", Name: "tool"}, nil
}

func (s *projectServiceHandlerStub) GetSecureBySlug(_ context.Context, _ string, callerID uint, callerRole domain.Role) (*domain.Project, error) {
	s.getCallerID = callerID
	s.getCallerRole = callerRole
	return &domain.Project{Slug: "tool", Name: "tool"}, nil
}

func (s *projectServiceHandlerStub) Create(context.Context, domain.CreateProjectInput) (*domain.Project, error) {
	s.createCalled = true
	return &domain.Project{Slug: "tool", Name: "tool"}, nil
}

func (s *projectServiceHandlerStub) Update(_ context.Context, slug string, input domain.UpdateProjectInput, callerID uint, callerRole domain.Role) (*domain.Project, error) {
	s.updateSlug = slug
	s.updateInput = input
	s.updateCallerID = callerID
	s.updateCallerRole = callerRole
	return &domain.Project{Slug: slug, Name: slug}, nil
}

func (s *projectServiceHandlerStub) Delete(_ context.Context, slug string, callerID uint, callerRole domain.Role) error {
	s.deleteSlug = slug
	s.deleteCallerID = callerID
	s.deleteCallerRole = callerRole
	return nil
}

func TestProjectCreateRejectsInvalidStatusBeforeService(t *testing.T) {
	e := echo.New()
	svc := &projectServiceHandlerStub{}
	h := NewProjectHandler(svc, zap.NewNop())
	body := `{"name":"tool","description":"desc","year":"2026","status":"archived"}`
	req := httptest.NewRequest(http.MethodPost, "/api/projects", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set(middleware.UserContextKey, &domain.User{ID: 7, Role: domain.RoleAdmin})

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
		t.Fatal("service Create should not be called for invalid payload")
	}
}

func TestProjectListSecurePassesCallerToService(t *testing.T) {
	e := echo.New()
	svc := &projectServiceHandlerStub{}
	h := NewProjectHandler(svc, zap.NewNop())
	req := httptest.NewRequest(http.MethodGet, "/api/projects/secure", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set(middleware.UserContextKey, &domain.User{ID: 7, Role: domain.RoleAuthor})

	if err := h.ListSecure(c); err != nil {
		t.Fatalf("ListSecure returned error: %v", err)
	}
	if svc.listCallerID != 7 || svc.listCallerRole != domain.RoleAuthor {
		t.Fatalf("unexpected ListSecure caller: %d/%q", svc.listCallerID, svc.listCallerRole)
	}
}

func TestProjectGetSecurePassesCallerToService(t *testing.T) {
	e := echo.New()
	svc := &projectServiceHandlerStub{}
	h := NewProjectHandler(svc, zap.NewNop())
	req := httptest.NewRequest(http.MethodGet, "/api/projects/secure/tool", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("slug")
	c.SetParamValues("tool")
	c.Set(middleware.UserContextKey, &domain.User{ID: 7, Role: domain.RoleAuthor})

	if err := h.GetSecureBySlug(c); err != nil {
		t.Fatalf("GetSecureBySlug returned error: %v", err)
	}
	if svc.getCallerID != 7 || svc.getCallerRole != domain.RoleAuthor {
		t.Fatalf("unexpected GetSecureBySlug caller: %d/%q", svc.getCallerID, svc.getCallerRole)
	}
}

func TestProjectUpdatePassesCallerAndPayloadToService(t *testing.T) {
	e := echo.New()
	svc := &projectServiceHandlerStub{}
	h := NewProjectHandler(svc, zap.NewNop())
	body := `{"name":"new-tool","year":"2027","status":"published"}`
	req := httptest.NewRequest(http.MethodPatch, "/api/projects/tool", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("slug")
	c.SetParamValues("tool")
	c.Set(middleware.UserContextKey, &domain.User{ID: 7, Role: domain.RoleAuthor})

	if err := h.Update(c); err != nil {
		t.Fatalf("Update returned error: %v", err)
	}
	if svc.updateSlug != "tool" || svc.updateCallerID != 7 || svc.updateCallerRole != domain.RoleAuthor {
		t.Fatalf("unexpected update args: slug=%q caller=%d/%q", svc.updateSlug, svc.updateCallerID, svc.updateCallerRole)
	}
	if svc.updateInput.Name == nil || *svc.updateInput.Name != "new-tool" {
		t.Fatalf("expected name payload forwarded, got %#v", svc.updateInput.Name)
	}
	if svc.updateInput.Status == nil || *svc.updateInput.Status != "published" {
		t.Fatalf("expected status payload forwarded, got %#v", svc.updateInput.Status)
	}
}

func TestProjectDeletePassesCallerToService(t *testing.T) {
	e := echo.New()
	svc := &projectServiceHandlerStub{}
	h := NewProjectHandler(svc, zap.NewNop())
	req := httptest.NewRequest(http.MethodDelete, "/api/projects/tool", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("slug")
	c.SetParamValues("tool")
	c.Set(middleware.UserContextKey, &domain.User{ID: 7, Role: domain.RoleAdmin})

	if err := h.Delete(c); err != nil {
		t.Fatalf("Delete returned error: %v", err)
	}
	if svc.deleteSlug != "tool" || svc.deleteCallerID != 7 || svc.deleteCallerRole != domain.RoleAdmin {
		t.Fatalf("unexpected Delete args: slug=%q caller=%d/%q", svc.deleteSlug, svc.deleteCallerID, svc.deleteCallerRole)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}
