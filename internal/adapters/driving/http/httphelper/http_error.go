package httphelper

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"personal-bloggx/internal/core/domain"
	"personal-bloggx/utils/errs"
)

// MapError converts a domain/app error into an appropriate echo.HTTPError.
// Internal error details are never exposed to the caller — all 5xx responses
// return the generic "internal server error" message.
func MapError(err error) *echo.HTTPError {
	var appErr *errs.AppError
	if errors.As(err, &appErr) {
		return echo.NewHTTPError(appErr.Code, appErr.Message)
	}
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return echo.NewHTTPError(http.StatusNotFound, "not found")
	case errors.Is(err, domain.ErrUnauthorized):
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	case errors.Is(err, domain.ErrForbidden):
		return echo.NewHTTPError(http.StatusForbidden, "forbidden")
	case errors.Is(err, domain.ErrConflict):
		return echo.NewHTTPError(http.StatusConflict, "resource already exists")
	case errors.Is(err, domain.ErrInvalidInput):
		return echo.NewHTTPError(http.StatusBadRequest, "invalid input")
	default:
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}
}

// HandleError is the single logging point for handler errors.
//
// Rules:
//   - 5xx (unexpected): logged at ERROR with full error chain for debugging.
//   - 4xx (expected domain errors): logged at WARN — useful for audit but not alarming.
//
// The HTTP response always uses the sanitized message from MapError;
// internal error details are never sent to the client.
func HandleError(c echo.Context, err error, log *zap.Logger) error {
	httpErr := MapError(err)
	if httpErr.Code >= http.StatusInternalServerError {
		log.Error("internal server error",
			zap.String("method", c.Request().Method),
			zap.String("path", c.Request().URL.Path),
			zap.Error(err),
		)
	} else {
		log.Warn("request error",
			zap.String("method", c.Request().Method),
			zap.String("path", c.Request().URL.Path),
			zap.Int("status", httpErr.Code),
			zap.Error(err),
		)
	}
	return httpErr
}
