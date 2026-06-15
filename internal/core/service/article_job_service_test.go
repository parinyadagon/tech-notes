package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"tech-notes/internal/core/domain"
	"tech-notes/internal/core/port"
)

type fakeArticleJobRepo struct {
	jobs            map[string]*domain.ArticleJob
	events          []*domain.ArticleJobEvent
	onMarkCompleted func()
	onMarkFailed    func()
}

func newFakeArticleJobRepo() *fakeArticleJobRepo {
	return &fakeArticleJobRepo{jobs: map[string]*domain.ArticleJob{}}
}

func (r *fakeArticleJobRepo) Create(_ context.Context, job *domain.ArticleJob) error {
	copy := *job
	r.jobs[job.JobID] = &copy
	return nil
}

func (r *fakeArticleJobRepo) List(context.Context, int, int, string, string, *uint) ([]*domain.ArticleJob, int, error) {
	return nil, 0, nil
}

func (r *fakeArticleJobRepo) FindByID(_ context.Context, jobID string) (*domain.ArticleJob, error) {
	job := r.jobs[jobID]
	if job == nil {
		return nil, domain.ErrNotFound
	}
	copy := *job
	return &copy, nil
}

func (r *fakeArticleJobRepo) FindByIDForAuthor(ctx context.Context, jobID string, authorID uint) (*domain.ArticleJob, error) {
	job, err := r.FindByID(ctx, jobID)
	if err != nil {
		return nil, err
	}
	if job.CreatedByUserID == nil || *job.CreatedByUserID != authorID {
		return nil, domain.ErrNotFound
	}
	return job, nil
}

func (r *fakeArticleJobRepo) FindByArticleSlug(_ context.Context, articleSlug string, authorID *uint) (*domain.ArticleJob, error) {
	for _, job := range r.jobs {
		if job.ArticleSlug != articleSlug {
			continue
		}
		if authorID != nil && (job.CreatedByUserID == nil || *job.CreatedByUserID != *authorID) {
			continue
		}
		copy := *job
		return &copy, nil
	}
	return nil, domain.ErrNotFound
}

func (r *fakeArticleJobRepo) InsertEvent(_ context.Context, event *domain.ArticleJobEvent) error {
	event.ID = uint64(len(r.events) + 1)
	event.CreatedAt = time.Now().UTC()
	r.events = append(r.events, event)
	return nil
}

func (r *fakeArticleJobRepo) ListEvents(context.Context, string) ([]*domain.ArticleJobEvent, error) {
	return r.events, nil
}

func (r *fakeArticleJobRepo) UpdateProgress(_ context.Context, jobID, currentStep string, pct int) error {
	job := r.jobs[jobID]
	if job == nil {
		return domain.ErrNotFound
	}
	if job.Status == domain.ArticleJobStatusCompleted || job.Status == domain.ArticleJobStatusFailed {
		return nil
	}
	job.Status = domain.ArticleJobStatusRunning
	job.CurrentStep = currentStep
	job.ProgressPct = pct
	return nil
}

func (r *fakeArticleJobRepo) MarkCompleted(_ context.Context, jobID string, articleID uint, articleSlug string, slugSuggestion string, briefSummary *domain.ArticleBriefSummary, review *domain.ArticleReviewScorecard) error {
	job := r.jobs[jobID]
	if job == nil {
		return domain.ErrNotFound
	}
	if r.onMarkCompleted != nil {
		r.onMarkCompleted()
	}
	if job.Status == domain.ArticleJobStatusCompleted || job.Status == domain.ArticleJobStatusFailed {
		return domain.ErrConflict
	}
	job.Status = domain.ArticleJobStatusCompleted
	job.ProgressPct = 100
	job.ArticleID = &articleID
	job.ArticleSlug = articleSlug
	job.SlugSuggestion = slugSuggestion
	if briefSummary != nil {
		summary := *briefSummary
		job.BriefSummary = &summary
	}
	if review != nil {
		scorecard := *review
		job.Review = &scorecard
	}
	return nil
}

func (r *fakeArticleJobRepo) MarkFailed(_ context.Context, jobID, errorMessage string, review *domain.ArticleReviewScorecard) error {
	job := r.jobs[jobID]
	if job == nil {
		return domain.ErrNotFound
	}
	if r.onMarkFailed != nil {
		r.onMarkFailed()
	}
	if job.Status == domain.ArticleJobStatusCompleted || job.Status == domain.ArticleJobStatusFailed {
		return nil
	}
	job.Status = domain.ArticleJobStatusFailed
	job.Error = errorMessage
	if review != nil {
		scorecard := *review
		job.Review = &scorecard
	}
	return nil
}

func (r *fakeArticleJobRepo) IsTerminal(_ context.Context, jobID string) (bool, error) {
	job := r.jobs[jobID]
	if job == nil {
		return false, domain.ErrNotFound
	}
	return job.Status == domain.ArticleJobStatusCompleted || job.Status == domain.ArticleJobStatusFailed, nil
}

func (r *fakeArticleJobRepo) MarkStale(_ context.Context, cutoff time.Time, errorMessage string, now time.Time) ([]*domain.ArticleJobEvent, error) {
	var events []*domain.ArticleJobEvent
	for _, job := range r.jobs {
		if job.UpdatedAt.IsZero() || !job.UpdatedAt.Before(cutoff) {
			continue
		}
		if job.Status != domain.ArticleJobStatusPending && job.Status != domain.ArticleJobStatusRunning {
			continue
		}
		job.Status = domain.ArticleJobStatusFailed
		job.Error = errorMessage
		job.FinishedAt = &now
		event := &domain.ArticleJobEvent{
			ID:        uint64(len(r.events) + len(events) + 1),
			JobID:     job.JobID,
			EventType: domain.ArticleJobEventTypeInvalid,
			Subject:   "article.timeout",
			Error:     errorMessage,
			CreatedAt: now,
		}
		events = append(events, event)
	}
	r.events = append(r.events, events...)
	return events, nil
}

