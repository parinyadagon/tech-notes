package httphelper

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"

	"personal-bloggx/internal/core/domain"
	"personal-bloggx/utils/errs"
)

// MapError converts a domain/app error into an appropriate echo.HTTPError.
func MapError(err error) *echo.HTTPError {
	// Check AppError first (has explicit HTTP code)
	var appErr *errs.AppError
	if errors.As(err, &appErr) {
		return echo.NewHTTPError(appErr.Code, appErr.Message)
	}
	// Map domain sentinels to HTTP status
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
