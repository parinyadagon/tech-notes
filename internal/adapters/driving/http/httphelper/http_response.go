package httphelper

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

const (
	DefaultPage  = 1
	DefaultLimit = 10
	MaxLimit     = 100
)

type response struct {
	Data interface{} `json:"data"`
}

type pagedResponse struct {
	Data  interface{} `json:"data"`
	Total int         `json:"total"`
	Page  int         `json:"page"`
	Limit int         `json:"limit"`
}

// OK sends a 200 JSON response wrapping data.
func OK(c echo.Context, data interface{}) error {
	return c.JSON(http.StatusOK, response{Data: data})
}

// Created sends a 201 JSON response wrapping data.
func Created(c echo.Context, data interface{}) error {
	return c.JSON(http.StatusCreated, response{Data: data})
}

// Accepted sends a 202 JSON response wrapping data.
func Accepted(c echo.Context, data interface{}) error {
	return c.JSON(http.StatusAccepted, response{Data: data})
}

// Paged sends a 200 paginated JSON response.
func Paged(c echo.Context, data interface{}, total, page, limit int) error {
	return c.JSON(http.StatusOK, pagedResponse{Data: data, Total: total, Page: page, Limit: limit})
}

// ParsePagination extracts page and limit from query params with safe defaults.
func ParsePagination(c echo.Context) (page, limit int) {
	page, _ = strconv.Atoi(c.QueryParam("page"))
	limit, _ = strconv.Atoi(c.QueryParam("limit"))
	if page < 1 {
		page = DefaultPage
	}
	if limit < 1 {
		limit = DefaultLimit
	}
	if limit > MaxLimit {
		limit = MaxLimit
	}
	return
}
