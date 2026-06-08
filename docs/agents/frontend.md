# Frontend Agent Notes

## Stack And Entry Points

- Framework: Next.js 16 with App Router.
- React: 19.
- Language: TypeScript with strict mode.
- Styling: Tailwind CSS 4 and shadcn-style components.
- Icons: lucide-react.
- Tests: Vitest, jsdom, Testing Library, user-event.
- Package manager: npm with `package-lock.json`.

Important files:

- `frontend/app/layout.tsx`: root layout.
- `frontend/app/page.tsx`: public home page.
- `frontend/app/secure/`: authenticated dashboard routes.
- `frontend/lib/api.server.ts`: server-side backend API client and shared API
  types.
- `frontend/app/actions/`: server actions for mutations and auth flows.
- `frontend/components/`: shared public and UI components.
- `frontend/proxy.ts`: security headers and CSP.

## Required Next.js Caution

`frontend/AGENTS.md` warns that this is not the older Next.js API surface agents
may remember. Before changing framework-sensitive code, read the relevant guide
from `frontend/node_modules/next/dist/docs/` if dependencies are installed.

This matters for App Router, metadata, route handlers, proxy/middleware naming,
server actions, caching, and cookies.

## Data Flow

Normal data access flows through server-side code:

```text
Page or server action
  -> frontend/lib/api.server.ts
    -> Go backend API
      -> JSON response
```

Rules:

- Do not import `frontend/lib/api.server.ts` into client components.
- Authenticated server calls forward the `session_id` cookie from
  `next/headers`.
- Public reads use `auth: false` and can opt into Next revalidation.
- Server actions handle form validation, backend errors, redirects, cookies, and
  action toasts.
- Browser-facing route handlers under `frontend/app/api/` should stay thin and
  preserve existing backend contract assumptions.

## Routes

Public routes include:

- `/`
- `/about`
- `/articles/[slug]`
- `/articles/[slug]/preview`
- `/series`
- `/series/[slug]`
- `/projects`
- `/projects/[name]`

Secure routes include:

- `/secure/articles`
- `/secure/articles/new`
- `/secure/articles/[slug]`
- `/secure/articles/[slug]/preview`
- `/secure/series`
- `/secure/series/new`
- `/secure/series/[slug]`
- `/secure/projects`
- `/secure/projects/new`
- `/secure/projects/[name]`
- `/secure/users`
- `/secure/users/new`
- `/secure/users/[id]`
- `/secure/article-jobs`
- `/secure/article-jobs/[job_id]`

`/secure` redirects to `/secure/articles`.

## UI And Component Conventions

- Reuse existing components before adding new primitives.
- Keep shadcn-style UI in `frontend/components/ui`.
- Use lucide icons where an icon is appropriate.
- Keep form behavior consistent with existing server actions and action toasts.
- Keep public pages cache-friendly where possible; secure dashboard pages should
  avoid caching authenticated data.
- Preserve existing CSP behavior in `frontend/proxy.ts` when adding external
  connections or assets.

## Environment

Important frontend variables:

- `API_URL`: server-side URL for the Go backend; defaults to
  `http://localhost:8080`.
- `NEXT_PUBLIC_SITE_URL`: site URL used by frontend metadata helpers; defaults
  to `https://parinx.dev`.

Use local `.env.local` or deployment environment settings. Do not commit secret
or environment-specific values.

## Frontend Verification

Run from `frontend/`:

```powershell
npm ci
npm run lint
npm run test:run
npm run build
npm run dev
```

For UI changes, inspect the affected page in a browser after starting the dev
server. For form flows, prefer Testing Library coverage when practical and
manual verification for routing, redirects, cookies, and visual states.