type fakeArticleQueue struct {
	command              domain.GenerateArticleCommand
	cancelCommand        domain.CancelArticleCommand
	suggestCommand       domain.SuggestArticleBriefsCommand
	suggestCancelCommand domain.CancelArticleBriefSuggestionsCommand
	suggestResponse      *domain.SuggestArticleBriefsResponse
	err                  error
	cancelErr            error
	suggestCancelErr     error
	suggestErr           error
	waitForSuggestCancel bool
	onCancelPublish      func()
	suggestDeadline      time.Time
	suggestHasDeadline   bool
}

func (q *fakeArticleQueue) PublishGenerateArticle(_ context.Context, command domain.GenerateArticleCommand) error {
	q.command = command
	return q.err
}

func (q *fakeArticleQueue) PublishCancelArticle(_ context.Context, command domain.CancelArticleCommand) error {
	q.cancelCommand = command
	if q.onCancelPublish != nil {
		q.onCancelPublish()
	}
	return q.cancelErr
}

func (q *fakeArticleQueue) SuggestArticleBriefs(ctx context.Context, command domain.SuggestArticleBriefsCommand) (*domain.SuggestArticleBriefsResponse, error) {
	q.suggestCommand = command
	q.suggestDeadline, q.suggestHasDeadline = ctx.Deadline()
	if q.waitForSuggestCancel {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return q.suggestResponse, q.suggestErr
}

func (q *fakeArticleQueue) PublishCancelArticleBriefSuggestions(_ context.Context, command domain.CancelArticleBriefSuggestionsCommand) error {
	q.suggestCancelCommand = command
	return q.suggestCancelErr
}

type fakeArticleRepo struct {
	created  []*domain.Article
	deleted  []string
	onCreate func()
}

func (r *fakeArticleRepo) List(context.Context, int, int, string, string, string) ([]*domain.Article, int, error) {
	return nil, 0, nil
}
func (r *fakeArticleRepo) ListByAuthor(context.Context, int, int, string, string, string, uint) ([]*domain.Article, int, error) {
	return nil, 0, nil
}
func (r *fakeArticleRepo) FindBySlug(context.Context, string) (*domain.Article, error) {
	return nil, nil
}
func (r *fakeArticleRepo) FindBySlugForAuthor(context.Context, string, uint) (*domain.Article, error) {
	return nil, nil
}
func (r *fakeArticleRepo) FindPublishedBySlug(context.Context, string) (*domain.Article, error) {
	return nil, nil
}
func (r *fakeArticleRepo) Create(_ context.Context, article *domain.Article) error {
	if r.onCreate != nil {
		r.onCreate()
	}
	article.ID = uint(len(r.created) + 1)
	r.created = append(r.created, article)
	return nil
}
func (r *fakeArticleRepo) Update(context.Context, *domain.Article) error { return nil }
func (r *fakeArticleRepo) Delete(_ context.Context, slug string) error {
	r.deleted = append(r.deleted, slug)
	return nil
}
func (r *fakeArticleRepo) RecordView(context.Context, string, string, time.Time, time.Duration) (*domain.ArticleViewResult, error) {
	return nil, nil
}

type fakeCategoryRepo struct {
	synced []string
}

func (r *fakeCategoryRepo) FindOrCreate(_ context.Context, name string) (*domain.Tag, error) {
	return &domain.Tag{ID: uint(len(r.synced) + 1), Name: name}, nil
}
func (r *fakeCategoryRepo) FindByArticleID(context.Context, uint) ([]*domain.Tag, error) {
	return nil, nil
}
func (r *fakeCategoryRepo) SyncArticleTags(_ context.Context, _ uint, tags []*domain.Tag) error {
	for _, tag := range tags {
		r.synced = append(r.synced, tag.Name)
	}
	return nil
}

func TestArticleJobCreatePublishesVersionedCommand(t *testing.T) {
	jobRepo := newFakeArticleJobRepo()
	queue := &fakeArticleQueue{}
	svc := NewArticleJobService(jobRepo, &fakeArticleRepo{}, &fakeCategoryRepo{}, queue)

	job, err := svc.Create(context.Background(), domain.CreateArticleJobInput{
		Topic:    "NATS contracts",
		Category: "tech",
		Language: "en",
		AuthorID: 7,
	})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if queue.command.SchemaVersion != domain.ArticleGeneratorSchemaVersion || queue.command.JobID != job.JobID {
		t.Fatalf("unexpected command: %#v", queue.command)
	}
}

func TestArticleJobCreateRejectsUnsupportedLanguage(t *testing.T) {
	queue := &fakeArticleQueue{}
	svc := NewArticleJobService(newFakeArticleJobRepo(), &fakeArticleRepo{}, &fakeCategoryRepo{}, queue)

	_, err := svc.Create(context.Background(), domain.CreateArticleJobInput{
		Topic:    "NATS contracts",
		Category: "tech",
		Language: "both",
		AuthorID: 7,
	})
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected invalid input for both language, got %v", err)
	}
	if queue.command.JobID != "" {
		t.Fatalf("unsupported language should not publish generate command: %#v", queue.command)
	}
}

