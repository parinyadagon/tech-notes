# Article Generator Production Notes

## NATS

- Run NATS on a private network that only the Go backend and article worker can reach.
- Use `docker-compose.nats.yml` only as a local/dev baseline; production must replace `NATS_PASSWORD`.
- Keep client port `4222` behind a firewall and do not expose monitoring port `8222` publicly.
- Go owns the `ARTICLE` JetStream stream and ensures these subjects exist:
  - `article.generate`
  - `article.progress.*`
  - `article.done.*`

## Go Backend

Required production env:

```env
ARTICLE_GENERATOR_ENABLED=true
ARTICLE_JOB_STALE_AFTER=30m
ARTICLE_JOB_SWEEP_INTERVAL=1m
NATS_URL=nats://<private-nats-host>:4222
NATS_STREAM=ARTICLE
NATS_USER=<secret-user>
NATS_PASSWORD=<secret-password>
```

Health check:

```text
GET /api/health
```

When the article generator is enabled, health checks database connectivity and the NATS `ARTICLE` stream.

## Worker

- Use the same NATS credentials as the Go backend or a narrower user with permissions for:
  - subscribe: `article.generate`
  - publish: `article.progress.*`, `article.done.*`
- Persist worker state outside the container so duplicate redelivery remains safe after restart.
