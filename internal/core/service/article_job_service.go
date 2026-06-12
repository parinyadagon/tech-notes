package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/google/uuid"

	"tech-notes/internal/core/domain"
	"tech-notes/internal/core/port"
)

const defaultArticleJobLimit = 20
const staleArticleJobError = "article generation timed out"

type articleJobService struct {
	jobRepo      port.ArticleJobRepository
	articleRepo  port.ArticleRepository
	categoryRepo port.CategoryRepository
	queue        port.ArticleGenerationQueue

	mu          sync.Mutex
	subscribers map[string]map[chan *domain.ArticleJobEvent]struct{}
}

func NewArticleJobService(
	jobRepo port.ArticleJobRepository,
	articleRepo port.ArticleRepository,
	categoryRepo port.CategoryRepository,
	queue port.ArticleGenerationQueue,
) port.ArticleJobService {
	return &articleJobService{
		jobRepo:      jobRepo,
		articleRepo:  articleRepo,
		categoryRepo: categoryRepo,
		queue:        queue,
		subscribers:  make(map[string]map[chan *domain.ArticleJobEvent]struct{}),
	}
}

func (s *articleJobService) Create(ctx context.Context, input domain.CreateArticleJobInput) (*domain.ArticleJob, error) {
	topic := strings.TrimSpace(input.Topic)
	category := strings.TrimSpace(input.Category)
	language := strings.TrimSpace(input.Language)
	if topic == "" || category == "" || language == "" || input.AuthorID == 0 {
		return nil, domain.ErrInvalidInput
	}
	jobID := uuid.NewString()
	job := &domain.ArticleJob{
		JobID:           jobID,
		Topic:           topic,
		Category:        category,
		Language:        language,
		Instructions:    strings.TrimSpace(input.Instructions),
		Status:          domain.ArticleJobStatusPending,
		CreatedByUserID: &input.AuthorID,
	}
	if err := s.jobRepo.Create(ctx, job); err != nil {
		return nil, err
	}
	command := domain.GenerateArticleCommand{
		SchemaVersion: domain.ArticleGeneratorSchemaVersion,
		JobID:         jobID,
		Topic:         job.Topic,
		Category:      job.Category,
		Language:      job.Language,
		Instructions:  job.Instructions,
	}
	if err := s.queue.PublishGenerateArticle(ctx, command); err != nil {
		_ = s.jobRepo.MarkFailed(ctx, jobID, "failed to publish generate command")
		return nil, fmt.Errorf("publish article generation command: %w", err)
	}
	return s.jobRepo.FindByID(ctx, jobID)
}

func (s *articleJobService) List(ctx context.Context, page, limit int, status string, callerID uint, callerRole domain.Role) ([]*domain.ArticleJob, int, error) {
	if limit < 1 {
		limit = defaultArticleJobLimit
	}
	var authorID *uint
	if callerRole != domain.RoleAdmin {
		authorID = &callerID
	}
	return s.jobRepo.List(ctx, page, limit, strings.TrimSpace(status), authorID)
}

func (s *articleJobService) Get(ctx context.Context, jobID string, callerID uint, callerRole domain.Role) (*domain.ArticleJob, error) {
	if callerRole == domain.RoleAdmin {
		return s.jobRepo.FindByID(ctx, jobID)
	}
	return s.jobRepo.FindByIDForAuthor(ctx, jobID, callerID)
}

func (s *articleJobService) GetByArticleSlug(ctx context.Context, articleSlug string, callerID uint, callerRole domain.Role) (*domain.ArticleJob, error) {
	var authorID *uint
	if callerRole != domain.RoleAdmin {
		authorID = &callerID
	}
	return s.jobRepo.FindByArticleSlug(ctx, strings.TrimSpace(articleSlug), authorID)
}

func (s *articleJobService) ListEvents(ctx context.Context, jobID string, callerID uint, callerRole domain.Role) ([]*domain.ArticleJobEvent, error) {
	if _, err := s.Get(ctx, jobID, callerID, callerRole); err != nil {
		return nil, err
	}
	return s.jobRepo.ListEvents(ctx, jobID)
}

func (s *articleJobService) Subscribe(jobID string) (<-chan *domain.ArticleJobEvent, func()) {
	ch := make(chan *domain.ArticleJobEvent, 16)
	s.mu.Lock()
	if s.subscribers[jobID] == nil {
		s.subscribers[jobID] = make(map[chan *domain.ArticleJobEvent]struct{})
	}
	s.subscribers[jobID][ch] = struct{}{}
	s.mu.Unlock()
	cancel := func() {
		s.mu.Lock()
		if subscribers := s.subscribers[jobID]; subscribers != nil {
			delete(subscribers, ch)
			if len(subscribers) == 0 {
				delete(s.subscribers, jobID)
			}
		}
		s.mu.Unlock()
		close(ch)
	}
	return ch, cancel
}