func TestArticleJobSuggestBriefsPublishesVersionedRequest(t *testing.T) {
	jobRepo := newFakeArticleJobRepo()
	queue := &fakeArticleQueue{
		suggestResponse: validSuggestionsResponse("en", 5),
	}
	svc := NewArticleJobService(jobRepo, &fakeArticleRepo{}, &fakeCategoryRepo{}, queue)

	result, err := svc.SuggestBriefs(context.Background(), domain.SuggestArticleBriefsInput{
		Topic:    " NATS workers ",
		Language: " EN ",
		Limit:    100,
		AuthorID: 7,
	})
	if err != nil {
		t.Fatalf("SuggestBriefs returned error: %v", err)
	}
	if queue.suggestCommand.SchemaVersion != domain.ArticleGeneratorSchemaVersion {
		t.Fatalf("unexpected schema version: %#v", queue.suggestCommand)
	}
	if queue.suggestCommand.RequestID == "" {
		t.Fatalf("expected suggest command to include request_id: %#v", queue.suggestCommand)
	}
	if queue.suggestCommand.Topic != "NATS workers" || queue.suggestCommand.Language != "en" || queue.suggestCommand.Limit != 5 {
		t.Fatalf("unexpected suggest command: %#v", queue.suggestCommand)
	}
	if len(result.Suggestions) != 5 {
		t.Fatalf("expected five suggestions, got %#v", result.Suggestions)
	}
}

