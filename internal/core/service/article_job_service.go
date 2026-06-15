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
const articleJobCanceledError = "article generation canceled"
const articleSuggestionCanceledError = "article brief suggestion canceled"
const (
	defaultBriefSuggestionLimit   = 5
	minBriefSuggestionLimit       = 3
	maxBriefSuggestionLimit       = 5
	articleCancelPublishTimeout   = 2 * time.Second
	defaultBriefSuggestionTimeout = 45 * time.Second
	briefSuggestionCancelTimeout  = 2 * time.Second

	maxSuggestionTitleChars        = 120
	maxSuggestionTopicChars        = 200
	maxSuggestionCategoryChars     = 80
	maxSuggestionInstructionsChars = 2000
	maxSuggestionReasonChars       = 300
	maxSuggestionFieldChars        = 180
	maxSuggestionTags              = 6
	maxSuggestionSpecialFormats    = 4
)

var supportedArticleJobLanguages = map[string]struct{}{
	"en": {},
	"th": {},
}

type articleJobService struct {
	jobRepo      port.ArticleJobRepository
	articleRepo  port.ArticleRepository
	categoryRepo port.CategoryRepository
	queue        port.ArticleGenerationQueue

	mu          sync.Mutex
	subscribers map[string]map[chan *domain.ArticleJobEvent]struct{}

	jobLocksMu sync.Mutex
	jobLocks   map[string]*keyedJobLock

	briefSuggestionTimeout time.Duration
}

type keyedJobLock struct {
	mu   sync.Mutex
	refs int
}

func NewArticleJobService(
	jobRepo port.ArticleJobRepository,
	articleRepo port.ArticleRepository,
	categoryRepo port.CategoryRepository,
	queue port.ArticleGenerationQueue,
) port.ArticleJobService {
	return NewArticleJobServiceWithSuggestionTimeout(
		jobRepo,
		articleRepo,
		categoryRepo,
		queue,
		defaultBriefSuggestionTimeout,
	)
}

func NewArticleJobServiceWithSuggestionTimeout(
	jobRepo port.ArticleJobRepository,
	articleRepo port.ArticleRepository,
	categoryRepo port.CategoryRepository,
	queue port.ArticleGenerationQueue,
	briefSuggestionTimeout time.Duration,
) port.ArticleJobService {
	if briefSuggestionTimeout <= 0 {
		briefSuggestionTimeout = defaultBriefSuggestionTimeout
	}
	return &articleJobService{
		jobRepo:                jobRepo,
		articleRepo:            articleRepo,
		categoryRepo:           categoryRepo,
		queue:                  queue,
		subscribers:            make(map[string]map[chan *domain.ArticleJobEvent]struct{}),
		jobLocks:               make(map[string]*keyedJobLock),
		briefSuggestionTimeout: briefSuggestionTimeout,
	}
}

func (s *articleJobService) Create(ctx context.Context, input domain.CreateArticleJobInput) (*domain.ArticleJob, error) {
	topic := strings.TrimSpace(input.Topic)
	category := strings.TrimSpace(input.Category)
	language := strings.ToLower(strings.TrimSpace(input.Language))
	if topic == "" || category == "" || language == "" || input.AuthorID == 0 {
		return nil, domain.ErrInvalidInput
	}
	if _, ok := supportedArticleJobLanguages[language]; !ok {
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
		_ = s.jobRepo.MarkFailed(ctx, jobID, "failed to publish generate command", nil)
		return nil, fmt.Errorf("publish article generation command: %w", err)
	}
	return s.jobRepo.FindByID(ctx, jobID)
}

func (s *articleJobService) SuggestBriefs(ctx context.Context, input domain.SuggestArticleBriefsInput) (*domain.ArticleBriefSuggestions, error) {
	topic := strings.TrimSpace(input.Topic)
	language := strings.ToLower(strings.TrimSpace(input.Language))
	if topic == "" || language == "" || input.AuthorID == 0 {
		return nil, domain.ErrInvalidInput
	}
	if _, ok := supportedArticleJobLanguages[language]; !ok {
		return nil, domain.ErrInvalidInput
	}
	limit := clampBriefSuggestionLimit(input.Limit)
	requestID := uuid.NewString()
	command := domain.SuggestArticleBriefsCommand{
		SchemaVersion: domain.ArticleGeneratorSchemaVersion,
		RequestID:     requestID,
		Topic:         topic,
		Language:      language,
		Limit:         limit,
	}
	reqCtx, cancel := context.WithTimeout(ctx, s.briefSuggestionTimeout)
	defer cancel()
	response, err := s.queue.SuggestArticleBriefs(reqCtx, command)
	if err != nil {
		if reqCtx.Err() != nil {
			s.publishCancelSuggestion(command, reqCtx.Err())
		}
		return nil, err
	}
	suggestions, err := normalizeBriefSuggestions(response, language)
	if err != nil {
		return nil, err
	}
	return &domain.ArticleBriefSuggestions{Suggestions: suggestions}, nil
}

