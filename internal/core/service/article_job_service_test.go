package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"tech-notes/internal/core/domain"
)

type fakeArticleJobRepo struct {
	jobs   map[string]*domain.ArticleJob
	events []*domain.ArticleJobEvent
}

func newFakeArticleJobRepo() *fakeArticleJobRepo {
	return &fakeArticleJobRepo{jobs: map[string]*domain.ArticleJob{}}
}

func (r *fakeArticleJobRepo) Create(_ context.Context, job *domain.ArticleJob) error {
	copy := *job
	r.jobs[job.JobID] = &copy
	return nil
}

func (r *fakeArticleJobRepo) List(context.Context, int, int, string, *uint) ([]*domain.ArticleJob, int, error) {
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

func (r *fakeArticleJobRepo) FindByIDForAuthor(ctx context.Context, jobID string, _ uint) (*domain.ArticleJob, error) {
	return r.FindByID(ctx, jobID)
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

func (r *fakeArticleJobRepo) MarkCompleted(_ context.Context, jobID string, articleID uint, articleSlug string, slugSuggestion string, briefSummary *domain.ArticleBriefSummary) error {
	job := r.jobs[jobID]
	if job == nil {
		return domain.ErrNotFound
	}
	if job.Status == domain.ArticleJobStatusCompleted || job.Status == domain.ArticleJobStatusFailed {
		return nil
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
	return nil
}

func (r *fakeArticleJobRepo) MarkFailed(_ context.Context, jobID, errorMessage string) error {
	job := r.jobs[jobID]
	if job == nil {
		return domain.ErrNotFound
	}
	if job.Status == domain.ArticleJobStatusCompleted || job.Status == domain.ArticleJobStatusFailed {
		return nil
	}
	job.Status = domain.ArticleJobStatusFailed
	job.Error = errorMessage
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
	command domain.GenerateArticleCommand
	err     error
}

func (q *fakeArticleQueue) PublishGenerateArticle(_ context.Context, command domain.GenerateArticleCommand) error {
	q.command = command
	return q.err
}

type fakeArticleRepo struct {
	created []*domain.Article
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
	article.ID = uint(len(r.created) + 1)
	r.created = append(r.created, article)
	return nil
}
func (r *fakeArticleRepo) Update(context.Context, *domain.Article) error { return nil }
func (r *fakeArticleRepo) Delete(context.Context, string) error          { return nil }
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

	payload := json.RawMessage(`{"schema_version":"article-generator.v1","job_id":"job-1","status":"completed","markdown":"# Hi","title":"Generated","keywords":["golang best practices"],"tags":["go"],"slug_suggestion":" generated-go-guide ","brief_summary":{"audience":"Go developers","reader_level":"advanced","outline_style":"how_to","depth":"deep_dive","content_goal":"teach","seo_intent":"informational"}}`)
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