func TestArticleJobSuggestBriefsPublishesCancelWhenRequestIsCanceled(t *testing.T) {
	jobRepo := newFakeArticleJobRepo()
	queue := &fakeArticleQueue{waitForSuggestCancel: true}
	svc := NewArticleJobService(jobRepo, &fakeArticleRepo{}, &fakeCategoryRepo{}, queue)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := svc.SuggestBriefs(ctx, domain.SuggestArticleBriefsInput{
		Topic:    "NATS",
		Language: "en",
		AuthorID: 7,
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled request error, got %v", err)
	}
	if queue.suggestCommand.RequestID == "" {
		t.Fatalf("expected suggest request_id to be set: %#v", queue.suggestCommand)
	}
	if queue.suggestCancelCommand.SchemaVersion != domain.ArticleGeneratorSchemaVersion ||
		queue.suggestCancelCommand.RequestID != queue.suggestCommand.RequestID ||
		queue.suggestCancelCommand.Reason != articleSuggestionCanceledError {
		t.Fatalf("unexpected suggest cancel command: %#v", queue.suggestCancelCommand)
	}
}

func TestArticleJobSuggestBriefsUsesConfiguredTimeout(t *testing.T) {
	jobRepo := newFakeArticleJobRepo()
	queue := &fakeArticleQueue{
		suggestResponse: validSuggestionsResponse("en", 3),
	}
	timeout := 30 * time.Second
	svc := NewArticleJobServiceWithSuggestionTimeout(jobRepo, &fakeArticleRepo{}, &fakeCategoryRepo{}, queue, timeout)
	start := time.Now()

	_, err := svc.SuggestBriefs(context.Background(), domain.SuggestArticleBriefsInput{
		Topic:    "NATS",
		Language: "en",
		AuthorID: 7,
	})
	if err != nil {
		t.Fatalf("SuggestBriefs returned error: %v", err)
	}
	if !queue.suggestHasDeadline {
		t.Fatal("expected suggest context to include a deadline")
	}
	remaining := time.Until(queue.suggestDeadline)
	if remaining <= 0 || remaining > timeout {
		t.Fatalf("expected deadline within configured timeout, got remaining %v", remaining)
	}
	if queue.suggestDeadline.Before(start.Add(timeout - time.Second)) {
		t.Fatalf("expected deadline near configured timeout, got %v", queue.suggestDeadline.Sub(start))
	}
}

func TestArticleJobSuggestBriefsPublishesCancelWhenConfiguredTimeoutExpires(t *testing.T) {
	jobRepo := newFakeArticleJobRepo()
	queue := &fakeArticleQueue{waitForSuggestCancel: true}
	svc := NewArticleJobServiceWithSuggestionTimeout(jobRepo, &fakeArticleRepo{}, &fakeCategoryRepo{}, queue, time.Millisecond)

	_, err := svc.SuggestBriefs(context.Background(), domain.SuggestArticleBriefsInput{
		Topic:    "NATS",
		Language: "en",
		AuthorID: 7,
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}
	if queue.suggestCancelCommand.SchemaVersion != domain.ArticleGeneratorSchemaVersion ||
		queue.suggestCancelCommand.RequestID != queue.suggestCommand.RequestID ||
		queue.suggestCancelCommand.Reason != "article brief suggestion timed out" {
		t.Fatalf("unexpected suggest timeout cancel command: %#v", queue.suggestCancelCommand)
	}
}

func TestArticleJobSuggestBriefsRejectsInvalidInput(t *testing.T) {
	svc := NewArticleJobService(newFakeArticleJobRepo(), &fakeArticleRepo{}, &fakeCategoryRepo{}, &fakeArticleQueue{})

	_, err := svc.SuggestBriefs(context.Background(), domain.SuggestArticleBriefsInput{
		Topic:    "NATS",
		Language: "both",
		AuthorID: 7,
	})
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
}

func TestArticleJobSuggestBriefsFiltersInvalidWorkerOptions(t *testing.T) {
	response := validSuggestionsResponse("en", 3)
	response.Suggestions = append(response.Suggestions,
		domain.ArticleBriefSuggestion{
			Title:        "Wrong language",
			Topic:        "Thai topic",
			Category:     "tech",
			Language:     "th",
			Instructions: "Write something.",
		},
		domain.ArticleBriefSuggestion{
			Title:        "Missing category",
			Topic:        "Bad option",
			Language:     "en",
			Instructions: "Write something.",
		},
	)
	queue := &fakeArticleQueue{suggestResponse: response}
	svc := NewArticleJobService(newFakeArticleJobRepo(), &fakeArticleRepo{}, &fakeCategoryRepo{}, queue)

	result, err := svc.SuggestBriefs(context.Background(), domain.SuggestArticleBriefsInput{
		Topic:    "NATS",
		Language: "en",
		AuthorID: 7,
	})
	if err != nil {
		t.Fatalf("SuggestBriefs returned error: %v", err)
	}
	if len(result.Suggestions) != 3 {
		t.Fatalf("expected only valid suggestions, got %#v", result.Suggestions)
	}
}

func TestArticleJobSuggestBriefsRequiresAtLeastThreeValidOptions(t *testing.T) {
	response := validSuggestionsResponse("en", 2)
	queue := &fakeArticleQueue{suggestResponse: response}
	svc := NewArticleJobService(newFakeArticleJobRepo(), &fakeArticleRepo{}, &fakeCategoryRepo{}, queue)

	_, err := svc.SuggestBriefs(context.Background(), domain.SuggestArticleBriefsInput{
		Topic:    "NATS",
		Language: "en",
		AuthorID: 7,
	})
	if !errors.Is(err, domain.ErrUpstream) {
		t.Fatalf("expected upstream error, got %v", err)
	}
}

func TestArticleJobProgressUpdatesRunningState(t *testing.T) {
	jobRepo := newFakeArticleJobRepo()
	jobRepo.jobs["job-1"] = &domain.ArticleJob{JobID: "job-1", Status: domain.ArticleJobStatusPending}
	svc := NewArticleJobService(jobRepo, &fakeArticleRepo{}, &fakeCategoryRepo{}, &fakeArticleQueue{})

	payload := json.RawMessage(`{"schema_version":"article-generator.v1","job_id":"job-1","step":"outline","label":"Outline","pct":40}`)
	err := svc.HandleProgress(context.Background(), "article.progress.job-1", payload, domain.ArticleProgressEvent{
		SchemaVersion: domain.ArticleGeneratorSchemaVersion,
		JobID:         "job-1",
		Step:          "outline",
		Label:         "Outline",
		Pct:           40,
	})
	if err != nil {
		t.Fatalf("HandleProgress returned error: %v", err)
	}
	job := jobRepo.jobs["job-1"]
	if job.Status != domain.ArticleJobStatusRunning || job.CurrentStep != "Outline" || job.ProgressPct != 40 {
		t.Fatalf("unexpected job state: %#v", job)
	}
}

func validSuggestionsResponse(language string, count int) *domain.SuggestArticleBriefsResponse {
	suggestions := make([]domain.ArticleBriefSuggestion, 0, count)
	for i := 0; i < count; i++ {
		suggestions = append(suggestions, domain.ArticleBriefSuggestion{
			Title:        "Option",
			Topic:        "Generated NATS article",
			Category:     "tech",
			Language:     language,
			Instructions: "Audience: backend engineers\nTone: practical",
			Tags:         []string{"nats", "go", "nats"},
			Reason:       "Good practical angle.",
			Audience:     "backend engineers",
			ReaderLevel:  "intermediate",
			Tone:         "practical",
			Depth:        "practical",
			OutlineStyle: "how_to",
			ContentGoal:  "teach",
			SEOIntent:    "informational",
		})
	}
	return &domain.SuggestArticleBriefsResponse{
		SchemaVersion: domain.ArticleGeneratorSchemaVersion,
		Suggestions:   suggestions,
	}
}

func TestArticleJobProgressAcceptsBriefStep(t *testing.T) {
	jobRepo := newFakeArticleJobRepo()
	jobRepo.jobs["job-1"] = &domain.ArticleJob{JobID: "job-1", Status: domain.ArticleJobStatusPending}
	svc := NewArticleJobService(jobRepo, &fakeArticleRepo{}, &fakeCategoryRepo{}, &fakeArticleQueue{})

	payload := json.RawMessage(`{"schema_version":"article-generator.v1","job_id":"job-1","step":"brief","label":"Interpreting article brief","pct":15}`)
	err := svc.HandleProgress(context.Background(), "article.progress.job-1", payload, domain.ArticleProgressEvent{
		SchemaVersion: domain.ArticleGeneratorSchemaVersion,
		JobID:         "job-1",
		Step:          "brief",
		Label:         "Interpreting article brief",
		Pct:           15,
	})
	if err != nil {
		t.Fatalf("HandleProgress returned error: %v", err)
	}
	job := jobRepo.jobs["job-1"]
	if job.Status != domain.ArticleJobStatusRunning || job.CurrentStep != "Interpreting article brief" || job.ProgressPct != 15 {
		t.Fatalf("expected brief progress to update running job, got %#v", job)
	}
}

func TestArticleJobDoneCompletedCreatesDraftArticleFromPendingJob(t *testing.T) {
	jobRepo := newFakeArticleJobRepo()
	authorID := uint(7)
	jobRepo.jobs["job-1"] = &domain.ArticleJob{JobID: "job-1", Topic: "Generated", Category: "tech", Status: domain.ArticleJobStatusPending, CreatedByUserID: &authorID}
	articleRepo := &fakeArticleRepo{}
	categoryRepo := &fakeCategoryRepo{}
	svc := NewArticleJobService(jobRepo, articleRepo, categoryRepo, &fakeArticleQueue{})

	payload := json.RawMessage(`{"schema_version":"article-generator.v1","job_id":"job-1","status":"completed","markdown":"# Hi","title":"Generated","keywords":["golang best practices"],"tags":["go"],"slug_suggestion":" generated-go-guide ","brief_summary":{"audience":"Go developers","reader_level":"advanced","outline_style":"how_to","depth":"deep_dive","content_goal":"teach","seo_intent":"informational"},"review":{"status":"approved","overall_score":86,"scores":{"brief_alignment":5,"factual_grounding":4},"blocking_reasons":[],"revision_actions":[],"verification_flags":[]}}`)
	err := svc.HandleDone(context.Background(), "article.done.job-1", payload, domain.ArticleDoneEvent{
		SchemaVersion:  domain.ArticleGeneratorSchemaVersion,
		JobID:          "job-1",
		Status:         "completed",
		Markdown:       "# Hi",
		Title:          "Generated",
		Keywords:       []string{"golang best practices"},
		Tags:           []string{"go"},
		SlugSuggestion: " generated-go-guide ",
		BriefSummary: &domain.ArticleBriefSummary{
			Audience:     "Go developers",
			ReaderLevel:  "advanced",
			OutlineStyle: "how_to",
			Depth:        "deep_dive",
			ContentGoal:  "teach",
			SEOIntent:    "informational",
		},
		Review: &domain.ArticleReviewScorecard{
			Status:       "approved",
			OverallScore: 86,
			Scores: map[string]int{
				"brief_alignment":   5,
				"factual_grounding": 4,
			},
		},
	})
	if err != nil {
		t.Fatalf("HandleDone returned error: %v", err)
	}
	if len(articleRepo.created) != 1 || articleRepo.created[0].Status != domain.ArticleStatusDraft {
		t.Fatalf("expected one draft article, got %#v", articleRepo.created)
	}
	if articleRepo.created[0].Slug != "generated-go-guide" {
		t.Fatalf("expected slug suggestion to become article slug, got %q", articleRepo.created[0].Slug)
	}
	if jobRepo.jobs["job-1"].Status != domain.ArticleJobStatusCompleted || jobRepo.jobs["job-1"].ArticleSlug == "" {
		t.Fatalf("expected completed job with article slug, got %#v", jobRepo.jobs["job-1"])
	}
	if jobRepo.jobs["job-1"].ArticleSlug != "generated-go-guide" {
		t.Fatalf("expected completed job to reference suggested article slug, got %q", jobRepo.jobs["job-1"].ArticleSlug)
	}
	if jobRepo.jobs["job-1"].SlugSuggestion != "generated-go-guide" {
		t.Fatalf("expected informational slug suggestion to be stored, got %#v", jobRepo.jobs["job-1"].SlugSuggestion)
	}
	if jobRepo.jobs["job-1"].BriefSummary == nil || jobRepo.jobs["job-1"].BriefSummary.OutlineStyle != "how_to" {
		t.Fatalf("expected brief summary to be stored, got %#v", jobRepo.jobs["job-1"].BriefSummary)
	}
	if jobRepo.jobs["job-1"].Review == nil || jobRepo.jobs["job-1"].Review.OverallScore != 86 {
		t.Fatalf("expected review scorecard to be stored, got %#v", jobRepo.jobs["job-1"].Review)
	}
	if len(categoryRepo.synced) == 0 {
		t.Fatal("expected generated tags to be synced")
	}
	if len(articleRepo.created[0].SeoKeywords) != 1 || articleRepo.created[0].SeoKeywords[0] != "golang best practices" {
		t.Fatalf("expected generated SEO keywords to be saved, got %#v", articleRepo.created[0].SeoKeywords)
	}
	if len(categoryRepo.synced) != 2 || categoryRepo.synced[0] != "go" || categoryRepo.synced[1] != "tech" {
		t.Fatalf("expected visible tags to exclude keywords, got %#v", categoryRepo.synced)
	}
}

func TestArticleJobDoneSerializesCancelWhileSavingDraft(t *testing.T) {
	jobRepo := newFakeArticleJobRepo()
	authorID := uint(7)
	jobRepo.jobs["job-1"] = &domain.ArticleJob{JobID: "job-1", Topic: "Race", Category: "tech", Status: domain.ArticleJobStatusRunning, CreatedByUserID: &authorID}
	createStarted := make(chan struct{})
	allowCreate := make(chan struct{})
	articleRepo := &fakeArticleRepo{
		onCreate: func() {
			close(createStarted)
			<-allowCreate
		},
	}
	queue := &fakeArticleQueue{}
	svc := NewArticleJobService(jobRepo, articleRepo, &fakeCategoryRepo{}, queue)
	doneErr := make(chan error, 1)
	go func() {
		doneErr <- svc.HandleDone(context.Background(), "article.done.job-1", json.RawMessage(`{}`), domain.ArticleDoneEvent{
			SchemaVersion:  domain.ArticleGeneratorSchemaVersion,
			JobID:          "job-1",
			Status:         "completed",
			Markdown:       "# Done",
			Title:          "Done",
			SlugSuggestion: "done-first",
		})
	}()
	<-createStarted

	cancelJob := make(chan *domain.ArticleJob, 1)
	cancelErr := make(chan error, 1)
	cancelStarted := make(chan struct{})
	go func() {
		close(cancelStarted)
		job, err := svc.Cancel(context.Background(), "job-1", 7, domain.RoleAuthor)
		cancelErr <- err
		cancelJob <- job
	}()
	<-cancelStarted
	time.Sleep(20 * time.Millisecond)
	close(allowCreate)

	if err := <-doneErr; err != nil {
		t.Fatalf("HandleDone returned error: %v", err)
	}
	if err := <-cancelErr; err != nil {
		t.Fatalf("Cancel returned error: %v", err)
	}
	job := <-cancelJob
	if job.Status != domain.ArticleJobStatusCompleted || job.ArticleSlug != "done-first" {
		t.Fatalf("completed done should win once draft saving started, got %#v", job)
	}
	if len(articleRepo.created) != 1 || len(articleRepo.deleted) != 0 {
		t.Fatalf("expected one retained draft, created=%#v deleted=%#v", articleRepo.created, articleRepo.deleted)
	}
	if queue.cancelCommand.JobID != "" {
		t.Fatalf("terminal completed cancel should not publish cancel command, got %#v", queue.cancelCommand)
	}
}

func TestArticleJobDoneDeletesDraftWhenCompletionLosesTerminalRace(t *testing.T) {
	jobRepo := newFakeArticleJobRepo()
	authorID := uint(7)
	jobRepo.jobs["job-1"] = &domain.ArticleJob{JobID: "job-1", Topic: "Race", Category: "tech", Status: domain.ArticleJobStatusRunning, CreatedByUserID: &authorID}
	jobRepo.onMarkCompleted = func() {
		jobRepo.jobs["job-1"].Status = domain.ArticleJobStatusFailed
		jobRepo.jobs["job-1"].Error = articleJobCanceledError
	}
	articleRepo := &fakeArticleRepo{}
	svc := NewArticleJobService(jobRepo, articleRepo, &fakeCategoryRepo{}, &fakeArticleQueue{})

	err := svc.HandleDone(context.Background(), "article.done.job-1", json.RawMessage(`{}`), domain.ArticleDoneEvent{
		SchemaVersion:  domain.ArticleGeneratorSchemaVersion,
		JobID:          "job-1",
		Status:         "completed",
		Markdown:       "# Should be removed",
		Title:          "Should be removed",
		SlugSuggestion: "race-draft",
	})
	if err != nil {
		t.Fatalf("HandleDone should ack terminal race without error: %v", err)
	}
	if jobRepo.jobs["job-1"].Status != domain.ArticleJobStatusFailed || jobRepo.jobs["job-1"].Error != articleJobCanceledError {
		t.Fatalf("expected failed terminal state to remain, got %#v", jobRepo.jobs["job-1"])
	}
	if len(articleRepo.created) != 1 || len(articleRepo.deleted) != 1 || articleRepo.deleted[0] != "race-draft" {
		t.Fatalf("expected losing completion draft to be deleted, created=%#v deleted=%#v", articleRepo.created, articleRepo.deleted)
	}
}

func TestArticleJobDoneFailedMarksPendingJobFailed(t *testing.T) {
	jobRepo := newFakeArticleJobRepo()
	jobRepo.jobs["job-1"] = &domain.ArticleJob{JobID: "job-1", Status: domain.ArticleJobStatusPending}
	svc := NewArticleJobService(jobRepo, &fakeArticleRepo{}, &fakeCategoryRepo{}, &fakeArticleQueue{})

	err := svc.HandleDone(context.Background(), "article.done.job-1", json.RawMessage(`{}`), domain.ArticleDoneEvent{
		SchemaVersion: domain.ArticleGeneratorSchemaVersion,
		JobID:         "job-1",
		Status:        "failed",
		Error:         "validation failed",
	})
	if err != nil {
		t.Fatalf("HandleDone returned error: %v", err)
	}
	if jobRepo.jobs["job-1"].Status != domain.ArticleJobStatusFailed || jobRepo.jobs["job-1"].Error != "validation failed" {
		t.Fatalf("unexpected failed state: %#v", jobRepo.jobs["job-1"])
	}
}

func TestArticleJobDoneFailedStoresReviewScorecard(t *testing.T) {
	jobRepo := newFakeArticleJobRepo()
	jobRepo.jobs["job-1"] = &domain.ArticleJob{JobID: "job-1", Status: domain.ArticleJobStatusPending}
	svc := NewArticleJobService(jobRepo, &fakeArticleRepo{}, &fakeCategoryRepo{}, &fakeArticleQueue{})

	err := svc.HandleDone(context.Background(), "article.done.job-1", json.RawMessage(`{}`), domain.ArticleDoneEvent{
		SchemaVersion: domain.ArticleGeneratorSchemaVersion,
		JobID:         "job-1",
		Status:        "failed",
		Error:         "Review gate blocked publishing",
		Review: &domain.ArticleReviewScorecard{
			Status:       "blocked",
			OverallScore: 58,
			Scores: map[string]int{
				"factual_grounding": 2,
			},
			BlockingReasons: []string{"critical score(s) at blocking level: factual_grounding"},
		},
	})
	if err != nil {
		t.Fatalf("HandleDone returned error: %v", err)
	}
	job := jobRepo.jobs["job-1"]
	if job.Status != domain.ArticleJobStatusFailed || job.Review == nil {
		t.Fatalf("expected failed job with review scorecard, got %#v", job)
	}
	if job.Review.Status != "blocked" || job.Review.OverallScore != 58 {
		t.Fatalf("unexpected review scorecard: %#v", job.Review)
	}
}

func TestArticleJobCancelMarksRunningJobFailedAndRecordsEvent(t *testing.T) {
	jobRepo := newFakeArticleJobRepo()
	authorID := uint(7)
	jobRepo.jobs["job-1"] = &domain.ArticleJob{JobID: "job-1", Status: domain.ArticleJobStatusRunning, CreatedByUserID: &authorID}
	queue := &fakeArticleQueue{}
	svc := NewArticleJobService(jobRepo, &fakeArticleRepo{}, &fakeCategoryRepo{}, queue)

	job, err := svc.Cancel(context.Background(), " job-1 ", 7, domain.RoleAuthor)
	if err != nil {
		t.Fatalf("Cancel returned error: %v", err)
	}
	if queue.cancelCommand.SchemaVersion != domain.ArticleGeneratorSchemaVersion || queue.cancelCommand.JobID != "job-1" || queue.cancelCommand.Reason != articleJobCanceledError {
		t.Fatalf("expected cancel command to be published, got %#v", queue.cancelCommand)
	}
	if job.Status != domain.ArticleJobStatusFailed || job.Error != articleJobCanceledError {
		t.Fatalf("expected canceled job to be marked failed, got %#v", job)
	}
	if len(jobRepo.events) != 1 {
		t.Fatalf("expected one cancel event, got %#v", jobRepo.events)
	}
	event := jobRepo.events[0]
	if event.EventType != domain.ArticleJobEventTypeDone || event.Subject != "article.cancel.job-1" || event.Error != articleJobCanceledError {
		t.Fatalf("unexpected cancel event: %#v", event)
	}
	var payload struct {
		SchemaVersion string `json:"schema_version"`
		JobID         string `json:"job_id"`
		Status        string `json:"status"`
		Error         string `json:"error"`
	}
	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		t.Fatalf("unmarshal cancel payload: %v", err)
	}
	if payload.SchemaVersion != domain.ArticleGeneratorSchemaVersion || payload.JobID != "job-1" || payload.Status != "failed" || payload.Error != articleJobCanceledError {
		t.Fatalf("unexpected cancel payload: %#v", payload)
	}
}

func TestArticleJobCancelStillMarksFailedWhenCancelPublishFails(t *testing.T) {
	jobRepo := newFakeArticleJobRepo()
	authorID := uint(7)
	jobRepo.jobs["job-1"] = &domain.ArticleJob{JobID: "job-1", Status: domain.ArticleJobStatusRunning, CreatedByUserID: &authorID}
	svc := NewArticleJobService(jobRepo, &fakeArticleRepo{}, &fakeCategoryRepo{}, &fakeArticleQueue{cancelErr: errors.New("nats down")})

	job, err := svc.Cancel(context.Background(), "job-1", 7, domain.RoleAuthor)
	if err != nil {
		t.Fatalf("Cancel should return canceled job even when worker cancel publish fails: %v", err)
	}
	if job.Status != domain.ArticleJobStatusFailed || job.Error != articleJobCanceledError || len(jobRepo.events) != 1 {
		t.Fatalf("job should be terminal when cancel publish fails, job=%#v events=%#v", job, jobRepo.events)
	}
}

func TestArticleJobCancelClosesRaceBeforeWorkerDone(t *testing.T) {
	jobRepo := newFakeArticleJobRepo()
	authorID := uint(7)
	jobRepo.jobs["job-1"] = &domain.ArticleJob{JobID: "job-1", Topic: "Race", Category: "tech", Status: domain.ArticleJobStatusRunning, CreatedByUserID: &authorID}
	articleRepo := &fakeArticleRepo{}
	var svc port.ArticleJobService
	queue := &fakeArticleQueue{
		onCancelPublish: func() {
			err := svc.HandleDone(context.Background(), "article.done.job-1", json.RawMessage(`{}`), domain.ArticleDoneEvent{
				SchemaVersion: domain.ArticleGeneratorSchemaVersion,
				JobID:         "job-1",
				Status:        "completed",
				Markdown:      "# Should not save",
				Title:         "Should not save",
			})
			if err != nil {
				t.Fatalf("HandleDone during cancel returned error: %v", err)
			}
		},
	}
	svc = NewArticleJobService(jobRepo, articleRepo, &fakeCategoryRepo{}, queue)

	job, err := svc.Cancel(context.Background(), "job-1", 7, domain.RoleAuthor)
	if err != nil {
		t.Fatalf("Cancel returned error: %v", err)
	}
	if job.Status != domain.ArticleJobStatusFailed || job.Error != articleJobCanceledError {
		t.Fatalf("expected cancel to win race, got %#v", job)
	}
	if len(articleRepo.created) != 0 {
		t.Fatalf("worker done during cancel should not create draft, got %#v", articleRepo.created)
	}
}

func TestArticleJobCancelDoesNotPublishWhenJobCompletesBeforeMarkFailed(t *testing.T) {
	jobRepo := newFakeArticleJobRepo()
	authorID := uint(7)
	jobRepo.jobs["job-1"] = &domain.ArticleJob{JobID: "job-1", Topic: "Race", Category: "tech", Status: domain.ArticleJobStatusRunning, CreatedByUserID: &authorID}
	jobRepo.onMarkFailed = func() {
		jobRepo.jobs["job-1"].Status = domain.ArticleJobStatusCompleted
		jobRepo.jobs["job-1"].ArticleSlug = "completed-first"
	}
	queue := &fakeArticleQueue{}
	svc := NewArticleJobService(jobRepo, &fakeArticleRepo{}, &fakeCategoryRepo{}, queue)

	job, err := svc.Cancel(context.Background(), "job-1", 7, domain.RoleAuthor)
	if err != nil {
		t.Fatalf("Cancel returned error: %v", err)
	}
	if job.Status != domain.ArticleJobStatusCompleted || job.ArticleSlug != "completed-first" {
		t.Fatalf("expected completed job to win race, got %#v", job)
	}
	if queue.cancelCommand.JobID != "" {
		t.Fatalf("should not publish cancel for completed job, got %#v", queue.cancelCommand)
	}
	if len(jobRepo.events) != 0 {
		t.Fatalf("should not record cancel event for completed job, got %#v", jobRepo.events)
	}
}

func TestArticleJobCancelRespectsAuthorVisibility(t *testing.T) {
	jobRepo := newFakeArticleJobRepo()
	authorID := uint(7)
	jobRepo.jobs["job-1"] = &domain.ArticleJob{JobID: "job-1", Status: domain.ArticleJobStatusRunning, CreatedByUserID: &authorID}
	svc := NewArticleJobService(jobRepo, &fakeArticleRepo{}, &fakeCategoryRepo{}, &fakeArticleQueue{})

	_, err := svc.Cancel(context.Background(), "job-1", 8, domain.RoleAuthor)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected not found for a different author, got %v", err)
	}
	if jobRepo.jobs["job-1"].Status != domain.ArticleJobStatusRunning {
		t.Fatalf("job should be untouched, got %#v", jobRepo.jobs["job-1"])
	}
}

