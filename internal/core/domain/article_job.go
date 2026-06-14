package domain

import (
	"encoding/json"
	"time"
)

const ArticleGeneratorSchemaVersion = "article-generator.v1"

type ArticleJobStatus string

const (
	ArticleJobStatusPending   ArticleJobStatus = "pending"
	ArticleJobStatusRunning   ArticleJobStatus = "running"
	ArticleJobStatusCompleted ArticleJobStatus = "completed"
	ArticleJobStatusFailed    ArticleJobStatus = "failed"
)

type ArticleJobEventType string

const (
	ArticleJobEventTypeProgress ArticleJobEventType = "progress"
	ArticleJobEventTypeDone     ArticleJobEventType = "done"
	ArticleJobEventTypeInvalid  ArticleJobEventType = "invalid"
)

type ArticleBriefSummary struct {
	Audience      string   `json:"audience"`
	ReaderLevel   string   `json:"reader_level"`
	Mood          string   `json:"mood"`
	Tone          string   `json:"tone"`
	Depth         string   `json:"depth"`
	OutlineStyle  string   `json:"outline_style"`
	ContentGoal   string   `json:"content_goal"`
	SEOIntent     string   `json:"seo_intent"`
	SpecialFormat []string `json:"special_format"`
}

type ArticleBriefSuggestion struct {
	Title         string   `json:"title"`
	Topic         string   `json:"topic"`
	Category      string   `json:"category"`
	Language      string   `json:"language"`
	Instructions  string   `json:"instructions"`
	Tags          []string `json:"tags"`
	Reason        string   `json:"reason"`
	Audience      string   `json:"audience"`
	ReaderLevel   string   `json:"reader_level"`
	Mood          string   `json:"mood"`
	Tone          string   `json:"tone"`
	Depth         string   `json:"depth"`
	OutlineStyle  string   `json:"outline_style"`
	ContentGoal   string   `json:"content_goal"`
	SEOIntent     string   `json:"seo_intent"`
	SpecialFormat []string `json:"special_format"`
}

type ArticleReviewRevisionAction struct {
	Priority string `json:"priority"`
	Category string `json:"category"`
	Action   string `json:"action"`
	Reason   string `json:"reason"`
}

type ArticleReviewHistoryEntry struct {
	Round             int                           `json:"round"`
	Status            string                        `json:"status"`
	Scores            map[string]int                `json:"scores"`
	OverallScore      int                           `json:"overall_score"`
	BlockingReasons   []string                      `json:"blocking_reasons"`
	RevisionActions   []ArticleReviewRevisionAction `json:"revision_actions"`
	VerificationFlags []string                      `json:"verification_flags"`
}

type ArticleReviewScorecard struct {
	Status            string                        `json:"status"`
	OverallScore      int                           `json:"overall_score"`
	Scores            map[string]int                `json:"scores"`
	BlockingReasons   []string                      `json:"blocking_reasons"`
	RevisionActions   []ArticleReviewRevisionAction `json:"revision_actions"`
	VerificationFlags []string                      `json:"verification_flags"`
	History           []ArticleReviewHistoryEntry   `json:"history,omitempty"`
}

type ArticleBriefSuggestions struct {
	Suggestions []ArticleBriefSuggestion `json:"suggestions"`
}

type ArticleJob struct {
	JobID           string                  `json:"job_id"`
	Topic           string                  `json:"topic"`
	Category        string                  `json:"category"`
	Language        string                  `json:"language"`
	Instructions    string                  `json:"instructions"`
	Status          ArticleJobStatus        `json:"status"`
	CurrentStep     string                  `json:"current_step"`
	ProgressPct     int                     `json:"progress_pct"`
	Error           string                  `json:"error"`
	ArticleID       *uint                   `json:"article_id,omitempty"`
	ArticleSlug     string                  `json:"article_slug,omitempty"`
	SlugSuggestion  string                  `json:"slug_suggestion,omitempty"`
	BriefSummary    *ArticleBriefSummary    `json:"brief_summary,omitempty"`
	Review          *ArticleReviewScorecard `json:"review,omitempty"`
	CreatedByUserID *uint                   `json:"created_by_user_id,omitempty"`
	CreatedAt       time.Time               `json:"created_at"`
	UpdatedAt       time.Time               `json:"updated_at"`
	FinishedAt      *time.Time              `json:"finished_at,omitempty"`
}

type ArticleJobEvent struct {
	ID        uint64              `json:"id"`
	JobID     string              `json:"job_id,omitempty"`
	EventType ArticleJobEventType `json:"event_type"`
	Subject   string              `json:"subject"`
	Payload   json.RawMessage     `json:"payload_json"`
	Error     string              `json:"error"`
	CreatedAt time.Time           `json:"created_at"`
}

type CreateArticleJobInput struct {
	Topic        string
	Category     string
	Language     string
	Instructions string
	AuthorID     uint
}

type SuggestArticleBriefsInput struct {
	Topic    string
	Language string
	Limit    int
	AuthorID uint
}

type GenerateArticleCommand struct {
	SchemaVersion string `json:"schema_version"`
	JobID         string `json:"job_id"`
	Topic         string `json:"topic"`
	Category      string `json:"category"`
	Language      string `json:"language"`
	Instructions  string `json:"instructions"`
}

type CancelArticleCommand struct {
	SchemaVersion string    `json:"schema_version"`
	JobID         string    `json:"job_id"`
	Reason        string    `json:"reason"`
	Timestamp     time.Time `json:"ts"`
}

type SuggestArticleBriefsCommand struct {
	SchemaVersion string `json:"schema_version"`
	RequestID     string `json:"request_id,omitempty"`
	Topic         string `json:"topic"`
	Language      string `json:"language"`
	Limit         int    `json:"limit"`
}

type CancelArticleBriefSuggestionsCommand struct {
	SchemaVersion string    `json:"schema_version"`
	RequestID     string    `json:"request_id"`
	Reason        string    `json:"reason"`
	Timestamp     time.Time `json:"ts"`
}

type SuggestArticleBriefsResponse struct {
	SchemaVersion string                   `json:"schema_version"`
	Suggestions   []ArticleBriefSuggestion `json:"suggestions"`
	Error         string                   `json:"error,omitempty"`
}

type ArticleProgressEvent struct {
	SchemaVersion string    `json:"schema_version"`
	JobID         string    `json:"job_id"`
	Language      string    `json:"language"`
	Step          string    `json:"step"`
	Label         string    `json:"label"`
	Pct           int       `json:"pct"`
	Timestamp     time.Time `json:"ts"`
}

type ArticleDoneEvent struct {
	SchemaVersion  string                  `json:"schema_version"`
	JobID          string                  `json:"job_id"`
	Language       string                  `json:"language"`
	Status         string                  `json:"status"`
	Markdown       string                  `json:"markdown"`
	Title          string                  `json:"title"`
	Description    string                  `json:"description"`
	Keywords       []string                `json:"keywords"`
	Tags           []string                `json:"tags"`
	Date           string                  `json:"date"`
	SlugSuggestion string                  `json:"slug_suggestion"`
	BriefSummary   *ArticleBriefSummary    `json:"brief_summary,omitempty"`
	Review         *ArticleReviewScorecard `json:"review,omitempty"`
	OutputPath     string                  `json:"output_path"`
	Error          string                  `json:"error"`
	Timestamp      time.Time               `json:"ts"`
}
