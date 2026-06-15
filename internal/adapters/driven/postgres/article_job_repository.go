package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"tech-notes/internal/core/domain"
	"tech-notes/internal/core/port"
)

type articleJobRepository struct {
	db *sql.DB
}

func NewArticleJobRepository(db *sql.DB) port.ArticleJobRepository {
	return &articleJobRepository{db: db}
}

func (r *articleJobRepository) Create(ctx context.Context, job *domain.ArticleJob) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO article_jobs (job_id, topic, category, language, instructions, status, current_step, progress_pct, error, created_by_user_id)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		job.JobID, job.Topic, job.Category, job.Language, job.Instructions, job.Status, job.CurrentStep, job.ProgressPct, job.Error, job.CreatedByUserID,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.ErrConflict
		}
		return fmt.Errorf("create article job: %w", err)
	}
	return nil
}

func (r *articleJobRepository) List(ctx context.Context, page, limit int, status, search string, authorID *uint) ([]*domain.ArticleJob, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	offset := (page - 1) * limit

	var (
		where string
		args  []any
	)
	addWhere := func(condition string, values ...any) {
		if where == "" {
			where = " WHERE " + condition
		} else {
			where += " AND " + condition
		}
		args = append(args, values...)
	}
	if status != "" {
		addWhere(fmt.Sprintf("status=$%d", len(args)+1), status)
	}
	if search != "" {
		placeholder := fmt.Sprintf("$%d", len(args)+1)
		addWhere(
			"(job_id::text ILIKE '%' || "+placeholder+" || '%' OR topic ILIKE '%' || "+placeholder+" || '%' OR category ILIKE '%' || "+placeholder+" || '%' OR language ILIKE '%' || "+placeholder+" || '%' OR instructions ILIKE '%' || "+placeholder+" || '%' OR current_step ILIKE '%' || "+placeholder+" || '%' OR error ILIKE '%' || "+placeholder+" || '%' OR article_slug ILIKE '%' || "+placeholder+" || '%' OR slug_suggestion ILIKE '%' || "+placeholder+" || '%')",
			search,
		)
	}
	if authorID != nil {
		addWhere(fmt.Sprintf("created_by_user_id=$%d", len(args)+1), *authorID)
	}

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM article_jobs`+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count article jobs: %w", err)
	}

	limitPlaceholder := fmt.Sprintf("$%d", len(args)+1)
	offsetPlaceholder := fmt.Sprintf("$%d", len(args)+2)
	rows, err := r.db.QueryContext(ctx,
		`SELECT job_id, topic, category, language, instructions, status, current_step, progress_pct, error, article_id, article_slug, slug_suggestion, brief_summary, review_scorecard, created_by_user_id, created_at, updated_at, finished_at
		 FROM article_jobs`+where+` ORDER BY created_at DESC LIMIT `+limitPlaceholder+` OFFSET `+offsetPlaceholder,
		append(append([]any{}, args...), limit, offset)...,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list article jobs: %w", err)
	}
	defer rows.Close()

	var jobs []*domain.ArticleJob
	for rows.Next() {
		job, err := scanArticleJob(rows)
		if err != nil {
			return nil, 0, err
		}
		jobs = append(jobs, job)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate article jobs: %w", err)
	}
	return jobs, total, nil
}

func (r *articleJobRepository) FindByID(ctx context.Context, jobID string) (*domain.ArticleJob, error) {
	return r.findByID(ctx, jobID, nil)
}

func (r *articleJobRepository) FindByIDForAuthor(ctx context.Context, jobID string, authorID uint) (*domain.ArticleJob, error) {
	return r.findByID(ctx, jobID, &authorID)
}

func (r *articleJobRepository) FindByArticleSlug(ctx context.Context, articleSlug string, authorID *uint) (*domain.ArticleJob, error) {
	query := `SELECT job_id, topic, category, language, instructions, status, current_step, progress_pct, error, article_id, article_slug, slug_suggestion, brief_summary, review_scorecard, created_by_user_id, created_at, updated_at, finished_at
		 FROM article_jobs WHERE article_slug=$1`
	args := []any{articleSlug}
	if authorID != nil {
		query += ` AND created_by_user_id=$2`
		args = append(args, *authorID)
	}
	query += ` ORDER BY finished_at DESC NULLS LAST, updated_at DESC LIMIT 1`

	job, err := scanArticleJob(r.db.QueryRowContext(ctx, query, args...))
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find article job by article slug: %w", err)
	}
	return job, nil
}

func (r *articleJobRepository) findByID(ctx context.Context, jobID string, authorID *uint) (*domain.ArticleJob, error) {
	query := `SELECT job_id, topic, category, language, instructions, status, current_step, progress_pct, error, article_id, article_slug, slug_suggestion, brief_summary, review_scorecard, created_by_user_id, created_at, updated_at, finished_at
		 FROM article_jobs WHERE job_id=$1`
	args := []any{jobID}
	if authorID != nil {
		query += ` AND created_by_user_id=$2`
		args = append(args, *authorID)
	}
	job, err := scanArticleJob(r.db.QueryRowContext(ctx, query, args...))
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find article job: %w", err)
	}
	return job, nil
}

func (r *articleJobRepository) InsertEvent(ctx context.Context, event *domain.ArticleJobEvent) error {
	var jobID any
	if event.JobID != "" {
		jobID = event.JobID
	}
	err := r.insertEvent(ctx, jobID, event)
	if isForeignKeyViolation(err) && event.JobID != "" {
		event.JobID = ""
		err = r.insertEvent(ctx, nil, event)
	}
	if err != nil {
		return fmt.Errorf("insert article job event: %w", err)
	}
	return nil
}

func (r *articleJobRepository) insertEvent(ctx context.Context, jobID any, event *domain.ArticleJobEvent) error {
	return r.db.QueryRowContext(ctx,
		`INSERT INTO article_job_events (job_id, event_type, subject, payload_json, error)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id, created_at`,
		jobID, event.EventType, event.Subject, []byte(event.Payload), event.Error,
	).Scan(&event.ID, &event.CreatedAt)
}

func (r *articleJobRepository) ListEvents(ctx context.Context, jobID string) ([]*domain.ArticleJobEvent, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, job_id, event_type, subject, payload_json, error, created_at
		 FROM article_job_events WHERE job_id=$1 ORDER BY created_at ASC, id ASC`,
		jobID,
	)
	if err != nil {
		return nil, fmt.Errorf("list article job events: %w", err)
	}
	defer rows.Close()
	var events []*domain.ArticleJobEvent
	for rows.Next() {
		event, err := scanArticleJobEvent(rows)
		if err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate article job events: %w", err)
	}
	return events, nil
}

