# AI Configuration Management

This document is the source of truth for the Personal BlogX side of Article
Generator model and API-key management. The worker implementation is described
in the [Article Generator runtime configuration document](https://github.com/parinyadagon/article_generator/blob/main/docs/article-generator-runtime-config-plan.md).

## Scope

Admins manage credential profiles and the fixed agent registry from
`/secure/ai-configuration`:

```text
suggestion, brief, researcher, outline, writer, editor, reviewer, seo
```

Each agent stores a credential profile reference, model, temperature,
reasoning (`off | low | medium | high`), request timeout, and retry count.
`publisher` is excluded because it does not call an LLM.

The MVP has no credential deletion, revoke, archive, audit log, version
history, rollback, automatic fallback, or dynamic agent creation/deletion.

## Storage and encryption

PostgreSQL migration `000018` creates:

- `ai_credential_profiles`: name, immutable provider, AES-GCM ciphertext,
  nonce, last four API-key characters, and timestamps.
- `ai_agent_configs`: one row per fixed agent with validated model parameters
  and a restrictive credential foreign key.

There is no MySQL migration. API keys use AES-256-GCM with a base64-encoded
32-byte master key from `AI_CONFIG_ENCRYPTION_KEY`. Credential ID and provider
are Additional Authenticated Data. Browser DTOs contain only a masked key.

## Test-before-save

Candidate test sessions live in backend memory for ten minutes. They are
single-use and bound to the admin, target, test type, and candidate hash.
Credential tests authenticate only the changed key. Agent tests verify the
credential, model, and complete parameter set with a minimal prompt.

Go sends Core NATS request/reply on `article.config.test`; this subject is not
part of the `ARTICLE` JetStream stream. The NATS message contains only the test
ID and type. After a passed result, Save consumes the test session exactly
once. Changing a UI field clears the passed state and requires another test.

## APIs

Admin-only endpoints are under `/api/ai-config` and enforce admin role in Go,
Next.js page access, and Server Actions. They support listing/testing/creating,
renaming and key replacement for credentials, plus listing/testing/saving
agent configs. There is no DELETE endpoint.

Worker-only endpoints are outside `/api`:

```text
GET /internal/article-generator/llm-config
GET /internal/article-generator/config-tests/:test_id
```

They require `Authorization: Bearer <ARTICLE_CONFIG_SERVICE_TOKEN>`, accept
only loopback/private source addresses, return `Cache-Control: no-store`, and
must not log request headers or response bodies. Go and the worker share the
private Docker network `tech-notes-net`; the production URL is
`http://backend:8080`. Use HTTPS if the services move to different hosts.

The runtime endpoint returns `AI_CONFIG_INCOMPLETE` until all eight agents are
configured. A successful response is normalized `article-config.v1` with a
credential map and agent references, so one credential is not duplicated for
every agent.

## Runtime behavior

Go keeps the existing `article.generate`, progress, done, suggestion, and
cancel contracts unchanged; config and API keys are never added to those
messages. The worker fetches config after acquiring capacity, uses one
in-memory snapshot for the execution, and fetches again for every new job or
suggestion. Saving a config therefore affects new work immediately but never
mutates a running job.

If the Internal API is unavailable, generation fails closed and is retried by
JetStream; suggestions return a safe error. There is no env fallback and no
reuse of another job's snapshot.

## Deployment settings

Personal BlogX backend:

```env
AI_CONFIG_ENCRYPTION_KEY=<base64-encoded 32-byte key>
ARTICLE_CONFIG_SERVICE_TOKEN=<long random shared token>
ARTICLE_CONFIG_TEST_TIMEOUT=60s
```

Deploy migration/backend/UI first, deploy the dual-mode worker in env mode,
configure and test all agents, then switch the worker to BlogX mode. The same
service token must be present on both services.
