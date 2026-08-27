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

PostgreSQL deployment compose files live under `deploy/postgres/`. The split
compose services share the `tech-notes-net` Docker network in deployment-style
setups:

```bash
docker network create tech-notes-net
```

## Environment Reference

Backend:

- `DB_DRIVER=postgres` is the documented default.
- `DB_SSLMODE=disable` is acceptable for local or private Docker-network
  PostgreSQL; production must set it explicitly.
- `ARTICLE_VIEW_SALT` is required in production.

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

## Health Checks

Backend health:

```text
GET /api/health
```

## Operational Safety

- Keep databases on private networks.
- Do not expose PostgreSQL publicly.
- Do not log secrets or session credentials.