func (r *articleJobRepository) UpdateProgress(ctx context.Context, jobID, currentStep string, pct int) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE article_jobs
		 SET status='running', current_step=$2, progress_pct=$3, updated_at=NOW()
		 WHERE job_id=$1 AND status NOT IN ('completed', 'failed')`,
		jobID, currentStep, pct,
	)
	if err != nil {
		return fmt.Errorf("update article job progress: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		_, findErr := r.FindByID(ctx, jobID)
		return findErr
	}
	return nil
}

func (r *articleJobRepository) MarkCompleted(ctx context.Context, jobID string, articleID uint, articleSlug string, slugSuggestion string, briefSummary *domain.ArticleBriefSummary, review *domain.ArticleReviewScorecard) error {
	briefSummaryJSON, err := marshalBriefSummary(briefSummary)
	if err != nil {
		return err
	}
	reviewJSON, err := marshalReviewScorecard(review)
	if err != nil {
		return err
	}
	res, err := r.db.ExecContext(ctx,
		`UPDATE article_jobs
		 SET status='completed', progress_pct=100, current_step='completed', error='', article_id=$2, article_slug=$3, slug_suggestion=$4, brief_summary=$5, review_scorecard=$6, updated_at=NOW(), finished_at=NOW()
		 WHERE job_id=$1 AND status NOT IN ('completed', 'failed')`,
		jobID, articleID, articleSlug, slugSuggestion, briefSummaryJSON, reviewJSON,
	)
	if err != nil {
		return fmt.Errorf("mark article job completed: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		if _, findErr := r.FindByID(ctx, jobID); findErr != nil {
			return findErr
		}
		return domain.ErrConflict
	}
	return nil
}

func (r *articleJobRepository) MarkFailed(ctx context.Context, jobID, errorMessage string, review *domain.ArticleReviewScorecard) error {
	reviewJSON, err := marshalReviewScorecard(review)
	if err != nil {
		return err
	}
	res, err := r.db.ExecContext(ctx,
		`UPDATE article_jobs
		 SET status='failed', error=$2, review_scorecard=$3, updated_at=NOW(), finished_at=NOW()
		 WHERE job_id=$1 AND status NOT IN ('completed', 'failed')`,
		jobID, errorMessage, reviewJSON,
	)
	if err != nil {
		return fmt.Errorf("mark article job failed: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		_, findErr := r.FindByID(ctx, jobID)
		return findErr
	}
	return nil
}

func (r *articleJobRepository) IsTerminal(ctx context.Context, jobID string) (bool, error) {
	var status domain.ArticleJobStatus
	err := r.db.QueryRowContext(ctx, `SELECT status FROM article_jobs WHERE job_id=$1`, jobID).Scan(&status)
	if err == sql.ErrNoRows {
		return false, domain.ErrNotFound
	}
	if err != nil {
		return false, fmt.Errorf("find article job status: %w", err)
	}
	return status == domain.ArticleJobStatusCompleted || status == domain.ArticleJobStatusFailed, nil
}

func (r *articleJobRepository) MarkStale(ctx context.Context, cutoff time.Time, errorMessage string, now time.Time) ([]*domain.ArticleJobEvent, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin mark stale article jobs: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck

	rows, err := tx.QueryContext(ctx,
		`UPDATE article_jobs
		 SET status='failed', error=$2, updated_at=$3, finished_at=$3
		 WHERE status IN ('pending', 'running') AND updated_at < $1
		 RETURNING job_id`,
		cutoff, errorMessage, now,
	)
	if err != nil {
		return nil, fmt.Errorf("mark stale article jobs: %w", err)
	}
	defer rows.Close()

	var events []*domain.ArticleJobEvent
	for rows.Next() {
		event := &domain.ArticleJobEvent{
			EventType: domain.ArticleJobEventTypeInvalid,
			Subject:   "article.timeout",
			Error:     errorMessage,
			Payload: json.RawMessage(fmt.Sprintf(
				`{"schema_version":%q,"status":"failed","error":%q,"ts":%q}`,
				domain.ArticleGeneratorSchemaVersion,
				errorMessage,
				now.UTC().Format(time.RFC3339),
			)),
		}
		if err := rows.Scan(&event.JobID); err != nil {
			return nil, fmt.Errorf("scan stale article job: %w", err)
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate stale article jobs: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close stale article job rows: %w", err)
	}
	for _, event := range events {
		var payload any
		if len(event.Payload) > 0 {
			payload = []byte(event.Payload)
		}
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO article_job_events (job_id, event_type, subject, payload_json, error)
			 VALUES ($1, $2, $3, $4, $5) RETURNING id, created_at`,
			event.JobID, event.EventType, event.Subject, payload, event.Error,
		).Scan(&event.ID, &event.CreatedAt); err != nil {
			return nil, fmt.Errorf("insert stale article job event: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit stale article jobs: %w", err)
	}
	return events, nil
}

