# Tech Notes

Tech Notes is my personal software blog and portfolio. I built it with Next.js,
Go, and PostgreSQL to publish Markdown articles, organize them into series, and
share my projects. A dashboard lets me manage drafts and publish content.

[Visit Tech Notes](https://tech-notes.parinx.dev/)

![Tech Notes homepage showing the article search and a published post](docs/tech-notes-home.png)

## Features

- Search published articles and read Markdown with syntax-highlighted code blocks.
- Browse article series and portfolio projects.
- Manage articles, series, and projects in the dashboard, with separate admin
  and author roles.

## Quick start

You need Git, Go 1.26.3 or later, Node.js 24 with npm, and Docker with Docker
Compose. If you already have a local PostgreSQL server, you can use it instead
of Docker.

### 1. Set up PostgreSQL

Clone the repository and copy the backend environment file.

```sh
git clone https://github.com/parinyadagon/tech-notes.git
cd tech-notes
cp .env.example .env
```

If you use an existing PostgreSQL server, create a database and set the `DB_*`
values in the root `.env` to match it. Then continue to step 2.

To use Docker, copy the PostgreSQL environment file.

```sh
cp deploy/postgres/.env.postgres.example deploy/postgres/.env
```

Set `POSTGRES_PASSWORD` in `deploy/postgres/.env` to the same value as
`DB_PASSWORD` in the root `.env`. The example passwords differ. If you change
the database name or user, keep `POSTGRES_DB` and `POSTGRES_USER` in sync with
`DB_NAME` and `DB_USER`.

Create the Docker network once. If `tech-notes-net` already exists, skip the
first command.

```sh
docker network create tech-notes-net
docker compose --env-file deploy/postgres/.env -f deploy/postgres/docker-compose.postgres.yml up -d --wait
```

### 2. Start the Go API

From the repository root, run the API and leave it running.

```sh
go run ./cmd
```

The API applies pending database migrations on startup. Open the
[health endpoint](http://localhost:8080/api/health) and check that both
`service` and `database` report `ok`.

### 3. Start the Next.js frontend

Open a second terminal at the repository root.

```sh
cd frontend
cp .env.example .env.local
npm ci
npm run dev
```

Open the [local site](http://localhost:3000). Articles and projects appear
after you publish them from the dashboard.

### 4. Create a local admin account

To try the dashboard, open another terminal at the repository root and run the
command below. Replace the sample password with a password for your local
account.

```sh
go run ./cmd/seed -email admin@example.com -password "replace-with-a-local-password" -username admin -role admin
```

Open the [local sign-in page](http://localhost:3000/login) and sign in with the
email and password you used above.

## Layout and checks

- [`frontend/`](frontend/) contains the Next.js site and dashboard.
- [`cmd/`](cmd/) contains the Go API and command-line tools.
- [`internal/`](internal/) contains the application services, HTTP handlers, and
  database adapters. See the [backend structure](BACKEND_STRUCTURE.md) for details.

Run the backend tests and static checks from the repository root.

```sh
go test ./cmd/... ./config/... ./internal/... ./mocks/... ./utils/...
go vet ./cmd/... ./config/... ./internal/... ./mocks/... ./utils/...
```

Run the frontend checks from `frontend/` after `npm ci`.

```sh
npm run lint
npm run test:run
npm run build
```

## Deployment

The backend runs as a Docker container. See the [VPS setup guide](deploy/README.md)
for PostgreSQL and Caddy, the [backend deployment guide](deploy/README.backend.md)
for the API container, and the [CI/CD guide](docs/ci-cd-ghcr-vps.md) for GitHub
Actions and GHCR.