func TestArticleJobCancelLeavesTerminalJobUntouched(t *testing.T) {
	jobRepo := newFakeArticleJobRepo()
	authorID := uint(7)
	jobRepo.jobs["job-1"] = &domain.ArticleJob{JobID: "job-1", Status: domain.ArticleJobStatusCompleted, ProgressPct: 100, CreatedByUserID: &authorID}
	svc := NewArticleJobService(jobRepo, &fakeArticleRepo{}, &fakeCategoryRepo{}, &fakeArticleQueue{})

	job, err := svc.Cancel(context.Background(), "job-1", 7, domain.RoleAuthor)
	if err != nil {
		t.Fatalf("Cancel returned error: %v", err)
	}
	if job.Status != domain.ArticleJobStatusCompleted || len(jobRepo.events) != 0 {
		t.Fatalf("terminal job should be returned without cancel event, job=%#v events=%#v", job, jobRepo.events)
	}
}

func TestArticleJobGetByArticleSlugRespectsRoleVisibility(t *testing.T) {
	jobRepo := newFakeArticleJobRepo()
	authorID := uint(7)
	jobRepo.jobs["job-1"] = &domain.ArticleJob{
		JobID:           "job-1",
		ArticleSlug:     "generated-go-guide",
		CreatedByUserID: &authorID,
		BriefSummary:    &domain.ArticleBriefSummary{Tone: "clear"},
	}
	svc := NewArticleJobService(jobRepo, &fakeArticleRepo{}, &fakeCategoryRepo{}, &fakeArticleQueue{})

	job, err := svc.GetByArticleSlug(context.Background(), " generated-go-guide ", 99, domain.RoleAdmin)
	if err != nil {
		t.Fatalf("admin GetByArticleSlug returned error: %v", err)
	}
	if job.JobID != "job-1" || job.BriefSummary == nil || job.BriefSummary.Tone != "clear" {
		t.Fatalf("unexpected job: %#v", job)
	}
	if _, err := svc.GetByArticleSlug(context.Background(), "generated-go-guide", 99, domain.RoleAuthor); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected other author to receive not found, got %v", err)
	}
}

