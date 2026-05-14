package httphelper

import (
	"net/http"

	"github.com/labstack/echo/v4"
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

// Paged sends a 200 paginated JSON response.
func Paged(c echo.Context, data interface{}, total, page, limit int) error {
	return c.JSON(http.StatusOK, pagedResponse{Data: data, Total: total, Page: page, Limit: limit})
}
