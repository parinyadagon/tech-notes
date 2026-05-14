package domain

import (
	"errors"
	"time"
)

// Sentinel errors — used by services and mapped to HTTP codes by httphelper.
var (
	ErrNotFound     = errors.New("not found")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
	ErrConflict     = errors.New("already exists")
	ErrInvalidInput = errors.New("invalid input")
)

// Role defines user access levels.
type Role string

const (
	RoleAdmin  Role = "admin"
	RoleAuthor Role = "author"
)

// IsAdmin returns true when the role is admin.
func (r Role) IsAdmin() bool { return r == RoleAdmin }

// IsAuthor returns true when the role is author.
func (r Role) IsAuthor() bool { return r == RoleAuthor }

// IsValid reports whether the role is a known value.
func (r Role) IsValid() bool { return r == RoleAdmin || r == RoleAuthor }

// CanWriteContent reports whether the role is allowed to create/edit/delete content.
// Ownership checks (author can only edit own content) are enforced in the service layer.
func (r Role) CanWriteContent() bool { return r == RoleAdmin || r == RoleAuthor }

// User is the core user entity.
type User struct {
	ID           uint      `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         Role      `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Session represents a server-side session record.
type Session struct {
	ID        string
	UserID    uint
	ExpiresAt time.Time
	CreatedAt time.Time
}

// --- DTOs (input types for service calls) ---

type LoginInput struct {
	Email    string
	Password string
}

type CreateUserInput struct {
	Username string
	Email    string
	Password string
	Role     Role
}

type UpdateUserInput struct {
	Username *string
	Email    *string
	Password *string
	Role     *Role
}