func TestArticleJobProgressAfterTerminalJobDoesNotReopenJob(t *testing.T) {
	jobRepo := newFakeArticleJobRepo()
	jobRepo.jobs["job-1"] = &domain.ArticleJob{JobID: "job-1", Status: domain.ArticleJobStatusCompleted, ProgressPct: 100, CurrentStep: "completed"}
	svc := NewArticleJobService(jobRepo, &fakeArticleRepo{}, &fakeCategoryRepo{}, &fakeArticleQueue{})

	payload := json.RawMessage(`{"schema_version":"article-generator.v1","job_id":"job-1","step":"outline","label":"Outline","pct":40}`)
	err := svc.HandleProgress(context.Background(), "article.progress.job-1", payload, domain.ArticleProgressEvent{
		SchemaVersion: domain.ArticleGeneratorSchemaVersion,
		JobID:         "job-1",
		Step:          "outline",
		Label:         "Outline",
		Pct:           40,
	})
	if err != nil {
		t.Fatalf("HandleProgress returned error: %v", err)
	}
	job := jobRepo.jobs["job-1"]
	if job.Status != domain.ArticleJobStatusCompleted || job.CurrentStep != "completed" || job.ProgressPct != 100 {
		t.Fatalf("terminal job should not be reopened by replayed progress, got %#v", job)
	}
}

