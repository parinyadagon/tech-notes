package httphelper

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/labstack/echo/v4"

	"tech-notes/internal/adapters/driving/http/middleware"
	"tech-notes/internal/core/domain"
	"tech-notes/utils/errs"
)

func TestMapErrorMapsDomainAndAppErrors(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		code    int
		message string
	}{
		{name: "not found", err: domain.ErrNotFound, code: http.StatusNotFound, message: "not found"},
		{name: "unauthorized", err: domain.ErrUnauthorized, code: http.StatusUnauthorized, message: "unauthorized"},
		{name: "forbidden", err: domain.ErrForbidden, code: http.StatusForbidden, message: "forbidden"},
		{name: "conflict", err: domain.ErrConflict, code: http.StatusConflict, message: "resource already exists"},
		{name: "invalid input", err: domain.ErrInvalidInput, code: http.StatusBadRequest, message: "invalid input"},
		{name: "upstream detail", err: fmt.Errorf("%w: suggestion model returned invalid JSON", domain.ErrUpstream), code: http.StatusBadGateway, message: "suggestion model returned invalid JSON"},
		{name: "app error", err: errs.New(http.StatusTooManyRequests, "slow down"), code: http.StatusTooManyRequests, message: "slow down"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			httpErr := MapError(tt.err)
			if httpErr.Code != tt.code {
				t.Fatalf("expected status %d, got %d", tt.code, httpErr.Code)
			}
			if httpErr.Message != tt.message {
				t.Fatalf("expected message %q, got %#v", tt.message, httpErr.Message)
			}
		})
	}
}

func TestMapErrorSanitizesUnknownErrors(t *testing.T) {
	httpErr := MapError(errors.New("database password leaked in stack trace"))

	if httpErr.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", httpErr.Code)
	}
	if httpErr.Message != "internal server error" {
		t.Fatalf("expected sanitized message, got %#v", httpErr.Message)
	}
}

func TestHandleErrorStoresOriginalErrorDetail(t *testing.T) {
	e := echo.New()
	c := e.NewContext(nil, nil)
	original := errors.New("original failure")

	err := HandleError(c, original)
	if err == nil {
		t.Fatal("expected mapped error")
	}
	if c.Get(middleware.ErrorDetailKey) != original {
		t.Fatalf("expected original error stored in context, got %#v", c.Get(middleware.ErrorDetailKey))
	}
}