func (s *articleJobService) HandleProgress(ctx context.Context, subject string, payload json.RawMessage, event domain.ArticleProgressEvent) error {
	if err := validateProgress(event); err != nil {
		return s.RecordInvalidEvent(ctx, subject, payload, event.JobID, err.Error())
	}
	timelineEvent := &domain.ArticleJobEvent{
		JobID:     event.JobID,
		EventType: domain.ArticleJobEventTypeProgress,
		Subject:   subject,
		Payload:   cloneRaw(payload),
	}
	if err := s.jobRepo.InsertEvent(ctx, timelineEvent); err != nil {
		return err
	}
	if err := s.jobRepo.UpdateProgress(ctx, event.JobID, firstNonEmpty(event.Label, event.Step), clampPct(event.Pct)); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return s.RecordInvalidEvent(ctx, subject, payload, event.JobID, "job_id was not found")
		}
		return err
	}
	s.notify(timelineEvent)
	return nil
}

func (s *articleJobService) HandleDone(ctx context.Context, subject string, payload json.RawMessage, event domain.ArticleDoneEvent) error {
	if err := validateDone(event); err != nil {
		return s.RecordInvalidEvent(ctx, subject, payload, event.JobID, err.Error())
	}
	timelineEvent := &domain.ArticleJobEvent{
		JobID:     event.JobID,
		EventType: domain.ArticleJobEventTypeDone,
		Subject:   subject,
		Payload:   cloneRaw(payload),
	}
	if err := s.jobRepo.InsertEvent(ctx, timelineEvent); err != nil {
		return err
	}
	terminal, err := s.jobRepo.IsTerminal(ctx, event.JobID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return s.RecordInvalidEvent(ctx, subject, payload, event.JobID, "job_id was not found")
		}
		return err
	}
	if terminal {
		s.notify(timelineEvent)
		return nil
	}
	switch event.Status {
	case "completed":
		articleID, articleSlug, err := s.saveGeneratedArticle(ctx, event)
		if err != nil {
			_ = s.jobRepo.MarkFailed(ctx, event.JobID, "failed to save generated article")
			return err
		}
		slugSuggestion := strings.TrimSpace(event.SlugSuggestion)
		if err := s.jobRepo.MarkCompleted(ctx, event.JobID, articleID, articleSlug, slugSuggestion, event.BriefSummary); err != nil {
			return err
		}
	case "failed":
		if err := s.jobRepo.MarkFailed(ctx, event.JobID, firstNonEmpty(event.Error, "article generation failed")); err != nil {
			return err
		}
	default:
		return s.RecordInvalidEvent(ctx, subject, payload, event.JobID, "status must be completed or failed")
	}
	s.notify(timelineEvent)
	return nil
}

func (s *articleJobService) RecordInvalidEvent(ctx context.Context, subject string, payload json.RawMessage, jobID, reason string) error {
	event := &domain.ArticleJobEvent{
		JobID:     strings.TrimSpace(jobID),
		EventType: domain.ArticleJobEventTypeInvalid,
		Subject:   subject,
		Payload:   cloneRaw(payload),
		Error:     reason,
	}
	if len(event.Payload) == 0 {
		event.Payload = json.RawMessage(`{}`)
	}
	if err := s.jobRepo.InsertEvent(ctx, event); err != nil {
		return err
	}
	s.notify(event)
	return nil
}

func (s *articleJobService) SweepStaleJobs(ctx context.Context, now time.Time, staleAfter time.Duration) (int, error) {
	if staleAfter <= 0 {
		return 0, nil
	}
	events, err := s.jobRepo.MarkStale(ctx, now.Add(-staleAfter), staleArticleJobError, now)
	if err != nil {
		return 0, err
	}
	for _, event := range events {
		s.notify(event)
	}
	return len(events), nil
}