func TestArticleJobInvalidSchemaRecordsInvalidEvent(t *testing.T) {
	jobRepo := newFakeArticleJobRepo()
	svc := NewArticleJobService(jobRepo, &fakeArticleRepo{}, &fakeCategoryRepo{}, &fakeArticleQueue{})

	err := svc.HandleProgress(context.Background(), "article.progress.job-1", json.RawMessage(`{}`), domain.ArticleProgressEvent{
		SchemaVersion: "article-generator.v2",
		JobID:         "job-1",
		Step:          "outline",
	})
	if err != nil {
		t.Fatalf("HandleProgress returned error: %v", err)
	}
	if len(jobRepo.events) != 1 || jobRepo.events[0].EventType != domain.ArticleJobEventTypeInvalid {
		t.Fatalf("expected invalid event, got %#v", jobRepo.events)
	}
}

func TestArticleJobCreateMarksFailedWhenPublishFails(t *testing.T) {
	jobRepo := newFakeArticleJobRepo()
	svc := NewArticleJobService(jobRepo, &fakeArticleRepo{}, &fakeCategoryRepo{}, &fakeArticleQueue{err: errors.New("nats down")})

	_, err := svc.Create(context.Background(), domain.CreateArticleJobInput{Topic: "T", Category: "tech", Language: "en", AuthorID: 1})
	if err == nil {
		t.Fatal("expected publish failure")
	}
	for _, job := range jobRepo.jobs {
		if job.Status != domain.ArticleJobStatusFailed {
			t.Fatalf("expected failed job, got %#v", job)
		}
	}
}

