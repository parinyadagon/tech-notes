package domain

import "time"

// ArticleStatus represents the publication state of a article.
type ArticleStatus string

const (
	ArticleStatusDraft     ArticleStatus = "draft"
	ArticleStatusPublished ArticleStatus = "published"
)

// Tag is a content category for articles.
type Tag struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

// ArticleAuthor is the public author summary returned with articles.
type ArticleAuthor struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
}

// Article is the core blog article entity.
type Article struct {
	ID             uint           `json:"id"`
	Slug           string         `json:"slug"`
	Title          string         `json:"title"`
	Description    string         `json:"description"`
	SeoKeywords    []string       `json:"seo_keywords"`
	Content        string         `json:"content"`
	ReadingTime    string         `json:"reading_time"`
	Date           time.Time      `json:"date"`
	AuthorID       *uint          `json:"author_id"`
	Author         *ArticleAuthor `json:"author,omitempty"`
	Status         ArticleStatus  `json:"status"`
	ViewCount      uint64         `json:"view_count"`
	Tags           []Tag          `json:"tags"`
	Series         *SeriesSummary `json:"series,omitempty"`
	SeriesID       *uint          `json:"-"`
	SeriesPosition *int           `json:"series_position,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

// --- DTOs ---

type CreateArticleInput struct {
	Slug        string
	Title       string
	Description string
	SeoKeywords []string
	Content     string
	ReadingTime string
	Date        string // "YYYY-MM-DD"
	Tags        []string
	AuthorID    uint
	Status      string // "draft" | "published"; defaults to "draft" if empty
}

type UpdateArticleInput struct {
	Slug           *string
	Title          *string
	Description    *string
	SeoKeywords    []string // nil = no change, []string{} = clear all SEO keywords
	Content        *string
	ReadingTime    *string
	Date           *string
	Tags           []string // nil = no change, []string{} = clear all tags
	Status         *string  // nil = no change
	SeriesSlug     *string  // nil = no change, "" = remove from series
	SeriesPosition *int     // nil = no change
}

type ArticleViewResult struct {
	Counted   bool   `json:"counted"`
	ViewCount uint64 `json:"view_count"`
}