func (s *articleJobService) saveGeneratedArticle(ctx context.Context, event domain.ArticleDoneEvent) (uint, string, error) {
	job, err := s.jobRepo.FindByID(ctx, event.JobID)
	if err != nil {
		return 0, "", err
	}
	date := strings.TrimSpace(event.Date)
	if date == "" {
		date = time.Now().UTC().Format("2006-01-02")
	}
	authorID := uint(0)
	if job.CreatedByUserID != nil {
		authorID = *job.CreatedByUserID
	}
	if authorID == 0 {
		return 0, "", domain.ErrInvalidInput
	}
	title := firstNonEmpty(strings.TrimSpace(event.Title), job.Topic)
	slugBase := generatedArticleSlugBase(event.SlugSuggestion, title, event.JobID)
	article := &domain.Article{
		Title:       title,
		Slug:        slugBase,
		Description: strings.TrimSpace(event.Description),
		SeoKeywords: nonNilStrings(uniqueNames(event.Keywords)),
		Content:     event.Markdown,
		ReadingTime: readingTime(event.Markdown),
		AuthorID:    &authorID,
		Status:      domain.ArticleStatusDraft,
	}
	parsedDate, err := time.Parse("2006-01-02", date)
	if err != nil {
		parsedDate = time.Now().UTC()
	}
	article.Date = parsedDate
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			article.Slug = fmt.Sprintf("%s-%d", slugBase, attempt+1)
		}
		err = s.articleRepo.Create(ctx, article)
		if errors.Is(err, domain.ErrConflict) {
			continue
		}
		break
	}
	if err != nil {
		return 0, "", err
	}
	tags, err := s.resolveGeneratedTags(ctx, job.Category, event.Tags)
	if err != nil {
		return 0, "", err
	}
	if len(tags) > 0 {
		if err := s.categoryRepo.SyncArticleTags(ctx, article.ID, tags); err != nil {
			return 0, "", err
		}
	}
	return article.ID, article.Slug, nil
}

func (s *articleJobService) resolveGeneratedTags(ctx context.Context, category string, tags []string) ([]*domain.Tag, error) {
	names := uniqueNames(append(append([]string{}, tags...), category))
	resolved := make([]*domain.Tag, 0, len(names))
	for _, name := range names {
		tag, err := s.categoryRepo.FindOrCreate(ctx, name)
		if err != nil {
			return nil, err
		}
		resolved = append(resolved, tag)
	}
	return resolved, nil
}

func (s *articleJobService) notify(event *domain.ArticleJobEvent) {
	if event.JobID == "" {
		return
	}
	s.mu.Lock()
	subscribers := make([]chan *domain.ArticleJobEvent, 0, len(s.subscribers[event.JobID]))
	for ch := range s.subscribers[event.JobID] {
		subscribers = append(subscribers, ch)
	}
	s.mu.Unlock()
	for _, ch := range subscribers {
		select {
		case ch <- event:
		default:
		}
	}
}

func validateProgress(event domain.ArticleProgressEvent) error {
	if event.SchemaVersion != domain.ArticleGeneratorSchemaVersion {
		return fmt.Errorf("unsupported schema_version %q", event.SchemaVersion)
	}
	if strings.TrimSpace(event.JobID) == "" || strings.TrimSpace(event.Step) == "" {
		return fmt.Errorf("job_id and step are required")
	}
	return nil
}

func validateDone(event domain.ArticleDoneEvent) error {
	if event.SchemaVersion != domain.ArticleGeneratorSchemaVersion {
		return fmt.Errorf("unsupported schema_version %q", event.SchemaVersion)
	}
	if strings.TrimSpace(event.JobID) == "" || strings.TrimSpace(event.Status) == "" {
		return fmt.Errorf("job_id and status are required")
	}
	if event.Status == "completed" && strings.TrimSpace(event.Markdown) == "" {
		return fmt.Errorf("markdown is required for completed status")
	}
	return nil
}

func cloneRaw(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return nil
	}
	return append(json.RawMessage(nil), raw...)
}

func clampPct(pct int) int {
	if pct < 0 {
		return 0
	}
	if pct > 100 {
		return 100
	}
	return pct
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func uniqueNames(values []string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, value := range values {
		name := strings.TrimSpace(value)
		if name == "" {
			continue
		}
		key := strings.ToLower(name)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, name)
	}
	return out
}

var slugUnsafe = regexp.MustCompile(`[^a-z0-9]+`)

func generatedArticleSlugBase(slugSuggestion, title, jobID string) string {
	if slug := slugBase(slugSuggestion); slug != "" {
		return slug
	}
	return uniqueSlugBase(title, jobID)
}

func uniqueSlugBase(title, jobID string) string {
	slug := slugBase(title)
	if slug == "" {
		slug = "generated-article"
	}
	suffix := strings.ReplaceAll(jobID, "-", "")
	if len(suffix) > 8 {
		suffix = suffix[:8]
	}
	return slug + "-" + suffix
}

func slugBase(value string) string {
	slug := strings.ToLower(strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return '-'
	}, value))
	return strings.Trim(slugUnsafe.ReplaceAllString(slug, "-"), "-")
}

func readingTime(markdown string) string {
	words := len(strings.Fields(markdown))
	minutes := words / 200
	if words%200 != 0 {
		minutes++
	}
	if minutes < 1 {
		minutes = 1
	}
	return fmt.Sprintf("%d min read", minutes)
}
