# Proposal

## Why

The application is a Next.js 16 monolith: React Server Components read the
database through Prisma, mutations are Server Actions, and Auth.js owns the
session. The owner wants the server rewritten in Go with a plain React
frontend, without changing what users, operators or the deployment see.

The Node runtime costs memory on a small VPS (two replicas capped at 512 Mi
with a 384 MB heap), and the framework couples rendering, data access and
authentication so tightly that none of them can be changed alone.

## What Changes

- **Server**: one Go binary (`ekartoteka`) replaces the Next.js server. It
  serves the JSON API, the session endpoints, the page
  guards (server-side redirects), the built SPA, the scheduled jobs and the
  migrations (`ekartoteka migrate`).
- **Frontend**: a React 19 single-page application built with Vite in `web/`.
  The existing components, styles, fonts, PDF documents and charts are kept;
  Server Components become client components that read the JSON API.
- **Data access**: Prisma is replaced by `pgx` with generated, typed SQL
  (`sqlc`). The schema is unchanged. Migrations are managed by goose, embedded
  in the binary; the first `ekartoteka migrate` adopts the existing Prisma
  history, so an existing database needs no manual step.
- **Mutations**: Server Actions become HTTP endpoints. **BREAKING** for
  anything that called the hashed Server Action IDs directly (nothing
  supported did). The public auth mutations keep their page paths
  (`POST /register`, `/forgot-password`, `/reset-password`, `/verify-email`),
  so the edge rate limits and trace names keep matching.
- **Sessions**: the application's own encrypted session cookie
  (`ekartoteka_session`) replaces the Auth.js one. **BREAKING**: everyone signs
  in once after the cutover, and the `NEXTAUTH_*` variable aliases are removed.
  `/api/auth/*` keeps the Google callback path registered with Google.
- **Email**: HTML and text bodies are rendered in Go from a theme and
  components, producing the markup the React Email components produced. A
  sender name with a quote or backslash is now escaped in the From header.
- **Settlement PDFs**: text extraction moves from PDF.js to a Go PDF engine.
- **Observability**: the OpenTelemetry Go SDK exports the same custom metrics,
  log records and span shapes. **BREAKING** for dashboards built on Node
  runtime metrics and on the `@opentelemetry/instrumentation-http` scope name.
- **Tooling**: Go toolchain, `golangci-lint`, Go tests; Vitest and ESLint stay
  for `web/`; Playwright stays for `e2e/`. The Docker image shrinks to a static
  binary.
- **Deployment**: the manifests in `atu-infrastructure` change the image, the
  migration job command and the Node-only settings. Environment variable names
  are kept.

### Non-goals

- No change to user-visible behaviour, copy, layout, URLs, access rules, email
  content or database schema. Defects of the old implementation (duplicate
  requests, malformed values, fail-open checks) are fixed rather than ported;
  each is listed in `defects-fixed.md`.
- No microservices: see `design.md` (Decision 1).
- No server-side rendering of page bodies. Page metadata (title, description,
  canonical, robots, Open Graph) is still rendered by the server.
- No new features, no dependency upgrades beyond what the move requires.
- No change to the Playwright specs' assertions. Only harness code that hooks
  into Next.js internals is adapted.

## Capabilities

### New Capabilities

None. The HTTP API contract is specified in `frontend-dto-boundaries`, which
already owns the server-to-browser data boundary.

### Modified Capabilities

- `tooling`: Go toolchain, build, lint and test commands, repository layout,
  the list of mutation endpoints that replaces the Server Action rule.
- `code-style`: Go conventions next to the TypeScript ones; layering rules
  restated for Go packages and for `web/`.
- `testing`: Go unit and integration tests, Vitest scope reduced to `web/`,
  E2E harness started from the Go binary.
- `db-migration`: migrations managed by goose through `ekartoteka migrate`;
  one-time adoption of the Prisma history.
- `authentication`: Server Action wording replaced by endpoints; the new
  session cookie and endpoints; registration signs the account in;
  server-side page guards for a client-rendered app.
- `frontend-dto-boundaries`: DTOs cross HTTP as JSON; error and result shapes.
- `observability`: Go SDK, instrumentation scope names, runtime metrics, log
  field names.
- `cron-jobs`: scheduler runs inside the Go process; claiming unchanged.
- `email-notifications`: templates rendered by Go; markup and text unchanged.
- `utility-settlements`: PDF text extraction engine.
- `system-health`, `public-seo`, `page-titles`, `performance-testing`,
  `visual-design`: implementation wording only, where a requirement names
  Next.js, Prisma or Server Components.

## Impact

- **Code**: `src/`, `prisma/`, `next.config.ts`, `src/proxy.ts`, the Prisma
  client and every Next.js, Auth.js and Node server dependency are removed.
  New: `cmd/`, `internal/`, `migrations/`, `web/`.
- **APIs**: existing `/api/**` routes keep paths, methods, status codes and
  bodies. New read endpoints replace Server Component data loading; new write
  endpoints replace Server Actions.
- **Dependencies**: Go modules (pgx, sqlc, go-jose, go-oidc, OpenTelemetry,
  go-mail, a PDF engine); `web/` keeps React, SWR, Tailwind, shadcn/ui,
  Recharts, dnd-kit, `@react-pdf/renderer` and gains Vite and a router.
- **Systems**: Docker image, `docker-compose*.yaml`, GitHub workflows, the
  `ekartoteka` and `ekartoteka-staging` manifests in `atu-infrastructure`, the
  Grafana dashboard, the k6 scripts.
- **Docs**: `README.md`, `docs/`, `AGENTS.md`, `openspec/config.yaml`.
