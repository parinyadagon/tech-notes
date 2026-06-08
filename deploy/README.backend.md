# Backend VPS Deploy

This folder is backend-only. It does not manage Postgres, NATS, Caddy, Nginx,
or the article worker.

Expected VPS layout:

```text
/opt/tech-notes
```

Postgres and NATS JetStream must already be reachable from the VPS. The
frontend is deployed separately to Vercel.

Create the shared Docker network once if Postgres is managed by this repo's
split compose files:

```bash
docker network create tech-notes-net
```

## Environment

```bash
cd /opt/tech-notes/deploy
cp .env.backend.example .env
```

Fill real values in `.env`.

Use `ARTICLE_GENERATOR_ENABLED=false` for the first backend deploy. Turn it on
only after NATS is reachable and the worker is ready.

## Run

```bash
docker compose --env-file .env -f docker-compose.backend.yml pull backend
docker compose --env-file .env -f docker-compose.backend.yml up -d backend
```

The container binds to `BACKEND_BIND` and should sit behind your VPS reverse
proxy for `api.tech-notes.parinx.dev`.

## Health Check

```bash
curl http://127.0.0.1:8080/api/health
curl https://api.tech-notes.parinx.dev/api/health
```

## Reset User Password

The backend image includes a user operations CLI that connects to the same
database as the running backend. It can be used while the backend service is
running; the reset invalidates that user's existing sessions.

From `/opt/tech-notes`:

```bash
docker compose --env-file deploy/.env -f deploy/docker-compose.backend.yml exec backend \
  /app/tech-notes-user reset-password -email admin@example.com
```

For non-interactive automation, pass the password with `-password`. Avoid this
for normal shell use because command history and process lists may expose it.

```bash
docker compose --env-file deploy/.env -f deploy/docker-compose.backend.yml exec backend \
  /app/tech-notes-user reset-password -email admin@example.com -password 'new-password-here'
```

## CI/CD

The GitHub Actions deploy workflow builds the backend image, pushes it to GitHub
Container Registry, then SSHes into the VPS and runs Docker Compose. The VPS
does not need a clone of this repository.

The workflow expects these repository secrets:

- `VPS_HOST`
- `VPS_USER`
- `VPS_SSH_KEY`
- `BACKEND_DEPLOY_PATH` such as `/opt/tech-notes`
- Optional for private GHCR packages: `GHCR_USERNAME` and `GHCR_TOKEN` with
  `read:packages`

The workflow updates `BACKEND_IMAGE` in `deploy/.env` to the commit image tag
and runs:

```bash
docker compose --env-file deploy/.env -f deploy/docker-compose.backend.yml pull backend
docker compose --env-file deploy/.env -f deploy/docker-compose.backend.yml up -d backend
```
