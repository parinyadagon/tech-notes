package domain

import "errors"

// Sentinel errors — used across all layers and mapped to HTTP codes by httphelper.
// Use errors.Is() to check for these in service/handler layers.
var (
	ErrNotFound     = errors.New("not found")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
	ErrConflict     = errors.New("already exists")
	ErrInvalidInput = errors.New("invalid input")
	ErrUpstream     = errors.New("upstream service error")
)
