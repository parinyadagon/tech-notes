package middleware

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"personal-bloggx/internal/core/domain"
	"personal-bloggx/internal/core/port"
)

const (
	SessionCookieName = "session_id"
	UserContextKey    = "current_user"
)

// RequireAuth reads the session cookie, resolves the current user via AuthService,
// and stores the user in the echo context. Returns 401 if not authenticated.
func RequireAuth(authSvc port.AuthService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			cookie, err := c.Cookie(SessionCookieName)
			if err != nil {
				return echo.NewHTTPError(http.StatusUnauthorized, "authentication required")
			}
			user, err := authSvc.GetCurrentUser(c.Request().Context(), cookie.Value)
			if err != nil {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid or expired session")
			}
			c.Set(UserContextKey, user)
			return next(c)
		}
	}
}

// RequireRole returns 403 if the authenticated user does not have the exact role.
// Must be used after RequireAuth.
func RequireRole(role domain.Role) echo.MiddlewareFunc {
	return RequireAnyRole(role)
}

// RequireAnyRole returns 403 if the authenticated user does not have at least one
// of the allowed roles. Must be used after RequireAuth.
func RequireAnyRole(roles ...domain.Role) echo.MiddlewareFunc {
	allowed := make(map[domain.Role]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			user, ok := c.Get(UserContextKey).(*domain.User)
			if !ok || user == nil {
				return echo.NewHTTPError(http.StatusUnauthorized, "authentication required")
			}
			if _, ok := allowed[user.Role]; !ok {
				return echo.NewHTTPError(http.StatusForbidden, "insufficient permissions")
			}
			return next(c)
		}
	}
}

// CurrentUser retrieves the authenticated user from echo context.
func CurrentUser(c echo.Context) *domain.User {
	u, _ := c.Get(UserContextKey).(*domain.User)
	return u
}
