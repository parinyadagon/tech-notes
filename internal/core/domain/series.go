package domain

import "time"

// Series is a collection of related articles published in order.
type Series struct {
	ID          uint      `json:"id"`
	Slug        string    `json:"slug"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Articles    []Article `json:"articles,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// SeriesSummary is embedded in Article to give navigation context.
type SeriesSummary struct {
	Slug     string     `json:"slug"`
	Title    string     `json:"title"`
	Position int        `json:"position"`
	Total    int        `json:"total"`
	Prev     *SeriesNav `json:"prev"`
	Next     *SeriesNav `json:"next"`
}

// SeriesNav holds minimal info for adjacent article links within a series.
type SeriesNav struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

// --- DTOs ---

type CreateSeriesInput struct {
	Slug        string
	Title       string
	Description string
}

type UpdateSeriesInput struct {
	Title       *string
	Description *string
}

type AssignSeriesInput struct {
	SeriesSlug *string // nil = remove from series
	Position   *int
}

type BatchAssignItem struct {
	ArticleSlug string
	Position    int
}

type BatchAssignArticlesInput struct {
	SeriesSlug string
	Articles   []BatchAssignItem
}
