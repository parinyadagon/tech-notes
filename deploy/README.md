# Separate VPS Services

These compose files are intentionally split. Run only the services you want to
manage on this VPS.

## PostgreSQL

Create the shared private Docker network once before starting Postgres and the
backend:

```bash
docker network create tech-notes-net
```

```bash
cd deploy/postgres
cp .env.postgres.example .env
docker compose --env-file .env -f docker-compose.postgres.yml up -d
```

Use these backend env values when backend runs on the same VPS:

```env
DB_HOST=postgres
DB_PORT=5432
DB_SSLMODE=disable
```

If backend runs outside Docker on the same VPS, use `DB_HOST=127.0.0.1`.

### Connect From Navicat

Keep PostgreSQL private with:

```env
POSTGRES_BIND=127.0.0.1:5432
```

Do not open port `5432` publicly. In Navicat, create a PostgreSQL connection
and enable SSH Tunnel.

General tab:

```text
Host: 127.0.0.1
Port: 5432
Database: tech_notes
User Name: blog_user
Password: <DB_PASSWORD>
```

SSH tab:

```text
Use SSH Tunnel: enabled
SSH Host: <VPS_PUBLIC_IP>
SSH Port: 22
Username: <VPS_USER>
Authentication: Password or Private Key
```

With SSH Tunnel enabled, `127.0.0.1:5432` means localhost on the VPS side, not
the local machine.

## NATS JetStream

```bash
cd deploy/nats
cp .env.nats.example .env
docker compose --env-file .env -f docker-compose.nats.yml up -d
```

Use these backend/worker env values when they run on the same VPS:

```env
NATS_URL=nats://host.docker.internal:4222
NATS_USER=blogx
NATS_PASSWORD=<same-as-nats-env>
NATS_STREAM=ARTICLE
```

If backend/worker run outside Docker on the same VPS, use
`NATS_URL=nats://127.0.0.1:4222`.

## Reverse Proxy

```bash
cd deploy/proxy
cp .env.proxy.example .env
docker compose --env-file .env -f docker-compose.proxy.yml up -d
```

Default proxy config:

```env
API_DOMAIN=api.tech-notes.parinx.dev
BACKEND_UPSTREAM=host.docker.internal:8080
```

If the backend container publishes to `127.0.0.1:8080`, this works as-is. If
backend is on another host/container network, set `BACKEND_UPSTREAM` to that
address.
