package service

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"tech-notes/internal/core/domain"
	"tech-notes/internal/core/port"
	"tech-notes/utils/errs"
)

type disabledArticleJobService struct{}

func NewDisabledArticleJobService() port.ArticleJobService {
	return &disabledArticleJobService{}
}

func (s *disabledArticleJobService) Create(context.Context, domain.CreateArticleJobInput) (*domain.ArticleJob, error) {
	return nil, generatorDisabledError()
}

func (s *disabledArticleJobService) SuggestBriefs(context.Context, domain.SuggestArticleBriefsInput) (*domain.ArticleBriefSuggestions, error) {
	return nil, generatorDisabledError()
}

func (s *disabledArticleJobService) Cancel(context.Context, string, uint, domain.Role) (*domain.ArticleJob, error) {
	return nil, generatorDisabledError()
}

func (s *disabledArticleJobService) List(context.Context, int, int, string, string, uint, domain.Role) ([]*domain.ArticleJob, int, error) {
	return nil, 0, generatorDisabledError()
}

func (s *disabledArticleJobService) Get(context.Context, string, uint, domain.Role) (*domain.ArticleJob, error) {
	return nil, generatorDisabledError()
}

func (s *disabledArticleJobService) GetByArticleSlug(context.Context, string, uint, domain.Role) (*domain.ArticleJob, error) {
	return nil, generatorDisabledError()
}

func (s *disabledArticleJobService) ListEvents(context.Context, string, uint, domain.Role) ([]*domain.ArticleJobEvent, error) {
	return nil, generatorDisabledError()
}

func (s *disabledArticleJobService) Subscribe(string) (<-chan *domain.ArticleJobEvent, func()) {
	ch := make(chan *domain.ArticleJobEvent)
	close(ch)
	return ch, func() {}
}

func (s *disabledArticleJobService) HandleProgress(context.Context, string, json.RawMessage, domain.ArticleProgressEvent) error {
	return generatorDisabledError()
}

func (s *disabledArticleJobService) HandleDone(context.Context, string, json.RawMessage, domain.ArticleDoneEvent) error {
	return generatorDisabledError()
}

func (s *disabledArticleJobService) RecordInvalidEvent(context.Context, string, json.RawMessage, string, string) error {
	return generatorDisabledError()
}

func (s *disabledArticleJobService) SweepStaleJobs(context.Context, time.Time, time.Duration) (int, error) {
	return 0, nil
}

func generatorDisabledError() error {
	return errs.New(http.StatusServiceUnavailable, "article generator is disabled")
}
