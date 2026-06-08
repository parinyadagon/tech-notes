# Tech Notes

Tech Notes is a full-stack personal blog and portfolio application. It combines
a public Next.js site with a Go API for content management, authentication,
projects, article series, user administration, and optional AI article
generation through NATS JetStream.

## Stack

- Frontend: Next.js App Router, React, TypeScript, Tailwind CSS, shadcn-style UI
  primitives, Vitest, and Testing Library.
- Backend: Go, Echo, validator, zap logging, and clean/hexagonal-style package
  boundaries.
- Database: PostgreSQL by default, with MySQL repository and migration support.
- Queue: optional NATS JetStream integration for external article generation
  workers.
- Deployment: backend Docker image, GHCR, split Docker Compose services for
  PostgreSQL, NATS, and Caddy proxy.

## Features

- Public blog homepage with pagination and search.
- Article detail pages with Markdown rendering, syntax highlighting, SEO
  metadata, Open Graph images, and view tracking.
- Series pages for grouped articles.
- Project portfolio pages with published/draft visibility.
- Secure dashboard for articles, series, projects, article generation jobs, and
  users.
- Role-based access control for `admin` and `author` users.
- Session-based authentication with secure HTTP middleware and rate limits.
- Automatic database migrations on backend startup.
- Optional article generator workflow using NATS, server-sent events, and job
  progress tracking.

## Repository Layout

```text
cmd/                    Go entrypoints: API server, seed CLI, user CLI
config/                 Environment loading, database connections, migrations
internal/core/          Domain models, ports, and application services
internal/adapters/      HTTP handlers, middleware, DB adapters, NATS adapter
migrations/             PostgreSQL and MySQL migration sets
frontend/               Next.js application
deploy/                 Docker Compose files and VPS deployment docs
docs/                   CI/CD and article generator documentation
utils/                  Shared backend helpers
```

For more backend details, see [BACKEND_STRUCTURE.md](BACKEND_STRUCTURE.md).

## Prerequisites

- Go 1.26.3 or the version declared in [go.mod](go.mod).
- Node.js 24 and npm for the frontend.
- PostgreSQL for the default local setup.
- Docker, optional but useful for PostgreSQL and NATS.

## Local Development

### 1. Configure the backend

Copy the example backend environment file:

```bash
cp .env.example .env
```

Edit `.env` so the `DB_*` values match your local database. PostgreSQL is the
default:

```env
DB_DRIVER=postgres
DB_USER=blog_user
DB_PASSWORD=blog_password
DB_HOST=127.0.0.1
DB_PORT=5432
DB_NAME=tech_notes
DB_SSLMODE=disable
PORT=8080
CORS_ORIGIN=http://localhost:3000
```

If you use the provided PostgreSQL Compose file:

```bash
docker network create tech-notes-net
cd deploy/postgres
cp .env.postgres.example .env
docker compose --env-file .env -f docker-compose.postgres.yml up -d
cd ../..
```

Make sure `POSTGRES_DB`, `POSTGRES_USER`, and `POSTGRES_PASSWORD` in
`deploy/postgres/.env` match `DB_NAME`, `DB_USER`, and `DB_PASSWORD` in the root
`.env`.

### 2. Run the backend

```bash
go run ./cmd
```

The backend runs pending migrations automatically, then starts the API server on
`http://localhost:8080`.

Health check:

```bash
curl http://localhost:8080/api/health
```

Create an initial admin user:

```bash
go run ./cmd/seed -email admin@example.com -password "change-me" -username admin -role admin
```

### 3. Configure and run the frontend

Create `frontend/.env.local`:

```env
API_URL=http://localhost:8080
NEXT_PUBLIC_SITE_URL=http://localhost:3000
```

Start the Next.js app:

```bash
cd frontend
npm ci
npm run dev
```

Open `http://localhost:3000`. The secure dashboard is available through the
login flow and redirects to `/secure/articles` after authentication.

## Useful Commands

Backend:

```bash
go test ./cmd/... ./config/... ./internal/... ./mocks/... ./utils/...
go vet ./cmd/... ./config/... ./internal/... ./mocks/... ./utils/...
make test-backend
```

Frontend:

```bash
cd frontend
npm run lint
npm run test:run
npm run build
```

User operations:

```bash
go run ./cmd/user reset-password -email admin@example.com
```

## API Overview

Main backend routes are grouped under `/api`:

- `GET /api/health`
- `/api/auth` for login, logout, and current user.
- `/api/articles` for public and secure article workflows.
- `/api/series` for public and secure article series.
- `/api/projects` for portfolio projects.
- `/api/users` for admin-only user management.
- `/api/article-jobs` for article generator jobs and SSE events.

## Article Generator

The article generator is disabled by default. It requires PostgreSQL and NATS
JetStream.

Enable it only when NATS and the external worker are available:

```env
ARTICLE_GENERATOR_ENABLED=true
NATS_URL=nats://127.0.0.1:4222
NATS_STREAM=ARTICLE
NATS_USER=blogx
NATS_PASSWORD=change-me-local-only
```

Start local NATS from the repo root:

```bash
docker compose -f docker-compose.nats.yml --env-file .env up -d
```

The worker is intentionally outside this repository. See:

- [docs/article-generator-contract.md](docs/article-generator-contract.md)
- [docs/article-generator-operations.md](docs/article-generator-operations.md)

## Deployment

The backend is built with [Dockerfile.backend](Dockerfile.backend). GitHub
Actions test, build, push the image to GHCR, and deploy to a VPS when changes
land on `main`.

Deployment docs:

- [deploy/README.backend.md](deploy/README.backend.md)
- [deploy/README.md](deploy/README.md)
- [docs/ci-cd-ghcr-vps.md](docs/ci-cd-ghcr-vps.md)

Production environment notes:

- Set `NODE_ENV=production`.
- Set `ARTICLE_VIEW_SALT` to a long random secret.
- Set `DB_SSLMODE` explicitly for PostgreSQL.
- Set `CORS_ORIGIN` to the public frontend origin.
- Keep PostgreSQL and NATS private; expose the API through the reverse proxy.

## CI

Configured workflows:

- Backend CI: tests, vet, and backend image build.
- Backend deploy: GHCR build/push and VPS deployment.
- Frontend CI: install, lint, test, and build from `frontend/`.
