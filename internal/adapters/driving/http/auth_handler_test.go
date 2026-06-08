package handler

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"tech-notes/internal/adapters/driving/http/middleware"
	"tech-notes/internal/core/domain"
)

type authHandlerServiceStub struct {
	loginCalled      bool
	createUserCalled bool
	updateUserCalled bool
	deleteUserID     uint
}

func (s *authHandlerServiceStub) Login(context.Context, domain.LoginInput) (*domain.Session, *domain.User, error) {
	s.loginCalled = true
	return &domain.Session{ID: "session-token", ExpiresAt: time.Now().Add(time.Hour)}, &domain.User{
		ID:       7,
		Username: "admin",
		Email:    "admin@example.com",
		Role:     domain.RoleAdmin,
	}, nil
}

func (s *authHandlerServiceStub) Logout(context.Context, string) error {
	return nil
}

func (s *authHandlerServiceStub) GetCurrentUser(context.Context, string) (*domain.User, error) {
	return nil, nil
}

func (s *authHandlerServiceStub) ListUsers(context.Context) ([]*domain.User, error) {
	return []*domain.User{{ID: 7, Username: "admin", Email: "admin@example.com", Role: domain.RoleAdmin}}, nil
}

func (s *authHandlerServiceStub) CreateUser(context.Context, domain.CreateUserInput) (*domain.User, error) {
	s.createUserCalled = true
	return &domain.User{ID: 8, Username: "author", Email: "author@example.com", Role: domain.RoleAuthor}, nil
}

func (s *authHandlerServiceStub) UpdateUser(context.Context, uint, domain.UpdateUserInput) (*domain.User, error) {
	s.updateUserCalled = true
	return &domain.User{ID: 8, Username: "author", Email: "author@example.com", Role: domain.RoleAuthor}, nil
}

func (s *authHandlerServiceStub) DeleteUser(_ context.Context, id uint) error {
	s.deleteUserID = id
	return nil
}

func TestAuthLoginSetsSecureSessionCookie(t *testing.T) {
	e := echo.New()
	svc := &authHandlerServiceStub{}
	h := NewAuthHandler(svc, zap.NewNop())
	body := `{"email":"admin@example.com","password":"password123"}`
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if err := h.Login(c); err != nil {
		t.Fatalf("Login returned error: %v", err)
	}
	if !svc.loginCalled {
		t.Fatal("service Login should be called")
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("expected one cookie, got %d", len(cookies))
	}
	cookie := cookies[0]
	if cookie.Name != middleware.SessionCookieName || cookie.Value != "session-token" {
		t.Fatalf("unexpected session cookie: %#v", cookie)
	}
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" {
		t.Fatalf("session cookie should be secure, got %#v", cookie)
	}
	if strings.Contains(rec.Body.String(), "PasswordHash") || strings.Contains(rec.Body.String(), "session-token") {
		t.Fatalf("response should not leak password hash or session token: %s", rec.Body.String())
	}
}

func TestAuthCreateUserRejectsInvalidRoleBeforeService(t *testing.T) {
	e := echo.New()
	svc := &authHandlerServiceStub{}
	h := NewAuthHandler(svc, zap.NewNop())
	body := `{"username":"user","email":"user@example.com","password":"password123","role":"owner"}`
	req := httptest.NewRequest(http.MethodPost, "/api/users", bytes.NewBufferString(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := h.CreateUser(c)
	if err == nil {
		t.Fatal("expected invalid role error")
	}
	httpErr, ok := err.(*echo.HTTPError)
	if !ok {
		t.Fatalf("expected echo.HTTPError, got %T", err)
	}
	if httpErr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", httpErr.Code)
	}
	if svc.createUserCalled {
		t.Fatal("service CreateUser should not be called for invalid role")
	}
}

func TestAuthUpdateUserRejectsInvalidIDBeforeService(t *testing.T) {
	e := echo.New()
	svc := &authHandlerServiceStub{}
	h := NewAuthHandler(svc, zap.NewNop())
	req := httptest.NewRequest(http.MethodPatch, "/api/users/not-a-number", strings.NewReader(`{"email":"user@example.com"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("not-a-number")

	err := h.UpdateUser(c)
	if err == nil {
		t.Fatal("expected invalid id error")
	}
	httpErr, ok := err.(*echo.HTTPError)
	if !ok {
		t.Fatalf("expected echo.HTTPError, got %T", err)
	}
	if httpErr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", httpErr.Code)
	}
	if svc.updateUserCalled {
		t.Fatal("service UpdateUser should not be called for invalid id")
	}
}

func TestAuthUpdateUserRejectsSelfAdminDemotionBeforeService(t *testing.T) {
	e := echo.New()
	svc := &authHandlerServiceStub{}
	h := NewAuthHandler(svc, zap.NewNop())
	req := httptest.NewRequest(http.MethodPut, "/api/users/8", strings.NewReader(`{"role":"author"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("8")
	c.Set(middleware.UserContextKey, &domain.User{ID: 8, Role: domain.RoleAdmin})

	err := h.UpdateUser(c)
	if err == nil {
		t.Fatal("expected self-demotion error")
	}
	httpErr, ok := err.(*echo.HTTPError)
	if !ok {
		t.Fatalf("expected echo.HTTPError, got %T", err)
	}
	if httpErr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", httpErr.Code)
	}
	if svc.updateUserCalled {
		t.Fatal("service UpdateUser should not be called for self-demotion")
	}
}

func TestAuthDeleteUserRejectsSelfDeleteBeforeService(t *testing.T) {
	e := echo.New()
	svc := &authHandlerServiceStub{}
	h := NewAuthHandler(svc, zap.NewNop())
	req := httptest.NewRequest(http.MethodDelete, "/api/users/7", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("7")
	c.Set(middleware.UserContextKey, &domain.User{ID: 7, Role: domain.RoleAdmin})

	err := h.DeleteUser(c)
	if err == nil {
		t.Fatal("expected self-delete error")
	}
	httpErr, ok := err.(*echo.HTTPError)
	if !ok {
		t.Fatalf("expected echo.HTTPError, got %T", err)
	}
	if httpErr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", httpErr.Code)
	}
	if svc.deleteUserID != 0 {
		t.Fatalf("service DeleteUser should not be called for self-delete, got id %d", svc.deleteUserID)
	}
}