func (s *articleJobService) publishCancelSuggestion(command domain.SuggestArticleBriefsCommand, cause error) {
	if strings.TrimSpace(command.RequestID) == "" {
		return
	}
	reason := articleSuggestionCanceledError
	if errors.Is(cause, context.DeadlineExceeded) {
		reason = "article brief suggestion timed out"
	}
	ctx, cancel := context.WithTimeout(context.Background(), briefSuggestionCancelTimeout)
	defer cancel()
	_ = s.queue.PublishCancelArticleBriefSuggestions(ctx, domain.CancelArticleBriefSuggestionsCommand{
		SchemaVersion: domain.ArticleGeneratorSchemaVersion,
		RequestID:     command.RequestID,
		Reason:        reason,
		Timestamp:     time.Now().UTC(),
	})
}

func (s *articleJobService) Cancel(ctx context.Context, jobID string, callerID uint, callerRole domain.Role) (*domain.ArticleJob, error) {
	jobID = strings.TrimSpace(jobID)
	if jobID == "" || callerID == 0 {
		return nil, domain.ErrInvalidInput
	}
	unlock := s.lockJob(jobID)
	job, publishCancel, err := s.cancelLocked(ctx, jobID, callerID, callerRole)
	unlock()
	if err != nil {
		return nil, err
	}
	if publishCancel {
		s.publishCancelArticle(job.JobID)
	}
	return job, nil
}

func (s *articleJobService) cancelLocked(ctx context.Context, jobID string, callerID uint, callerRole domain.Role) (*domain.ArticleJob, bool, error) {
	job, err := s.Get(ctx, jobID, callerID, callerRole)
	if err != nil {
		return nil, false, err
	}
	if isTerminalArticleJobStatus(job.Status) {
		return job, false, nil
	}
	if err := s.jobRepo.MarkFailed(ctx, job.JobID, articleJobCanceledError, nil); err != nil {
		return nil, false, err
	}
	job, err = s.Get(ctx, job.JobID, callerID, callerRole)
	if err != nil {
		return nil, false, err
	}
	canceled := job.Status == domain.ArticleJobStatusFailed && job.Error == articleJobCanceledError
	if canceled {
		event, err := newArticleJobCancelEvent(job.JobID, time.Now().UTC())
		if err != nil {
			return nil, false, err
		}
		if err := s.jobRepo.InsertEvent(ctx, event); err != nil {
			return nil, false, err
		}
		s.notify(event)
	}
	return job, canceled, nil
}

func (s *articleJobService) publishCancelArticle(jobID string) {
	cancelCtx, cancel := context.WithTimeout(context.Background(), articleCancelPublishTimeout)
	defer cancel()
	_ = s.queue.PublishCancelArticle(cancelCtx, domain.CancelArticleCommand{
		SchemaVersion: domain.ArticleGeneratorSchemaVersion,
		JobID:         jobID,
		Reason:        articleJobCanceledError,
		Timestamp:     time.Now().UTC(),
	})
}

