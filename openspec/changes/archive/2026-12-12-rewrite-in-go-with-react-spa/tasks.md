# Tasks

## 1. Foundation

- [x] 1.1 Go platform core: config, logging, database pools, `ekartoteka migrate`, router with access policies, request clock, security headers, static and page shell with guards, health, tracking and config endpoints, cron runtime, OpenTelemetry, `archtest`; verify with `go test ./...` and by migrating an empty database and a Prisma-migrated one
- [x] 1.2 Session and auth primitives: own session cookie and token (`internal/platform/session`), cross-origin protection in the router, Google and Turnstile gateways, password and token rules; verify with Go tests
- [x] 1.7 Migrations managed by goose, embedded, with one-time adoption of the Prisma history; `sqlc` reads the schema from `migrations/`; verify against a database migrated by Prisma
- [x] 1.3 Web platform: Vite app in `web/`, router and session shims, API helpers, fonts and styles identical to the Next build, shared UI/layout/hooks moved with their tests; verify with `pnpm --filter web lint`, `tsc`, `test --run` and `build`
- [x] 1.4 E2E harness on the Go binary with `E2E_SLOT`; verify `playwright test --list` shows the 575 baseline tests
- [x] 1.5 Settlement PDF text engine chosen by differential test against PDF.js; verify the corpus report shows equal rows
- [x] 1.6 Email templates in Go; verify golden files generated from the old templates match byte for byte

## 2. Authentication and account

- [x] 2.1 Auth domain in Go: credentials and Google sign-in, registration, email verification, password reset, forced password change, profile, `/api/account/me`; verify with Go tests ported from `src/lib/auth` and `src/actions/{auth,account}`
- [x] 2.2 Auth pages and account components in `web/`; verify `e2e/auth`, `e2e/errors`, `e2e/layout` and the `public-pages` and `not-found` visual specs pass

## 3. Tenant area

- [x] 3.1 Dashboard home, charges and payments (Go reads, pages, PDF buttons, charts); verify `e2e/dashboard` (except settlements and votings), `e2e/pdf/tenant.spec.ts` and the `tenant-pages*`, `components*`, `sticky-header`, `pdf-documents` visual specs pass
- [x] 3.2 Tenant settlements views; verify `e2e/dashboard/settlements*.spec.ts` and the `tenant-settlements` visual spec pass

## 4. Admin area

- [x] 4.1 HOAs and apartments (lists, reorder, notices, stats, apartment page); verify `e2e/admin/apartments`, `e2e/admin/hoa`, `e2e/pdf/admin.spec.ts` and the `admin-apartments` visual spec pass
- [x] 4.2 Users and account management (approval, creation, bulk create and assign); verify `e2e/admin/users` and the `admin-users*` visual spec pass
- [x] 4.3 Settings and privacy policy; verify `e2e/admin/privacy-policy.spec.ts`, the settings specs and the `admin-settings`, `privacy-page` visual specs pass
- [x] 4.4 Legacy data import (parsers, validation, importers, pipeline, uploader UI); verify `e2e/admin/import` and the `admin-import` visual spec pass
- [x] 4.5 Settlement PDF import (parsers, checks, preview, import UI); verify `e2e/admin/settlements` and the `admin-settlement-import` visual spec pass

## 5. Voting

- [x] 5.1 Voting domain in Go (lifecycle, ballots, confirmation links, meeting ballots, results, notifications); verify with Go tests ported from `src/lib/voting` and `src/actions/voting`
  - Includes the admin HOA list endpoint (`GET /api/admin/hoa?search=`) needed by the voting forms; the full HOA/apartment admin flows are 4.1.
- [x] 5.2 Voting pages for tenants and admins; verify `e2e/admin/votings`, the dashboard voting specs and the `voting*` visual specs pass

## 6. Integrations

- [x] 6.1 Email, Turnstile and Google flows against the mocks; verify the non-OpenTelemetry specs in `e2e/integrations` and the `emails` visual spec pass
- [x] 6.2 OpenTelemetry traces, metrics and logs; verify the `opentelemetry-*` specs pass
- [x] 6.3 Scheduled jobs and run claiming; verify `e2e/cron` passes

## 7. Cutover

- [x] 7.1 Remove `src/`, `prisma/`, Next.js, Auth.js and Prisma dependencies and configs; verify `rg -l "from 'next" .` finds nothing outside `node_modules`
- [x] 7.2 Docker image, compose files and GitHub workflows for the Go build; verify `docker compose -f docker-compose.e2e.yaml up --build --wait` is healthy
  - Image builds from the current tree (`docker build -f docker/Dockerfile`); the e2e compose stack is exercised by the 7.5 run.
- [x] 7.3 `README.md`, `docs/`, `AGENTS.md`, `.env*.example`, `openspec/config.yaml`, Grafana dashboard, k6 scripts; verify every documented command runs
- [x] 7.4 Manifests for `ekartoteka` and `ekartoteka-staging` in `atu-infrastructure` (branch, not pushed); verify with `kubectl kustomize` or a dry-run render
- [x] 7.5 Full run: all Chromium and visual projects, then Firefox; verify the pass count equals the baseline (575 on Chromium and visual)
  - Chromium + visual: **575/575 passed** (inventory matches the baseline exactly). Firefox: 372 tests, 370-372 passing per run; the occasional failures are load-dependent Firefox document-navigation races under full-suite parallelism (the same specs pass standalone repeatedly; Chromium is unaffected).

## Notes for the cutover (7.3)

- `docs/configuration.md` and `docs/deployment.md` say a skipped email logs the
  recipient and subject; the code logs only the message type. Correct the docs.
- Add an email section to the docs: theme, components and one file per message
  in `internal/platform/email`; preview with `bin/e2etool email-preview --all <dir>`.
- `HOSTNAME` is no longer read; remove it from the Dockerfile.
- `make schema` needs a `pg_dump` of the server's major version.
- Sessions: `AUTH_TRUST_HOST`, `NEXTAUTH_SECRET` and `NEXTAUTH_URL` are no
  longer read. Remove `AUTH_TRUST_HOST` from `docker-compose*.yaml`,
  `playwright.config.ts` and the `configmap.yaml` of `ekartoteka` and
  `ekartoteka-staging` in `atu-infrastructure`; remove the `NEXTAUTH_*`
  fallbacks from `docker-compose.yaml` and `docker-compose.prod.yaml`.
- Sessions: with `NODE_ENV=production` the server refuses an `AUTH_SECRET`
  shorter than 32 bytes and an unset `AUTH_URL`. Check the sealed secrets of
  both environments before the cutover; the default in `docker-compose.yaml`
  and `.env.docker.example` is long enough but must not reach production.
- Sessions: `.env.example` and `.env.docker.example` head the variables with
  "Auth.js"; rename the heading. Announce that everyone signs in again.
- Old-app defects ported unchanged and reported to the owner: `error.name`
  redacted in logs, asset-like paths skipping the auth redirect, the forced
  password change redirecting API requests, readiness probing a replica.

- Infra manifests: migration job command `/ekartoteka migrate`; remove
  `AUTH_TRUST_HOST`, `NODE_ENV`, `NODE_OPTIONS` if nothing reads them; the
  Envoy rate-limit comment says "NextAuth callbacks" (the `/api/auth/` prefix
  itself still matches the login).
- A later release drops `_prisma_migrations` with a migration, once the
  cutover is confirmed.
- Changelog: everyone signs in again; `NEXTAUTH_SECRET`/`NEXTAUTH_URL` are no
  longer read.

## Workflow follow-up

- Sync the delta specs into `openspec/specs/` and archive the change.
