# Project Overview

## Purpose

This repository powers a personal technical blog and portfolio site. It includes
public pages for articles, series, projects, and profile content, plus a secure
dashboard for managing users and content.

The system is split into a Go backend API and a Next.js frontend:

```text
Browser
  -> Next.js frontend
    -> server actions and server-side API client
      -> Go HTTP API
        -> core services
          -> PostgreSQL or MySQL repositories
          -> optional NATS JetStream article generator queue
```

## Repository Map

```text
cmd/                         Go backend entrypoints
config/                      Environment loading, DSN construction, DB setup
internal/core/               Domain types, ports, and services
internal/adapters/driving/   Echo HTTP handlers, routes, middleware
internal/adapters/driven/    Database and queue adapters
migrations/                  PostgreSQL and MySQL migration sets
frontend/                    Next.js app
docs/                        Operational and integration docs
deploy/                      Docker Compose deployment files
mocks/                       Generated backend mocks
utils/                       Shared backend helpers
```

## Main Domains

- Auth and users: session-cookie login, admin and author roles, user management.
- Articles: public published article pages plus secure draft/published editing.
- Tags: visible article categorization.
- Series: ordered article collections with public and secure views.
- Projects: portfolio project entries with draft/published state.
- Article views: privacy-preserving view counting using a configured salt.
- Article jobs: optional NATS-backed article generation workflow.

## Architecture Notes

- Backend code follows a hexagonal-style layout. Business rules live in
  `internal/core`; HTTP, SQL, and queue details live in adapters.
- PostgreSQL is the default database. MySQL remains supported for the main
  content domains.
- Article generator jobs require PostgreSQL because the job tables exist only in
  the PostgreSQL migration set.
- The frontend does not call the backend directly from browser components for
  normal data operations. It uses server-side helpers and server actions.
- Secure frontend pages live under `/secure`; public content is available under
  routes such as `/articles`, `/series`, and `/projects`.

## Useful Existing Docs

- `BACKEND_STRUCTURE.md` documents the backend tree and dependency flow.
- `docs/article-generator-contract.md` defines the NATS message contract shared
  with the external Python worker.
- `docs/article-generator-operations.md` covers local and production-style
  article generator operations.
- `docs/ci-cd-ghcr-vps.md` summarizes backend CI/CD and VPS deployment.
- `deploy/README.md` and `deploy/README.backend.md` cover split service
  deployment.
- `frontend/README.md` contains basic frontend commands and test notes.

## Agent Orientation

When starting a task, first identify which boundary it touches:

- Backend behavior or API contract: inspect `internal/core`, the relevant HTTP
  handler, repository adapter(s), and migrations.
- Frontend behavior: inspect the route/page, server action, API client helper,
  and component tests.
- Operations: inspect `deploy/`, `.github/workflows/`, `.env.example`, and the
  relevant runbook in `docs/`.
- Article generator: inspect both service code and the contract/operations docs
  before changing message schemas or job lifecycle behavior.

