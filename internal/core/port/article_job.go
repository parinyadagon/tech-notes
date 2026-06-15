package port

import (
	"context"
	"encoding/json"
	"time"

	"tech-notes/internal/core/domain"
)

type ArticleGenerationQueue interface {
	PublishGenerateArticle(ctx context.Context, command domain.GenerateArticleCommand) error
	PublishCancelArticle(ctx context.Context, command domain.CancelArticleCommand) error
	SuggestArticleBriefs(ctx context.Context, command domain.SuggestArticleBriefsCommand) (*domain.SuggestArticleBriefsResponse, error)
	PublishCancelArticleBriefSuggestions(ctx context.Context, command domain.CancelArticleBriefSuggestionsCommand) error
}

type ArticleJobService interface {
	Create(ctx context.Context, input domain.CreateArticleJobInput) (*domain.ArticleJob, error)
	SuggestBriefs(ctx context.Context, input domain.SuggestArticleBriefsInput) (*domain.ArticleBriefSuggestions, error)
	Cancel(ctx context.Context, jobID string, callerID uint, callerRole domain.Role) (*domain.ArticleJob, error)
	List(ctx context.Context, page, limit int, status, search string, callerID uint, callerRole domain.Role) ([]*domain.ArticleJob, int, error)
	Get(ctx context.Context, jobID string, callerID uint, callerRole domain.Role) (*domain.ArticleJob, error)
	GetByArticleSlug(ctx context.Context, articleSlug string, callerID uint, callerRole domain.Role) (*domain.ArticleJob, error)
	ListEvents(ctx context.Context, jobID string, callerID uint, callerRole domain.Role) ([]*domain.ArticleJobEvent, error)
	Subscribe(jobID string) (<-chan *domain.ArticleJobEvent, func())
	HandleProgress(ctx context.Context, subject string, payload json.RawMessage, event domain.ArticleProgressEvent) error
	HandleDone(ctx context.Context, subject string, payload json.RawMessage, event domain.ArticleDoneEvent) error
	RecordInvalidEvent(ctx context.Context, subject string, payload json.RawMessage, jobID, reason string) error
	SweepStaleJobs(ctx context.Context, now time.Time, staleAfter time.Duration) (int, error)
}

type ArticleJobRepository interface {
	Create(ctx context.Context, job *domain.ArticleJob) error
	List(ctx context.Context, page, limit int, status, search string, authorID *uint) ([]*domain.ArticleJob, int, error)
	FindByID(ctx context.Context, jobID string) (*domain.ArticleJob, error)
	FindByIDForAuthor(ctx context.Context, jobID string, authorID uint) (*domain.ArticleJob, error)
	FindByArticleSlug(ctx context.Context, articleSlug string, authorID *uint) (*domain.ArticleJob, error)
	InsertEvent(ctx context.Context, event *domain.ArticleJobEvent) error
	ListEvents(ctx context.Context, jobID string) ([]*domain.ArticleJobEvent, error)
	UpdateProgress(ctx context.Context, jobID, currentStep string, pct int) error
	MarkCompleted(ctx context.Context, jobID string, articleID uint, articleSlug string, slugSuggestion string, briefSummary *domain.ArticleBriefSummary, review *domain.ArticleReviewScorecard) error
	MarkFailed(ctx context.Context, jobID, errorMessage string, review *domain.ArticleReviewScorecard) error
	IsTerminal(ctx context.Context, jobID string) (bool, error)
	MarkStale(ctx context.Context, cutoff time.Time, errorMessage string, now time.Time) ([]*domain.ArticleJobEvent, error)
}
