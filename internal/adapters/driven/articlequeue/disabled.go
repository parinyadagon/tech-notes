package articlequeue

import (
	"context"
	"net/http"

	"tech-notes/internal/core/domain"
	"tech-notes/utils/errs"
)

type DisabledQueue struct{}

func NewDisabledQueue() *DisabledQueue {
	return &DisabledQueue{}
}

func (q *DisabledQueue) PublishGenerateArticle(context.Context, domain.GenerateArticleCommand) error {
	return errs.New(http.StatusServiceUnavailable, "article generator is disabled")
}