func TestArticleJobSweepStaleJobsMarksOldRunningJobsFailed(t *testing.T) {
	jobRepo := newFakeArticleJobRepo()
	now := time.Date(2026, 5, 31, 12, 0, 0, 0, time.UTC)
	jobRepo.jobs["old"] = &domain.ArticleJob{JobID: "old", Status: domain.ArticleJobStatusRunning, UpdatedAt: now.Add(-time.Hour)}
	jobRepo.jobs["fresh"] = &domain.ArticleJob{JobID: "fresh", Status: domain.ArticleJobStatusRunning, UpdatedAt: now.Add(-time.Minute)}
	svc := NewArticleJobService(jobRepo, &fakeArticleRepo{}, &fakeCategoryRepo{}, &fakeArticleQueue{})

	count, err := svc.SweepStaleJobs(context.Background(), now, 30*time.Minute)
	if err != nil {
		t.Fatalf("SweepStaleJobs returned error: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected one stale job, got %d", count)
	}
	if jobRepo.jobs["old"].Status != domain.ArticleJobStatusFailed || jobRepo.jobs["old"].Error != staleArticleJobError {
		t.Fatalf("expected old job failed, got %#v", jobRepo.jobs["old"])
	}
	if jobRepo.jobs["fresh"].Status != domain.ArticleJobStatusRunning {
		t.Fatalf("fresh job should be untouched, got %#v", jobRepo.jobs["fresh"])
	}
}
