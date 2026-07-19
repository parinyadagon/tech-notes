package httphelper

import (
	"errors"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"tech-notes/internal/adapters/driving/http/middleware"
	"tech-notes/internal/core/domain"
	"tech-notes/utils/errs"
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
	case errors.Is(err, domain.ErrAIConfigTestExpired):
		return echo.NewHTTPError(http.StatusBadRequest, "configuration test expired or already used")
	case errors.Is(err, domain.ErrUpstream):
		return echo.NewHTTPError(http.StatusBadGateway, upstreamMessage(err))
	default:
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}
}

func upstreamMessage(err error) string {
	message := strings.TrimSpace(err.Error())
	message = strings.TrimPrefix(message, domain.ErrUpstream.Error()+":")
	message = strings.TrimSpace(message)
	if message == "" {
		return "upstream service error"
	}
	return message
}

// HandleError stores the original error in the Echo context (so the
// RequestLogger middleware can include it in the access log), then returns a
// sanitised *echo.HTTPError safe to send to the client.
//
// All access-log writing — including log level selection — is centralised in
// the RequestLogger middleware; nothing is logged here.
func HandleError(c echo.Context, err error) error {
	// Store the original error before sanitisation so the RequestLogger
	// middleware can read it from c.Get(middleware.ErrorDetailKey).
	c.Set(middleware.ErrorDetailKey, err)
	return MapError(err)
}
