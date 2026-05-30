package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"

	"personal-bloggx/internal/core/domain"
)

type authServiceStub struct {
	user *domain.User
	err  error
}

func (s authServiceStub) Login(context.Context, domain.LoginInput) (*domain.Session, *domain.User, error) {
	return nil, nil, nil
}

func (s authServiceStub) Logout(context.Context, string) error {
	return nil
}

func (s authServiceStub) GetCurrentUser(context.Context, string) (*domain.User, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.user, nil
}

func (s authServiceStub) ListUsers(context.Context) ([]*domain.User, error) {
	return nil, nil
}

func (s authServiceStub) CreateUser(context.Context, domain.CreateUserInput) (*domain.User, error) {
	return nil, nil
}

func (s authServiceStub) UpdateUser(context.Context, uint, domain.UpdateUserInput) (*domain.User, error) {
	return nil, nil
}

func (s authServiceStub) DeleteUser(context.Context, uint) error {
	return nil
}

func TestRequireAuthRequiresSessionCookie(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/secure", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := RequireAuth(authServiceStub{})(func(c echo.Context) error {
		t.Fatal("next handler should not be called")
		return nil
	})(c)

	httpErr, ok := err.(*echo.HTTPError)
	if !ok {
		t.Fatalf("expected echo.HTTPError, got %T", err)
	}
	if httpErr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", httpErr.Code)
	}
}

func TestRequireAuthSetsCurrentUser(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/secure", nil)
	req.AddCookie(&http.Cookie{Name: SessionCookieName, Value: "session"})
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	expectedUser := &domain.User{ID: 7, Role: domain.RoleAdmin}

	called := false
	err := RequireAuth(authServiceStub{user: expectedUser})(func(c echo.Context) error {
		called = true
		if CurrentUser(c) != expectedUser {
			t.Fatalf("expected current user set in context, got %#v", CurrentUser(c))
		}
		return nil
	})(c)
	if err != nil {
		t.Fatalf("RequireAuth returned error: %v", err)
	}
	if !called {
		t.Fatal("next handler should be called")
	}
}

func TestRequireAnyRoleEnforcesAllowedRoles(t *testing.T) {
	tests := []struct {
		name     string
		user     *domain.User
		wantCode int
	}{
		{name: "missing user", user: nil, wantCode: http.StatusUnauthorized},
		{name: "wrong role", user: &domain.User{Role: domain.RoleAuthor}, wantCode: http.StatusForbidden},
		{name: "allowed role", user: &domain.User{Role: domain.RoleAdmin}, wantCode: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			req := httptest.NewRequest(http.MethodGet, "/admin", nil)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)
			if tt.user != nil {
				c.Set(UserContextKey, tt.user)
			}

			called := false
			err := RequireAnyRole(domain.RoleAdmin)(func(c echo.Context) error {
				called = true
				return nil
			})(c)

			if tt.wantCode == 0 {
				if err != nil {
					t.Fatalf("expected allowed request, got %v", err)
				}
				if !called {
					t.Fatal("next handler should be called")
				}
				return
			}
			httpErr, ok := err.(*echo.HTTPError)
			if !ok {
				t.Fatalf("expected echo.HTTPError, got %T", err)
			}
			if httpErr.Code != tt.wantCode {
				t.Fatalf("expected status %d, got %d", tt.wantCode, httpErr.Code)
			}
			if called {
				t.Fatal("next handler should not be called")
			}
		})
	}
}
