# Agent Guide

This file is the entrypoint for coding agents working in this repository. It is
intentionally concise; detailed guidance is split under `docs/agents/`.

## Read First

- `docs/agents/project-overview.md` explains the product shape, repo layout, and
  main domains.
- `docs/agents/backend.md` explains the Go API, ports/adapters structure,
  database support, migrations, auth rules, and article generator integration.
- `docs/agents/frontend.md` explains the Next.js frontend, server actions, API
  client, public/admin routes, UI conventions, and frontend checks.
- `docs/agents/operations.md` explains local startup, environment variables,
  CI/CD, deployment, Postgres, and NATS.
- `frontend/AGENTS.md` contains a strict warning for frontend work: this project
  uses a newer Next.js version, so read the relevant local Next.js docs before
  changing framework-sensitive code.

## Project At A Glance

This repository contains a personal blog and portfolio app:

- Backend: Go module `tech-notes`, Echo HTTP server, hexagonal-style
  ports/adapters, PostgreSQL by default, MySQL still supported for the main
  content domains.
- Frontend: Next.js 16, React 19, App Router, server actions, server-side API
  client, shadcn-style UI components, Vitest and Testing Library.
- Content domains: auth/users, articles, tags, series, projects, article views,
  and article generator jobs.
- Article generator: optional PostgreSQL + NATS JetStream integration with an
  external Python worker. The browser never connects to NATS directly.

## Common Commands

Backend commands from the repository root:

```powershell
go test ./cmd/... ./config/... ./internal/... ./mocks/... ./utils/...
go vet ./cmd/... ./config/... ./internal/... ./mocks/... ./utils/...
go run ./cmd
make test-backend
```

Frontend commands from `frontend/`:

```powershell
npm ci
npm run lint
npm run test:run
npm run build
npm run dev
```

Local NATS for the article generator:

```powershell
docker compose -f docker-compose.nats.yml --env-file .env up -d
```

## Working Rules

- Keep changes scoped to the requested behavior. Do not refactor unrelated
  backend, frontend, deployment, or documentation areas.
- Do not commit secrets. Use `.env.example` and deploy example files as the
  source of safe configuration values.
- Treat `.env` as local state. Do not copy its real values into docs, tests, or
  generated examples.
- Preserve the backend dependency direction: `internal/core` defines domain
  types, ports, and services; adapters depend on core, not the other way around.
- When adding shared schema changes, update matching migrations and repositories
  for both PostgreSQL and MySQL unless the feature is explicitly PostgreSQL-only.
- Article generator jobs are PostgreSQL-only. Do not enable them for MySQL.
- Frontend server-side API code belongs in server-only modules such as
  `frontend/lib/api.server.ts`; do not import it from client components.
- For UI work, follow the existing component style and verify with browser-level
  checks when behavior or layout changes.
- For docs-only work, keep Markdown links relative and verify that new links are
  readable from the repository root.

## Verification Checklist

- Backend changed: run backend tests and `go vet`; consider a Docker build when
  deployment files or startup wiring changed.
- Frontend changed: run `npm run lint`, `npm run test:run`, and `npm run build`
  from `frontend/`.
- UI changed: run the app and inspect the relevant local page in a browser.
- Database changed: add compatible migrations, repository updates, and focused
  tests for the affected driver(s).
- Article generator changed: verify the NATS contract docs and health behavior.
- Documentation changed: read the edited Markdown files and run
  `git status --short` to confirm only intended files changed.

