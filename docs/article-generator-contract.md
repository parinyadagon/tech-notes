# Article Generator Contract

This is the boundary between the Go blog backend and the external Python article
generator. The systems are intentionally coupled only through NATS subjects and
versioned JSON payloads.

## Ownership

- Go owns the job lifecycle, PostgreSQL state, dashboard, SSE, and the
  `ARTICLE` JetStream stream.
- Python owns article generation only. It consumes commands and publishes
  progress/done events.
- Python must not access the Go database, dashboard, or source packages.
- Go must not import Python code or use Python domain objects.

## JetStream

Go creates and manages this stream:

```text
Stream: ARTICLE
Subjects:
- article.generate
- article.cancel.*
- article.progress.*
- article.done.*
```

Worker permissions can be narrow:

```text
subscribe: article.generate
subscribe: article.cancel.*
subscribe: article.suggest
subscribe: article.suggest.cancel.*
publish:   article.progress.*, article.done.*
```

`article.suggest` and `article.suggest.cancel.*` are core NATS subjects. They
are intentionally not part of the `ARTICLE` JetStream stream because
suggestions are transient UI prefill data, not durable draft-generation jobs.

## Schema Version

All messages use:

```json
{
  "schema_version": "article-generator.v1"
}
```

Unknown fields are ignored. Missing required fields fail validation. Breaking
changes must use a new schema version instead of silently changing v1.

## Suggest Briefs Request/Reply

Go sends a core NATS request to `article.suggest` before creating an article
job. The default request timeout is 45 seconds and can be changed with
`ARTICLE_BRIEF_SUGGESTION_TIMEOUT`.

Request:

```json
{
  "schema_version": "article-generator.v1",
  "request_id": "018fd9c2-8b2d-7a20-9c09-6d6fbd5a2a11",
  "topic": "NATS worker for article generation",
  "language": "en",
  "limit": 5
}
```

Required fields:

- `schema_version`
- `request_id`
- `topic`
- `language`

`request_id` is a transient request identifier used only for cancellation. It
must match `[A-Za-z0-9_-]{1,80}`. `limit` is optional. Go defaults it to `5` and
clamps it to `3..5`. Dashboard-supported languages are `en` and `th`.

Python replies on the request inbox:

```json
{
  "schema_version": "article-generator.v1",
  "suggestions": [
    {
      "title": "Production workflow",
      "topic": "Building a production-ready NATS article generator",
      "category": "backend",
      "language": "en",
      "instructions": "Audience: backend engineers\nTone: practical...",
      "tags": ["nats", "go", "backend"],
      "reason": "Best for a practical implementation guide.",
      "audience": "backend engineers",
      "reader_level": "intermediate",
      "mood": "confident, practical",
      "tone": "clear, technically aware",
      "depth": "practical",
      "outline_style": "how_to",
      "content_goal": "teach",
      "seo_intent": "informational",
      "special_format": ["checklist"]
    }
  ],
  "error": ""
}
```

Go validates and normalizes the reply before returning it to the dashboard:

- uses at most 5 suggestions
- requires at least 3 valid suggestions after filtering
- requires `topic`, `category`, `language`, and `instructions` on each option
- requires option `language` to match the requested language
- trims strings and limits UI-only arrays such as `tags` and `special_format`

Suggestions are not stored in the Go database. The selected option only becomes
durable after the user creates an article generation job.

## Cancel Suggest Briefs

If the dashboard user cancels a suggestion request, or if Go stops waiting for
the request/reply response, Go publishes a transient core NATS message to
`article.suggest.cancel.{request_id}`:

```json
{
  "schema_version": "article-generator.v1",
  "request_id": "018fd9c2-8b2d-7a20-9c09-6d6fbd5a2a11",
  "reason": "article brief suggestion canceled",
  "ts": "2026-06-13T08:10:00Z"
}
```

Python keeps a short in-memory cancellation token for the `request_id`. If the
suggestion request has not started model work yet, the worker skips it. If the
provider HTTP call is already in flight, the worker stops at the next
cancellation checkpoint after that call returns and does not publish usable
suggestions.

## Cancel Job

Dashboard users can cancel their own pending/running jobs through the Go API:

```text
POST /api/article-jobs/{job_id}/cancel
```

Admins can cancel any job. Authors can cancel only jobs they created. Cancelled
jobs are stored with the existing `failed` status and this error:

```text
article generation canceled
```

Go marks the job failed first, records a local cancel event, and then publishes
a best-effort durable JetStream cancellation command:

```json
{
  "schema_version": "article-generator.v1",
  "job_id": "018fd9c2-8b2d-7a20-9c09-6d6fbd5a2a11",
  "reason": "article generation canceled",
  "ts": "2026-06-13T06:30:00Z"
}
```

Python subscribes to `article.cancel.*`, stores a local canceled state for the
job, and signals any active pipeline token. If a provider request is already in
flight, the worker stops at the next cancellation checkpoint after that call
returns. If the cancellation publish fails or an in-flight worker later
publishes progress or done events for the same job, Go keeps the terminal job
state and does not save a generated draft.

## Generate Command

Go publishes to `article.generate`.

```json
{
  "schema_version": "article-generator.v1",
  "job_id": "018fd9c2-8b2d-7a20-9c09-6d6fbd5a2a11",
  "topic": "Building decoupled workers with JetStream",
  "category": "tech",
  "language": "en",
  "instructions": "Write for backend engineers."
}
```

Required fields:

- `schema_version`
- `job_id`
- `topic`
- `category`
- `language`

Optional fields:

