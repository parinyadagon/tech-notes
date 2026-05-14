package domain

import "time"

// PostStatus represents the publication state of a post.
type PostStatus string

const (
	PostStatusDraft     PostStatus = "draft"
	PostStatusPublished PostStatus = "published"
)

// Tag is a content category for posts.
type Tag struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

// Post is the core blog post entity.
type Post struct {
	ID          uint       `json:"id"`
	Slug        string     `json:"slug"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Content     string     `json:"content"`
	ReadingTime string     `json:"reading_time"`
	Date        time.Time  `json:"date"`
	AuthorID    *uint      `json:"author_id"`
	Status      PostStatus `json:"status"`
	Tags        []Tag      `json:"tags"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// --- DTOs ---

type CreateArticleInput struct {
	Slug        string
	Title       string
	Description string
	Content     string
	ReadingTime string
	Date        string // "YYYY-MM-DD"
	Tags        []string
	AuthorID    uint
	Status      string // "draft" | "published"; defaults to "draft" if empty
}

type UpdateArticleInput struct {
	Title       *string
	Description *string
	Content     *string
	ReadingTime *string
	Date        *string
	Tags        []string // nil = no change, []string{} = clear all tags
	Status      *string  // nil = no change
}
