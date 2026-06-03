package domain

import "time"

// Project is a portfolio project entity.
type Project struct {
	ID          uint      `json:"id"`
	Slug        string    `json:"slug"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Href        string    `json:"href"`
	DemoHref    string    `json:"demo_href"`
	Year        string    `json:"year"`
	Status      string    `json:"status"` // "draft" | "published"
	AuthorID    *uint     `json:"author_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// --- DTOs ---

type CreateProjectInput struct {
	Name        string
	Description string
	Href        string
	DemoHref    string
	Year        string
	Status      string // "draft" | "published"
	AuthorID    uint
}

type UpdateProjectInput struct {
	Name        *string
	Description *string
	Href        *string
	DemoHref    *string
	Year        *string
	Status      *string
}
