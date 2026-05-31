package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestHealthHandlerReportsOKWhenDependenciesAreHealthy(t *testing.T) {
	e := echo.New()
	h := NewHealthHandler(HealthChecks{
		DB: func(context.Context) error { return nil },
		NATS: func(context.Context) error {
			return nil
		},
		ArticleGeneratorEnabled: true,
	})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)

	if err := h.Get(e.NewContext(req, rec)); err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestHealthHandlerReportsUnavailableWhenNATSIsUnhealthy(t *testing.T) {
	e := echo.New()
	h := NewHealthHandler(HealthChecks{
		DB: func(context.Context) error { return nil },
		NATS: func(context.Context) error {
			return errors.New("nats down")
		},
		ArticleGeneratorEnabled: true,
	})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)

	if err := h.Get(e.NewContext(req, rec)); err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", rec.Code)
	}
}
