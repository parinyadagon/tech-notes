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
- article.progress.*
- article.done.*
```

Worker permissions can be narrow:

```text
subscribe: article.generate
publish:   article.progress.*, article.done.*
```

## Schema Version

All messages use:

```json
{
  "schema_version": "article-generator.v1"
}
```

Unknown fields are ignored. Missing required fields fail validation. Breaking
changes must use a new schema version instead of silently changing v1.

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

Supported languages are `en`, `th`, and `both`.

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
- The job `category` may be added as a visible tag by Go.