type articleJobScanner interface {
	Scan(dest ...any) error
}

func scanArticleJob(scanner articleJobScanner) (*domain.ArticleJob, error) {
	job := &domain.ArticleJob{}
	var articleID sql.NullInt64
	var articleSlug sql.NullString
	var slugSuggestion sql.NullString
	var briefSummary []byte
	var reviewScorecard []byte
	var createdBy sql.NullInt64
	var finishedAt sql.NullTime
	if err := scanner.Scan(
		&job.JobID,
		&job.Topic,
		&job.Category,
		&job.Language,
		&job.Instructions,
		&job.Status,
		&job.CurrentStep,
		&job.ProgressPct,
		&job.Error,
		&articleID,
		&articleSlug,
		&slugSuggestion,
		&briefSummary,
		&reviewScorecard,
		&createdBy,
		&job.CreatedAt,
		&job.UpdatedAt,
		&finishedAt,
	); err != nil {
		return nil, err
	}
	if articleID.Valid {
		id := uint(articleID.Int64)
		job.ArticleID = &id
	}
	if articleSlug.Valid {
		job.ArticleSlug = articleSlug.String
	}
	if slugSuggestion.Valid {
		job.SlugSuggestion = slugSuggestion.String
	}
	if len(briefSummary) > 0 && json.Valid(briefSummary) {
		var summary domain.ArticleBriefSummary
		if err := json.Unmarshal(briefSummary, &summary); err == nil {
			job.BriefSummary = &summary
		}
	}
	if len(reviewScorecard) > 0 && json.Valid(reviewScorecard) {
		var review domain.ArticleReviewScorecard
		if err := json.Unmarshal(reviewScorecard, &review); err == nil {
			job.Review = &review
		}
	}
	if createdBy.Valid {
		id := uint(createdBy.Int64)
		job.CreatedByUserID = &id
	}
	if finishedAt.Valid {
		job.FinishedAt = &finishedAt.Time
	}
	return job, nil
}

func marshalBriefSummary(summary *domain.ArticleBriefSummary) (any, error) {
	if summary == nil {
		return nil, nil
	}
	data, err := json.Marshal(summary)
	if err != nil {
		return nil, fmt.Errorf("marshal article job brief summary: %w", err)
	}
	return data, nil
}

func marshalReviewScorecard(review *domain.ArticleReviewScorecard) (any, error) {
	if review == nil {
		return nil, nil
	}
	data, err := json.Marshal(review)
	if err != nil {
		return nil, fmt.Errorf("marshal article job review scorecard: %w", err)
	}
	return data, nil
}

func scanArticleJobEvent(scanner articleJobScanner) (*domain.ArticleJobEvent, error) {
	event := &domain.ArticleJobEvent{}
	var jobID sql.NullString
	var payload []byte
	if err := scanner.Scan(&event.ID, &jobID, &event.EventType, &event.Subject, &payload, &event.Error, &event.CreatedAt); err != nil {
		return nil, fmt.Errorf("scan article job event: %w", err)
	}
	if jobID.Valid {
		event.JobID = jobID.String
	}
	if json.Valid(payload) {
		event.Payload = append(json.RawMessage(nil), payload...)
	} else {
		event.Payload = json.RawMessage(`{}`)
	}
	return event, nil
}
