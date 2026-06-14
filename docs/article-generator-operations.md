# Article Generator Operations

This runbook is for running the Go blog backend with the external Python article
generator in production-style local or server environments.

## Components

```text
Dashboard -> Go API -> NATS ARTICLE -> Python worker
Dashboard <- SSE/DB <- Go API <- NATS progress/done <- Python worker
Dashboard -> Go API -> NATS article.suggest request/reply -> Python worker
Dashboard -> Go API -> NATS article.suggest.cancel.* -> Python worker
```

The browser never connects to NATS directly.

## Required Go Environment

```env
ARTICLE_GENERATOR_ENABLED=true
ARTICLE_JOB_STALE_AFTER=30m
ARTICLE_JOB_SWEEP_INTERVAL=1m
ARTICLE_BRIEF_SUGGESTION_TIMEOUT=45s
NATS_URL=nats://nats:4222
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

## VPS Startup

Create the shared private Docker network once:

```bash
docker network create tech-notes-net
```

Start NATS:

```bash
cd /home/g/tech-notes/deploy/nats
cp .env.nats.example .env
docker compose --env-file .env -f docker-compose.nats.yml up -d
```

Use these backend env values:

```env
ARTICLE_GENERATOR_ENABLED=true
NATS_URL=nats://nats:4222
NATS_STREAM=ARTICLE
NATS_USER=blogx
NATS_PASSWORD=<same-as-nats-env>
```

The Python worker must connect to the same NATS server and credentials. If the
worker runs as a container, attach it to `tech-notes-net`. If it runs directly
on the VPS host, use `NATS_URL=nats://127.0.0.1:4222`.

Brief suggestions use the core NATS subject `article.suggest` with a short
request/reply timeout. Go defaults to `45s`, configurable with
`ARTICLE_BRIEF_SUGGESTION_TIMEOUT`; use a longer value such as `60s` or `90s`
for slower providers. Go includes a transient `request_id` so canceled or timed
out suggestion requests can publish `article.suggest.cancel.{request_id}`.
Suggestions and their cancel messages are not persisted in PostgreSQL or
JetStream.

When the frontend is deployed to Vercel with Fluid Compute disabled, keep
`ARTICLE_BRIEF_SUGGESTION_TIMEOUT` at `45s` or lower. The Next.js suggestions
proxy route sets `maxDuration = 60`, so a longer backend timeout can be cut off
by Vercel before Go receives the worker reply.

## GitHub Actions

This repo includes `Deploy Article Generator NATS`, which deploys only the NATS
JetStream runtime used by the article generator.

The workflow expects the same VPS secrets as backend deploy:

```text
VPS_HOST
VPS_USER
VPS_SSH_KEY
BACKEND_DEPLOY_PATH
```

The VPS must have this file with production NATS credentials:

```text
<BACKEND_DEPLOY_PATH>/deploy/nats/.env
```

The workflow copies `deploy/nats/docker-compose.nats.yml` and
`deploy/nats/nats-server.conf` to the VPS, starts NATS, and checks
`http://127.0.0.1:8222/healthz`.

The Python worker is not deployed by this repo. Deploy it from the worker repo
or run it on the VPS with the same `NATS_URL`, `NATS_USER`, and `NATS_PASSWORD`.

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

Users can cancel pending/running jobs from the dashboard. Cancel marks the job as
failed with:

```text
article generation canceled
```

Go marks the job failed first, records a local cancel event, and then publishes
`article.cancel.{job_id}` to the `ARTICLE` JetStream stream best-effort. The
worker records the job as canceled and signals any active pipeline cancellation
token. This prevents queued canceled jobs from starting and stops running jobs
before the next worker step. A provider request already in flight may still run
until the SDK call returns, but the worker will not continue to the next LLM
step. If the cancel publish fails or a worker done event arrives late, Go keeps
the terminal canceled job and does not save a generated draft.

Users can also cancel a brief suggestion request while the dashboard is waiting
for options. The browser aborts the same-origin request, Next forwards that
signal to Go, and Go publishes `article.suggest.cancel.{request_id}` if it stops
waiting for the worker. This prevents suggestion work from starting when the
cancel arrives first and stops it at the next worker checkpoint when it is
already running.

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
- Go backend and NATS share `tech-notes-net` when running in Docker.
- NATS data is persisted with the `nats-data` volume or equivalent storage.
- Worker SQLite state is persisted in the worker deployment.
- `GET /api/health` returns healthy after deployment.
- A test job reaches `completed` and creates a draft article.
- A test brief suggestion request returns 3-5 options or gracefully falls back
  to manual form entry.
- A canceled brief suggestion request clears the dashboard loading state and
  does not show stale options if the worker replies late.
- A stopped worker causes stale jobs to fail after the configured timeout.
