package articlequeue

import (
	"context"
	"net/http"

	"personal-bloggx/internal/core/domain"
	"personal-bloggx/utils/errs"
)

type DisabledQueue struct{}

func NewDisabledQueue() *DisabledQueue {
	return &DisabledQueue{}
}

func (q *DisabledQueue) PublishGenerateArticle(context.Context, domain.GenerateArticleCommand) error {
	return errs.New(http.StatusServiceUnavailable, "article generator is disabled")
}
