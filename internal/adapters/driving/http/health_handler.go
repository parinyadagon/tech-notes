package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
)

type HealthChecks struct {
	DB func(context.Context) error
}

type HealthHandler struct {
	checks HealthChecks
}

func NewHealthHandler(checks HealthChecks) *HealthHandler {
	return &HealthHandler{checks: checks}
}

func (h *HealthHandler) Get(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 3*time.Second)
	defer cancel()

	status := map[string]string{"service": "ok", "database": "ok"}
	healthy := true
	if h.checks.DB != nil {
		if err := h.checks.DB(ctx); err != nil {
			status["database"] = "unhealthy"
			healthy = false
		}
	}
	code := http.StatusOK
	if !healthy {
		code = http.StatusServiceUnavailable
		status["service"] = "unhealthy"
	}
	return c.JSON(code, map[string]any{"status": status})
}
