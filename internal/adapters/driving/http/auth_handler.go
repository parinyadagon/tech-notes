package handler

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"tech-notes/internal/adapters/driving/http/httphelper"
	"tech-notes/internal/adapters/driving/http/middleware"
	"tech-notes/internal/core/domain"
	"tech-notes/internal/core/port"
)

type AuthHandler struct {
	authSvc port.AuthService
	log     *zap.Logger
}

func NewAuthHandler(authSvc port.AuthService, log *zap.Logger) *AuthHandler {
	return &AuthHandler{authSvc: authSvc, log: log}
}

type loginRequest struct {
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

func (h *AuthHandler) Login(c echo.Context) error {
	var req loginRequest
	if err := httphelper.BindAndValidate(c, &req); err != nil {
		return err
	}
	session, user, err := h.authSvc.Login(c.Request().Context(), domain.LoginInput{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	c.SetCookie(&http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    session.ID,
		Expires:  session.ExpiresAt,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
	})
	return httphelper.OK(c, map[string]interface{}{
		"id":       user.ID,
		"username": user.Username,
		"email":    user.Email,
		"role":     user.Role,
	})
}

func (h *AuthHandler) Logout(c echo.Context) error {
	cookie, err := c.Cookie(middleware.SessionCookieName)
	if err == nil {
		_ = h.authSvc.Logout(c.Request().Context(), cookie.Value)
	}
	c.SetCookie(&http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    "",
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
	})
	return httphelper.OK(c, map[string]string{"message": "logged out"})
}

func (h *AuthHandler) Me(c echo.Context) error {
	user := middleware.CurrentUser(c)
	return httphelper.OK(c, map[string]interface{}{
		"id":       user.ID,
		"username": user.Username,
		"email":    user.Email,
		"role":     user.Role,
	})
}

// --- User management (admin only) ---

type createUserRequest struct {
	Username string      `json:"username" validate:"required,min=2,max=50"`
	Email    string      `json:"email"    validate:"required,email"`
	Password string      `json:"password" validate:"required,min=8"`
	Role     domain.Role `json:"role"`
}

type updateUserRequest struct {
	Username *string      `json:"username" validate:"omitempty,min=2,max=50"`
	Email    *string      `json:"email"    validate:"omitempty,email"`
	Password *string      `json:"password" validate:"omitempty,min=8"`
	Role     *domain.Role `json:"role"`
}

func (h *AuthHandler) ListUsers(c echo.Context) error {
	users, err := h.authSvc.ListUsers(c.Request().Context())
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	type userView struct {
		ID       uint        `json:"id"`
		Username string      `json:"username"`
		Email    string      `json:"email"`
		Role     domain.Role `json:"role"`
	}
	resp := make([]userView, len(users))
	for i, u := range users {
		resp[i] = userView{ID: u.ID, Username: u.Username, Email: u.Email, Role: u.Role}
	}
	return httphelper.OK(c, resp)
}

func (h *AuthHandler) CreateUser(c echo.Context) error {
	var req createUserRequest
	if err := httphelper.BindAndValidate(c, &req); err != nil {
		return err
	}
	if !req.Role.IsValid() {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid role")
	}
	user, err := h.authSvc.CreateUser(c.Request().Context(), domain.CreateUserInput{
		Username: req.Username,
		Email:    req.Email,
		Password: req.Password,
		Role:     req.Role,
	})
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.Created(c, map[string]interface{}{
		"id": user.ID, "username": user.Username, "email": user.Email, "role": user.Role,
	})
}

func (h *AuthHandler) UpdateUser(c echo.Context) error {
	var id uint
	if err := echo.PathParamsBinder(c).Uint("id", &id).BindError(); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid user id")
	}
	var req updateUserRequest
	if err := httphelper.BindAndValidate(c, &req); err != nil {
		return err
	}
	if req.Role != nil && !req.Role.IsValid() {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid role")
	}
	if currentUser := middleware.CurrentUser(c); currentUser != nil && currentUser.ID == id && req.Role != nil && *req.Role != domain.RoleAdmin {
		return echo.NewHTTPError(http.StatusBadRequest, "cannot remove your own admin role")
	}
	user, err := h.authSvc.UpdateUser(c.Request().Context(), id, domain.UpdateUserInput{
		Username: req.Username,
		Email:    req.Email,
		Password: req.Password,
		Role:     req.Role,
	})
	if err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, map[string]interface{}{
		"id": user.ID, "username": user.Username, "email": user.Email, "role": user.Role,
	})
}

func (h *AuthHandler) DeleteUser(c echo.Context) error {
	var id uint
	if err := echo.PathParamsBinder(c).Uint("id", &id).BindError(); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid user id")
	}
	if currentUser := middleware.CurrentUser(c); currentUser != nil && currentUser.ID == id {
		return echo.NewHTTPError(http.StatusBadRequest, "cannot delete your own account")
	}
	if err := h.authSvc.DeleteUser(c.Request().Context(), id); err != nil {
		return httphelper.HandleError(c, err)
	}
	return httphelper.OK(c, map[string]string{"message": "user deleted"})
}