- `instructions`

Dashboard-supported languages are `en` and `th`.

## Progress Event

Python publishes to `article.progress.{job_id}`.

```json
{
  "schema_version": "article-generator.v1",
  "job_id": "018fd9c2-8b2d-7a20-9c09-6d6fbd5a2a11",
  "language": "en",
  "step": "outline",
  "label": "Creating outline",
  "pct": 45,
  "ts": "2026-05-31T10:00:00Z"
}
```

Dashboard-friendly step names:

- `received`
- `brief`
- `research`
- `outline`
- `draft`
- `editing`
- `review`
- `metadata`
- `finalizing`

## Done Event

Python publishes to `article.done.{job_id}`.

Completed:

```json
{
  "schema_version": "article-generator.v1",
  "job_id": "018fd9c2-8b2d-7a20-9c09-6d6fbd5a2a11",
  "language": "en",
  "status": "completed",
  "markdown": "# Decoupled workers\n\nContent...",
  "title": "Decoupled Workers with JetStream",
  "description": "A practical guide to message contracts.",
  "keywords": ["nats", "jetstream"],
  "tags": ["go", "backend"],
  "date": "2026-05-31",
  "slug_suggestion": "decoupled-workers-with-jetstream",
  "brief_summary": {
    "audience": "backend engineers",
    "reader_level": "intermediate",
    "mood": "confident, practical, curious",
    "tone": "clear, technically aware, friendly but credible",
    "depth": "practical",
    "outline_style": "how_to",
    "content_goal": "teach",
    "seo_intent": "informational",
    "special_format": ["checklist"]
  },
  "review": {
    "status": "approved",
    "overall_score": 86,
    "scores": {
      "brief_alignment": 5,
      "factual_grounding": 4,
      "coverage_depth": 4,
      "readability_flow": 5,
      "structure": 4,
      "seo_readiness": 3
    },
    "blocking_reasons": [],
    "revision_actions": [],
    "verification_flags": [],
    "history": []
  },
  "output_path": "output/article.md",
  "error": "",
  "ts": "2026-05-31T10:05:00Z"
}
```

Failed:

```json
{
  "schema_version": "article-generator.v1",
  "job_id": "018fd9c2-8b2d-7a20-9c09-6d6fbd5a2a11",
  "language": "en",
  "status": "failed",
  "markdown": "",
  "title": "",
  "description": "",
  "keywords": [],
  "tags": [],
  "date": "",
  "slug_suggestion": "",
  "brief_summary": {},
  "review": {
    "status": "blocked",
    "overall_score": 58,
    "scores": {
      "brief_alignment": 4,
      "factual_grounding": 2,
      "coverage_depth": 3,
      "readability_flow": 4,
      "structure": 4,
      "seo_readiness": 3
    },
    "blocking_reasons": ["critical score(s) at blocking level: factual_grounding"],
    "revision_actions": [],
    "verification_flags": ["The statistics in the introduction need a source."]
  },
  "output_path": "",
  "error": "model validation failed",
  "ts": "2026-05-31T10:05:00Z"
}
```

If a bad generate message contains `job_id`, the worker publishes a failed done
event and acks the command. If `job_id` is missing, the worker logs and acks
without publishing a done event.

## Keywords vs Tags

- `tags` are visible blog tags. Go stores them in `tags/article_tags`, and the
  frontend shows them as chips.
- `keywords` are SEO metadata only. Go stores them on the article as
  `seo_keywords` and uses them for metadata/JSON-LD, but they are not displayed
  as visible tags.
- `slug_suggestion` is the preferred article slug. Go normalizes it before
  saving the generated draft, falls back to a title/topic-derived slug when it
  is empty, and appends a numeric suffix if the slug already exists.
- `brief_summary` is a compact review snapshot of the internal Article Brief.
  Go stores it on the article job for review, but it must not include the full
  brief object, internal constraints, or evidence packs.
- `review` is the AI quality gate scorecard. Go stores it on the article job
  and shows it in the dashboard so a human can inspect scores, warnings, and
  revision actions before publishing the generated draft.
- The job `category` may be added as a visible tag by Go.

## Managed LLM Configuration (`article-config.v1`)

Generation/progress/done messages never contain model configuration or
credentials. The worker fetches a normalized runtime snapshot from:

```text
GET /internal/article-generator/llm-config
GET /internal/article-generator/config-tests/:test_id
Authorization: Bearer <ARTICLE_CONFIG_SERVICE_TOKEN>
Cache-Control: no-store
```

The runtime response contains a credential map and agent entries that refer to
credential IDs. It must contain exactly `suggestion`, `brief`, `researcher`,
`outline`, `writer`, `editor`, `reviewer`, and `seo`; otherwise Go returns
`AI_CONFIG_INCOMPLETE`. API keys must not appear in NATS, JetStream, browser
responses, logs, SQLite, or output files.

## Configuration Test Request/Reply

`article.config.test` is Core NATS request/reply and is intentionally not an
`ARTICLE` JetStream subject.

```json
{
  "schema_version": "article-config.v1",
  "test_id": "018fd9c2-8b2d-7a20-9c09-6d6fbd5a2a11",
  "test_type": "credential"
}
```

```json
{
  "schema_version": "article-config.v1",
  "test_id": "018fd9c2-8b2d-7a20-9c09-6d6fbd5a2a11",
  "status": "passed",
  "error_code": "",
  "error": ""
}
```

`test_type` is `credential` or `agent`. The worker uses `test_id` to fetch the
single-use candidate from the Internal API; NATS carries no secret.
