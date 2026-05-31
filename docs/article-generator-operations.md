# Article Generator Operations

This runbook is for running the Go blog backend with the external Python article
generator in production-style local or server environments.

## Components

```text
Dashboard -> Go API -> NATS ARTICLE -> Python worker
Dashboard <- SSE/DB <- Go API <- NATS progress/done <- Python worker
```

The browser never connects to NATS directly.

## Required Go Environment

```env
ARTICLE_GENERATOR_ENABLED=true
ARTICLE_JOB_STALE_AFTER=30m
ARTICLE_JOB_SWEEP_INTERVAL=1m
NATS_URL=nats://127.0.0.1:4222
NATS_STREAM=ARTICLE
NATS_USER=blogx
NATS_PASSWORD=change-me-local-only
```

Change `NATS_PASSWORD` outside local development.

## Local Startup

Start NATS from the Go repo:

```powershell
docker compose -f docker-compose.nats.yml --env-file .env up -d
```

Start the Go backend:

```powershell
go run ./cmd
```

Start the frontend:

```powershell
cd frontend
npm run dev
```

Start the Python worker from the worker repo:

```powershell
uv run python nats_worker.py
```

Do not start a second NATS container from the worker repo when testing the full
integration. Go and Python must connect to the same NATS runtime.

## Health Checks

```text
GET /api/health
```

When the generator is enabled, the response should report:

```json
{
  "status": {
    "service": "ok",
    "database": "ok",
    "article_generator": "ok"
  }
}
```

The article generator health check verifies that NATS is reachable and the
`ARTICLE` stream exists.

## Timeout Behavior

Go marks old `pending` or `running` jobs as failed when `updated_at` is older
than `ARTICLE_JOB_STALE_AFTER`. The sweeper runs every
`ARTICLE_JOB_SWEEP_INTERVAL`.

The timeout error is:

```text
article generation timed out
```

The timeout is also recorded in `article_job_events` so the dashboard timeline
can show why the job failed.

## Security

- Run NATS on a private network.
- Do not expose port `4222` to the public internet.
- Do not expose monitoring port `8222` publicly.
- Use non-default `NATS_USER` and `NATS_PASSWORD` in production.
- Do not log secrets, provider API keys, or full markdown payloads.

## Production Checklist

- `ARTICLE_GENERATOR_ENABLED=true` only where NATS is available.
- Go backend and Python worker use the same NATS credentials.
- NATS data is persisted with the `nats-data` volume or equivalent storage.
- Worker SQLite state is persisted in the worker deployment.
- `GET /api/health` returns healthy after deployment.
- A test job reaches `completed` and creates a draft article.
- A stopped worker causes stale jobs to fail after the configured timeout.
