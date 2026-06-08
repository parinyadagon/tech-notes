# Backend Structure

```text
blogg/ (Backend)
|-- cmd/
|   |-- main.go                 # Entry point, migration runner, wiring/DI
|   |-- user/                   # User operations CLI, e.g. password reset
|   `-- seed/                   # Admin/user seeding helper
|
|-- config/
|   |-- config.go               # Loads env variables, including DB_DRIVER
|   `-- connection.go           # Opens MySQL/PostgreSQL pools and runs migrations
|
|-- docs/
|   |-- article-generator-contract.md
|   `-- article-generator-operations.md
|
|-- migrations/
|   |-- mysql/                  # MySQL migration set
|   `-- postgres/               # PostgreSQL migration set
|
|-- internal/
|   |-- core/                   # Business logic (framework-agnostic)
|   |   |-- domain/             # Entities, DTOs, domain errors
|   |   |-- port/               # Service and repository interfaces
|   |   `-- service/            # Use cases
|   |
|   `-- adapters/
|       |-- driving/http/       # Echo routes, handlers, middleware, response helpers
|       `-- driven/             # Outbound adapters selected in cmd/main.go
|           |-- articlequeue/    # NATS JetStream adapter for article generation
|           |-- mysql/          # MySQL repository adapter
|           |   |-- auth_repository.go
|           |   |-- article_repository.go
|           |   |-- category_repository.go
|           |   |-- project_repository.go
|           |   `-- series_repository.go
|           `-- postgres/       # PostgreSQL repository adapter
|               |-- auth_repository.go
|               |-- article_repository.go
|               |-- category_repository.go
|               |-- project_repository.go
|               `-- series_repository.go
|
|-- mocks/                      # Auto-generated mocks
`-- utils/                      # Shared helpers
```

## Database Setup

PostgreSQL is the default documented setup:

```env
DB_DRIVER=postgres
DB_USER=blog_user
DB_PASSWORD=blog_password
DB_HOST=127.0.0.1
DB_PORT=5432
DB_NAME=tech_notes
DB_SSLMODE=disable
```

MySQL remains supported:

```env
DB_DRIVER=mysql
DB_USER=blog_user
DB_PASSWORD=blog_password
DB_HOST=127.0.0.1
DB_PORT=3306
DB_NAME=tech_notes
```

The app always builds the database connection string from split `DB_*` values. If `DB_DRIVER` is omitted, PostgreSQL is used by default.

## Dependency Flow

```text
HTTP handlers (driving)
    -> Services (core) via port interfaces
        -> MySQL or PostgreSQL repository adapter (driven)
            -> Matching migrations/driver
```

Dependencies point inward: `core/` only knows domain types and port interfaces. Database selection happens in `cmd/main.go` and `config/`; database-specific SQL stays inside `internal/adapters/driven/mysql/` or `internal/adapters/driven/postgres/`.

## Article Generator Docs

- [docs/article-generator-contract.md](docs/article-generator-contract.md) defines the versioned NATS message contract shared with the Python worker.
- [docs/article-generator-operations.md](docs/article-generator-operations.md) covers local startup, health checks, timeout behavior, and production notes.
