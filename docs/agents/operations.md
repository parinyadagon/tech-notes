# Operations Agent Notes

## Local Development

Backend from the repository root:

```powershell
go run ./cmd
```

Frontend from `frontend/`:

```powershell
npm run dev
```

The backend defaults to port `8080`; the frontend defaults to port `3000`.
Default CORS allows `http://localhost:3000`.

Use `.env.example` as the safe reference for local backend variables. Do not
copy values from a real `.env` into documentation or commits.

## Local Services

NATS for article generator testing:

```powershell
docker compose -f docker-compose.nats.yml --env-file .env up -d
```

PostgreSQL deployment compose files live under `deploy/postgres/`. The split
compose services share the `tech-notes-net` Docker network in deployment-style
setups:

```bash
docker network create tech-notes-net
```

For full article generator integration, the Go backend and Python worker must
connect to the same NATS runtime. Do not start a second independent NATS server
from the worker repository during integration testing.

## Environment Reference

Backend:

- `DB_DRIVER=postgres` is the documented default.
- `DB_SSLMODE=disable` is acceptable for local or private Docker-network
  PostgreSQL; production must set it explicitly.
- `ARTICLE_VIEW_SALT` is required in production.
- `ARTICLE_GENERATOR_ENABLED=false` is safest until NATS and the worker are
  ready.
- `NATS_URL`, `NATS_STREAM`, `NATS_USER`, and `NATS_PASSWORD` must match the
  NATS service and Python worker.

Frontend:

- `API_URL` points server-side frontend code at the backend API.
- `NEXT_PUBLIC_SITE_URL` controls site URL metadata.

## CI

Backend CI runs on pull requests touching backend paths:

```text
go test ./cmd/... ./config/... ./internal/... ./mocks/... ./utils/...
go vet ./cmd/... ./config/... ./internal/... ./mocks/... ./utils/...
docker build -f Dockerfile.backend -t tech-notes-backend:ci .
```

Frontend CI runs on frontend changes:

```text
npm ci
npm run lint
npm run test:run
npm run build
```

Workflow files:

- `.github/workflows/backend-ci.yml`
- `.github/workflows/backend-deploy.yml`
- `.github/workflows/frontend-ci.yml`

## Deployment

Backend deployment builds a Docker image, pushes it to GitHub Container
Registry, SSHes into the VPS, updates `BACKEND_IMAGE`, pulls the image, starts
the backend compose service, and checks `/api/health`.

The backend deploy expects these GitHub secrets:

- `VPS_HOST`
- `VPS_USER`
- `VPS_SSH_KEY`
- `BACKEND_DEPLOY_PATH`
- Optional for private GHCR packages: `GHCR_USERNAME`, `GHCR_TOKEN`

The frontend is deployed separately, likely through Vercel based on the existing
docs and frontend workflow.

Detailed runbooks:

- `deploy/README.md`
- `deploy/README.backend.md`
- `docs/ci-cd-ghcr-vps.md`
- `docs/article-generator-operations.md`

## Health Checks

Backend health:

```text
GET /api/health
```

When the article generator is enabled, health should include database and
article generator status. The article generator health check verifies NATS
reachability and that the configured stream exists.

## Operational Safety

- Keep databases and NATS on private networks.
- Do not expose PostgreSQL, NATS client port `4222`, or NATS monitoring port
  `8222` publicly.
- Use non-default NATS credentials outside local development.
- Do not log secrets, provider keys, or full generated markdown payloads.
- Start with `ARTICLE_GENERATOR_ENABLED=false` for first backend deploys, then
  enable after NATS and the worker are confirmed healthy.