func (s *articleJobService) List(ctx context.Context, page, limit int, status, search string, callerID uint, callerRole domain.Role) ([]*domain.ArticleJob, int, error) {
	if limit < 1 {
		limit = defaultArticleJobLimit
	}
	var authorID *uint
	if callerRole != domain.RoleAdmin {
		authorID = &callerID
	}
	return s.jobRepo.List(ctx, page, limit, strings.TrimSpace(status), strings.TrimSpace(search), authorID)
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
	unlock := s.lockJob(event.JobID)
	defer unlock()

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
			_ = s.jobRepo.MarkFailed(ctx, event.JobID, "failed to save generated article", event.Review)
			return err
		}
		slugSuggestion := strings.TrimSpace(event.SlugSuggestion)
		if err := s.jobRepo.MarkCompleted(ctx, event.JobID, articleID, articleSlug, slugSuggestion, event.BriefSummary, event.Review); err != nil {
			if errors.Is(err, domain.ErrConflict) {
				_ = s.articleRepo.Delete(ctx, articleSlug)
				s.notify(timelineEvent)
				return nil
			}
			return err
		}
	case "failed":
		if err := s.jobRepo.MarkFailed(ctx, event.JobID, firstNonEmpty(event.Error, "article generation failed"), event.Review); err != nil {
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

func newArticleJobCancelEvent(jobID string, ts time.Time) (*domain.ArticleJobEvent, error) {
	payload, err := json.Marshal(struct {
		SchemaVersion string    `json:"schema_version"`
		JobID         string    `json:"job_id"`
		Status        string    `json:"status"`
		Error         string    `json:"error"`
		Timestamp     time.Time `json:"ts"`
	}{
		SchemaVersion: domain.ArticleGeneratorSchemaVersion,
		JobID:         jobID,
		Status:        "failed",
		Error:         articleJobCanceledError,
		Timestamp:     ts,
	})
	if err != nil {
		return nil, err
	}
	return &domain.ArticleJobEvent{
		JobID:     jobID,
		EventType: domain.ArticleJobEventTypeDone,
		Subject:   "article.cancel." + jobID,
		Payload:   payload,
		Error:     articleJobCanceledError,
	}, nil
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

func (s *articleJobService) lockJob(jobID string) func() {
	s.jobLocksMu.Lock()
	lock := s.jobLocks[jobID]
	if lock == nil {
		lock = &keyedJobLock{}
		s.jobLocks[jobID] = lock
	}
	lock.refs++
	s.jobLocksMu.Unlock()

	lock.mu.Lock()
	return func() {
		lock.mu.Unlock()
		s.jobLocksMu.Lock()
		lock.refs--
		if lock.refs == 0 && s.jobLocks[jobID] == lock {
			delete(s.jobLocks, jobID)
		}
		s.jobLocksMu.Unlock()
	}
}

func isTerminalArticleJobStatus(status domain.ArticleJobStatus) bool {
	return status == domain.ArticleJobStatusCompleted || status == domain.ArticleJobStatusFailed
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

func clampBriefSuggestionLimit(limit int) int {
	if limit == 0 {
		return defaultBriefSuggestionLimit
	}
	if limit < minBriefSuggestionLimit {
		return minBriefSuggestionLimit
	}
	if limit > maxBriefSuggestionLimit {
		return maxBriefSuggestionLimit
	}
	return limit
}

func normalizeBriefSuggestions(response *domain.SuggestArticleBriefsResponse, expectedLanguage string) ([]domain.ArticleBriefSuggestion, error) {
	if response == nil {
		return nil, fmt.Errorf("%w: missing suggestion response", domain.ErrUpstream)
	}
	if response.SchemaVersion != domain.ArticleGeneratorSchemaVersion {
		return nil, fmt.Errorf("%w: unsupported suggestion schema_version", domain.ErrUpstream)
	}
	if strings.TrimSpace(response.Error) != "" {
		return nil, fmt.Errorf("%w: %s", domain.ErrUpstream, strings.TrimSpace(response.Error))
	}
	limit := len(response.Suggestions)
	if limit > maxBriefSuggestionLimit {
		limit = maxBriefSuggestionLimit
	}
	out := make([]domain.ArticleBriefSuggestion, 0, limit)
	for _, suggestion := range response.Suggestions[:limit] {
		normalized, ok := normalizeBriefSuggestion(suggestion, expectedLanguage)
		if !ok {
			continue
		}
		out = append(out, normalized)
	}
	if len(out) < minBriefSuggestionLimit {
		return nil, fmt.Errorf("%w: article suggest response did not include enough valid options", domain.ErrUpstream)
	}
	return out, nil
}

func normalizeBriefSuggestion(suggestion domain.ArticleBriefSuggestion, expectedLanguage string) (domain.ArticleBriefSuggestion, bool) {
	topic := trimMax(suggestion.Topic, maxSuggestionTopicChars)
	category := trimMax(suggestion.Category, maxSuggestionCategoryChars)
	language := strings.ToLower(trimMax(suggestion.Language, maxSuggestionFieldChars))
	instructions := trimMax(suggestion.Instructions, maxSuggestionInstructionsChars)
	if topic == "" || category == "" || language == "" || instructions == "" {
		return domain.ArticleBriefSuggestion{}, false
	}
	if language != expectedLanguage {
		return domain.ArticleBriefSuggestion{}, false
	}
	title := trimMax(suggestion.Title, maxSuggestionTitleChars)
	if title == "" {
		title = topic
	}
	return domain.ArticleBriefSuggestion{
		Title:         title,
		Topic:         topic,
		Category:      category,
		Language:      language,
		Instructions:  instructions,
		Tags:          uniqueLimitedStrings(suggestion.Tags, maxSuggestionTags),
		Reason:        trimMax(suggestion.Reason, maxSuggestionReasonChars),
		Audience:      trimMax(suggestion.Audience, maxSuggestionFieldChars),
		ReaderLevel:   trimMax(suggestion.ReaderLevel, maxSuggestionFieldChars),
		Mood:          trimMax(suggestion.Mood, maxSuggestionFieldChars),
		Tone:          trimMax(suggestion.Tone, maxSuggestionFieldChars),
		Depth:         trimMax(suggestion.Depth, maxSuggestionFieldChars),
		OutlineStyle:  trimMax(suggestion.OutlineStyle, maxSuggestionFieldChars),
		ContentGoal:   trimMax(suggestion.ContentGoal, maxSuggestionFieldChars),
		SEOIntent:     trimMax(suggestion.SEOIntent, maxSuggestionFieldChars),
		SpecialFormat: uniqueLimitedStrings(suggestion.SpecialFormat, maxSuggestionSpecialFormats),
	}, true
}

func trimMax(value string, limit int) string {
	text := strings.TrimSpace(value)
	if limit <= 0 {
		return text
	}
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit])
}

func uniqueLimitedStrings(values []string, limit int) []string {
	if limit <= 0 {
		return nil
	}
	seen := map[string]struct{}{}
	out := make([]string, 0, min(len(values), limit))
	for _, value := range values {
		text := strings.TrimSpace(value)
		if text == "" {
			continue
		}
		key := strings.ToLower(text)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, text)
		if len(out) == limit {
			return out
		}
	}
	return out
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
