# Backend Agent Notes

## Stack And Entry Points

- Language/module: Go module `tech-notes`.
- HTTP framework: Echo.
- Logging: zap via `internal/logging`.
- Database access: `database/sql` with PostgreSQL through pgx and MySQL through
  go-sql-driver/mysql.
- Migrations: golang-migrate with driver-specific folders under `migrations/`.
- Main server entrypoint: `cmd/main.go`.
- User operations CLI: `cmd/user`.
- Seed helper: `cmd/seed`.

`cmd/main.go` loads configuration, runs migrations, opens the database, chooses
repository adapters, builds core services, and starts the Echo server with
graceful shutdown.

## Layering Rules

Preserve the dependency direction:

```text
HTTP handlers and middleware
  -> core ports and services
    -> domain types
  -> driven adapters through port interfaces
```

- `internal/core/domain` contains entities, DTOs, constants, and domain errors.
- `internal/core/port` defines service and repository interfaces.
- `internal/core/service` owns business rules and authorization-sensitive
  behavior such as content ownership checks.
- `internal/adapters/driving/http` owns route wiring, request parsing, response
  helpers, auth middleware, and HTTP-specific validation.
- `internal/adapters/driven/postgres` and `internal/adapters/driven/mysql` own
  SQL and driver-specific persistence behavior.
Do not import Echo or SQL driver packages into `internal/core`.

## Configuration

Configuration is loaded by `config.Load()` from environment variables, with
`.env` loaded for local development. Use `.env.example` for safe examples.

Important backend variables:

- `DB_DRIVER`: `postgres` by default; `mysql` is also accepted.
- `DB_USER`, `DB_PASSWORD`, `DB_HOST`, `DB_PORT`, `DB_NAME`: split DB config
  values used to build the DSN.
- `DB_SSLMODE`: required in production for PostgreSQL; defaults to `disable` in
  development.
- `PORT`: backend HTTP port, default `8080`.
- `CORS_ORIGIN`: frontend origin, default `http://localhost:3000`.
- `NODE_ENV`: controls production/development behavior.
- `ARTICLE_VIEW_SALT`: required in production.

Never document or commit real `.env` secret values.

## Databases And Migrations

Migration folders are driver-specific:

```text
migrations/postgres/
migrations/mysql/
```

When adding a schema change for shared content functionality, update both
drivers and keep repository behavior aligned. Add or update focused repository
tests when persistence behavior changes.

## Routes And Auth Model

Routes are wired in `internal/adapters/driving/http/router.go` under `/api`.

Important route groups:

- `/api/health`: service and database health.
- `/api/auth`: login, logout, current user.
- `/api/articles`: public article reads, secure article reads, writes, view
  recording, series assignment.
- `/api/series`: public and secure series operations.
- `/api/projects`: public and secure project operations.
- `/api/users`: admin-only user management.

Roles:

- `admin`: full user management and content capabilities.
- `author`: content capability with ownership restrictions enforced in services.

Public article/project/series list endpoints return published content. Secure
endpoints require authentication and content roles.

## Middleware And Security

The Echo router configures:

- request logging;
- panic recovery;
- secure headers;
- 1 MB request body limit;
- CORS for the configured frontend origin;
- login and write rate limits;
- session-cookie auth;
- role-based route guards.

When changing handlers, keep response shapes consistent with existing
`httphelper` behavior and tests.

## Backend Verification

Use these checks from the repository root:

```powershell
go test ./cmd/... ./config/... ./internal/... ./mocks/... ./utils/...
go vet ./cmd/... ./config/... ./internal/... ./mocks/... ./utils/...
```

`make test-backend` runs the backend test package list from the Makefile.

For deployment-sensitive changes, also consider:

```powershell
docker build -f Dockerfile.backend -t tech-notes-backend:local .
```
