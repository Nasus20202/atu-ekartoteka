# Design

## Context

See `proposal.md` for motivation. Constraints that shape the approach:

- Behaviour must not change. The measure is the Playwright suite: 575 tests
  pass on the Next.js build (Chromium functional, admin, mobile, integrations
  and both visual projects), including 164 committed screenshots compared at a
  1 % pixel tolerance.
- The old code is the specification. It stays in `src/` until the cutover, so
  every port can be read against it, and it is removed in the last step.
- Production runs two replicas on one VPS with one PostgreSQL cluster (primary
  plus replica), behind Envoy Gateway with rate limits keyed on request paths.
- The database schema and data, the environment variable names, the health
  endpoints and port 3000 are part of the deployment contract. The session
  format and the migration tool are not: the owner allows both to change.

## Goals / Non-Goals

**Goals**

- Same behaviour, URLs, markup and styles; same database; same environment.
- A cutover that needs no data conversion and signs nobody out.
- A rollback that is a single image change.
- Server code that is checked at compile time against the schema and against
  the types the browser uses.

**Non-Goals**

- Server-side rendering of page bodies, microservices, new features, schema
  changes, replacing shadcn/ui, SWR, Recharts or `@react-pdf/renderer`.

## Decisions

### 1. One Go binary, modular inside (no microservices)

The workload is small, the imports are single transactions that touch
apartments, charges, payments and settlements together, and the scheduled jobs
already coordinate through a table. Splitting services would add network hops
and partial-failure handling with nothing to scale independently.

Domains are isolated as Go packages with enforced import rules (Decision 3), so
one can be extracted later. The first candidate would be the import pipeline,
which is the only CPU-heavy, long-running work.

Alternative considered: an API service plus a static file server (nginx). It
doubles the deployment for no gain: the page guards need the session, so the
Go server must see page requests anyway.

### 2. Repository layout

```
cmd/ekartoteka/          main: serve | migrate | routes
cmd/e2etool/             test-only helpers for the E2E suite (not shipped in the image)
internal/platform/...    config, logging, database, http, session, otel, email, cron, clock
internal/<domain>/       admin, apartments, auth, charges, hoa, legacyimport, payments,
                         privacy, settings, settlements, users, voting
migrations/              SQL migrations (moved from prisma/migrations, unchanged)
web/                     Vite + React SPA (own package.json, pnpm workspace member)
e2e/                     Playwright (root package.json)
```

`src/` and `prisma/` are deleted at the cutover.

### 3. Go package structure and layering

Each domain package keeps the folders of the TypeScript slice, as sub-packages:

| Package                          | Holds                                       | May import                               |
| -------------------------------- | ------------------------------------------- | ---------------------------------------- |
| `internal/<d>` (root)            | models, pure rules, constants, DTOs         | `internal/shared`, other domain roots    |
| `internal/<d>/parse`, `validate` | pure parsing and checks                     | domain roots, `shared`                   |
| `internal/<d>/store`             | SQL: `queries.sql`, generated code, mappers | domain roots, `platform/database`        |
| `internal/<d>/usecase`           | entry points returning a typed result       | roots, stores, gateways, `platform`      |
| `internal/<d>/httpapi`           | handlers: decode, call one use case, encode | usecase, store (reads), `platform/httpx` |
| `internal/<d>/gateway`           | external services                           | `platform`                               |

Rules, enforced by `internal/archtest`:

- Only `store` packages and `platform/database` import `pgx`.
- Domain roots import nothing from `platform` except `platform/clock`.
- `httpapi` never imports another domain's `httpapi`.
- SQL lives only in `store` packages and in `migrations/`. All filtering,
  sorting, pagination and aggregation is done in SQL, never on loaded rows.
- Files stay under 200 lines of code (tests excepted). Generated code excepted.

Tests are `_test.go` files next to the code (Go convention replaces
`__tests__/`). Every ported module ports its test cases.

### 4. Database access

- `pgx/v5` pools: one writer (`DATABASE_URL`) and zero or more readers
  (`DATABASE_REPLICA_URLS`, round robin). Stores take a `database.DB` with
  `Reader()` and `Writer()`. Reads use the reader unless they follow a write in
  the same use case or run inside a transaction, where they use the writer. This
  is what the Prisma replica extension and `$primary()` did.
- `DATABASE_POOL_MAX` and `DATABASE_POOL_CONNECTION_TIMEOUT_MS` keep their
  meaning. The Prisma-only `?schema=` URL parameter is accepted and mapped to
  `search_path`.
- Static queries are written in `store/queries.sql` and compiled by `sqlc`
  (`store/sqlc.yaml` per domain, schema from `internal/platform/database/schema.sql`,
  which a test keeps equal to the migrated database). Dynamic filters (admin
  user and apartment lists) are built with positional parameters in the same
  package.
- Money is `shopspring/decimal`, serialised as the string `Decimal.toString()`
  produced. Timestamps are serialised as `2006-01-02T15:04:05.000Z`.
- IDs stay cuid strings, generated in Go.

Alternatives: an ORM (GORM, ent, bun) hides the SQL the behaviour depends on
(collation, ordering, `ON CONFLICT`), and cannot be diffed against the Prisma
queries. Hand-written `pgx` scanning is unchecked.

### 5. Migrations

Migrations are managed by goose (`github.com/pressly/goose/v3`), not by
Prisma. The SQL files live in `migrations/<timestamp>_<name>.sql` in goose
format, converted one to one from the Prisma directories (the timestamp is the
goose version), and are embedded in the binary. Each file keeps the Prisma
script byte for byte between `-- +goose StatementBegin` and `StatementEnd`, so
it runs as one batch in one transaction, as Prisma ran it; `make migration
NAME=` writes new files the same way. `ekartoteka migrate` applies what is
pending under goose's PostgreSQL session lock and also holds the advisory lock
Prisma took, so a run of the previous image and a run of this one exclude each
other. `ekartoteka migrate status` lists the state without changing anything.
`RUN_MIGRATIONS_ON_STARTUP=true` runs `migrate` before `serve`. The history is
`goose_db_version`.

Adoption of an existing database happens once, inside `ekartoteka migrate`: a
database that has `_prisma_migrations` and no goose history gets every
finished Prisma migration recorded as the applied goose version of the same
timestamp. A rolled-back row does not count (that migration was applied again,
or goose applies it). An unfinished or unknown Prisma row stops the run with a
message, and nothing is recorded. A database with tables but neither history
is refused. `_prisma_migrations` is left in place for
this release, so the previous image can still be deployed until the first new
migration; a later migration drops it.

`sqlc` reads the schema from `migrations/`, so there is no separate schema
dump to keep in step. No tables or columns are added by this change.

### 6. HTTP surface

**Kept as is** (paths, methods, status codes, bodies): every route under
`/api/admin/**`, `/api/config/**`, `/api/health/**`, `/api/setup/check`,
`/api/tracking`, `robots.txt`, the favicon.

**Sessions** are the application's own (CONTRACTS.md, "Session"): a small
encrypted token in the `ekartoteka_session` cookie carrying the account ID and
`mustChangePassword`, with endpoints under `/api/auth/` (`session`, `login`,
`logout`, `google`, `callback/google`). The owner accepted that everyone signs
in again after the cutover, so nothing of Auth.js is emulated: no CSRF-token
endpoint (cross-origin unsafe requests are refused by the router, and the
cookie is `SameSite=Lax`), no provider list, no chunked cookies, no
`NEXTAUTH_*` aliases. Registration signs the new account in itself instead of
handing the browser a grant for a second request. The Google redirect URI and
the `POST /api/auth/` rate-limit prefix are unchanged.

**Public auth mutations** keep the path of their page: `POST /register`,
`POST /forgot-password`, `POST /reset-password`, `POST /verify-email`, with a
JSON body. The Envoy rate limit rules and the `POST /register` span name match
without change.

**Former Server Actions** become resource endpoints under `/api/`. Outcome
mapping:

| Use case result | Status | Body                                            |
| --------------- | ------ | ----------------------------------------------- |
| ok              | 200    | the data                                        |
| `invalid`       | 400    | `{ "error": "...", "code": "invalid" }`         |
| anonymous       | 401    | `{ "error": "...", "code": "unauthenticated" }` |
| not allowed     | 403    | `{ "error": "...", "code": "forbidden" }`       |
| `not-found`     | 404    | `{ "error": "...", "code": "not-found" }`       |
| `failed`        | 500    | `{ "error": "...", "code": "failed" }`          |

The browser client turns a response back into the `ActionResult` the
components already handle, so their logic and messages do not change. The
public auth mutations answer 200 with the result object for every outcome, as
the actions did, so a status code never reveals whether an account exists.

**New reads** replace Server Component data loading: one `GET /api/...`
endpoint per former Suspense section or shared loader, returning the DTO the
section received. `GET /api/account/me` returns the caller as the database
sees them (`id`, `role`, `status`, `emailVerified`, `mustChangePassword`,
`name`, `email`) for the client-side guards and the navbar.

**Access policy**: a route is registered with `Public`, `User` or `Admin`; the
router refuses a route without one. `User` answers 401 to anonymous callers;
`Admin` answers 401 and 403 with the existing Polish messages and reads the
role and status from the database on every request. This replaces the
`require-api-auth-guard` and `require-action-auth-guard` lint rules; a test
lists every route with its policy (`ekartoteka routes`).

**Fixed date**: with `E2E_ALLOW_FIXED_NOW=true`, the `x-e2e-fixed-now` header
sets the request clock (`platform/clock`), as `getRequestNow` did.

### 7. Page requests

For `GET` and `HEAD` requests that are not `/api/**` or an asset, the server
runs the same decisions as `src/proxy.ts` and the page guards, in this order,
and answers `307` where they redirect:

1. `mustChangePassword` in the session token and a path outside the allowlist
   -> `/change-password`. A signed-in user without the flag on
   `/change-password` -> `/dashboard`. (This rule also applies to API paths, as
   the proxy did.)
2. No session on `/dashboard/**` or `/admin/**` -> `/login?callbackUrl=<path+query>`.
3. `/admin` for any signed-in caller -> `/admin/apartments` (before the admin
   check, as today).
4. `/admin/**` for a caller who is not an approved admin -> `/dashboard`.
5. Tenant pages that need an approved account, and
   `/dashboard/settlements` -> the default apartment, as the pages do today.

Which pages answer with a real `307` and which redirect only in the browser
was measured on the old app and is recorded per route in `routes.json`
(`server`). `/` is one of the latter: it answers 200 and the SPA redirects by
role, as the streamed page did.

Otherwise it serves `index.html` with the head rendered for the route: title,
description, robots, canonical, Open Graph and Twitter tags from the table
that mirrors `PAGE_TITLES` and `PUBLIC_PAGES`. An unknown path gets the shell
with status 404. The route table is generated from the SPA's route manifest,
and a test fails when they differ.

The SPA repeats the guards on client-side navigation (it has no server round
trip there) using `/api/account/me`; the server stays the authority because
every API call is checked.

Security headers and the CSP are set on every response with the values of
`src/proxy.ts` and `security-headers.ts`.

Hashed assets are served from `/assets/` with a one year immutable cache;
`index.html` is `no-cache`. During a rolling update a browser can hold an old
shell: a failed chunk load reloads the page once (`vite:preloadError`).

### 8. Frontend

- Vite, React 19, React Router (data router, lazy routes), Tailwind v4, SWR.
  The route tree mirrors `src/app/` one to one, including layouts, `not-found`
  and `error` boundaries.
- `web/src/` keeps the folder layout of `src/` (`components/<feature>`,
  `hooks`, `lib/<domain>/{dto,rules,types}`, `lib/shared`). Server-only folders
  (`queries`, `mutations`, `use-cases`, `gateways`, `importers`, `jobs`) do not
  exist there.
- `web/src/platform/router` exports `Link`, `useRouter`, `usePathname`,
  `useSearchParams`, `useParams`, `redirect` and `notFound` with the signatures
  the components use today, on top of React Router. `router.refresh()`
  revalidates every SWR key, which is what it did for server data.
- An async Server Component becomes a client component that calls
  `useApi(path)` (SWR with `suspense: true`). Pages keep their `<Suspense>`
  boundaries and skeletons, so loading states and the reveal animation are the
  same.
- `web/src/platform/session` provides `useSession`, `signIn`,
  `signInWithGoogle` and `signOut` against `/api/auth/*`.
- `web/src/platform/api` has `fetchJson`, `jsonPoster` and `callAction`, which
  returns `ActionResult<T>`.
- Fonts: the same Geist and Geist Mono variable files and `@font-face` rules
  (including the size-adjusted fallback) that `next/font` generated, so text
  metrics are identical.
- Presentation logic that is already a pure function (chart series, period
  totals, formatting) stays in TypeScript. Anything that decides what a user
  may see (tenant scoping, the history window, account status) is done in Go.
- API types are generated from the Go DTO structs (`tygo`) into
  `web/src/api/gen/<domain>.ts`; the hand-written DTO types are replaced by
  them or checked against them by the compiler.

Alternative considered: keeping Next.js as a static export. It still needs the
Next toolchain, cannot express the guards, and is not the React frontend that
was asked for.

### 9. Email

`internal/platform/email` keeps the structure the React Email code had, so a
message is edited where its content is, not in a block of HTML:

- `theme.go`: the design tokens (colours, radii, fonts, sizes, spacing) and
  the named styles built from them, a port of `email-theme.ts`. A test keeps
  the colours equal to the website tokens in `globals.css`.
- Components (layout, paragraph, note, action button, details box): structure
  only; every style comes from the theme and is serialised by one function.
- One file per message, composed from the components: copy, links and data,
  no markup.

The output equals what React Email rendered: golden files generated once from
the old templates are compared byte for byte (subject, HTML and text), so a
change to the theme or a component shows up as a reviewed golden diff.
`e2etool email-preview` prints one message for the visual test and can write
every message with sample data to a folder for viewing in a browser.

Two defects of the old service are fixed with the port, at the owner's
request: a sender name containing `"` or `\` is escaped in the From header,
and the unused `localhost` fallback for `SMTP_HOST` is removed (an empty host
means "do not send", as documented).

### 10. Settlement PDFs

Text extraction is behind `settlements/parse.PageReader`, returning the same
`{x, y, width, height, text}` items per page. The parsers above it are ported
unchanged. The engine is chosen by a spike that compares candidates with
PDF.js on a corpus (the fixture printouts plus documents from other
producers); no cgo is preferred so the image stays static. `e2etool
settlements parse <file>` prints the parsed records, so real printouts can be
compared with the old parser before the production cutover.

Outcome of the spike (`pdf-engine.md`): the engine is PDF.js itself, the
build the old server used (unpdf), run in the pure-Go JavaScript engine goja
(`settlements/parse/pdfjs`). It is the only candidate that matched every
corpus file exactly, items included; native readers (PDFium in WebAssembly,
MuPDF, pure-Go readers) disagreed on kerned, column, rotated and table
layouts. The price is speed: about 11 s per 200 pages on one core, so the
reader keeps a pool of engines and spreads long documents over them.

### 11. Observability

OpenTelemetry Go SDK, OTLP over HTTP to `OTEL_EXPORTER_ENDPOINT`. Server spans
are named `METHOD /path` with the route pattern; health probes are not traced;
SQL spans are children of the request span with `db.system.name=postgresql`.
Custom metric names and attributes are unchanged (`ekartoteka.*`). Logs are
JSON on stdout with the pino field names (`level`, `time`, `msg`, `context`) and
are exported as OTLP log records with the trace context. The redaction of
`email`, `to`, `name`, `password`, `token` is kept. Go runtime metrics replace
the Node ones; the Grafana dashboard is updated.

### 12. E2E harness

Spec files keep their assertions. Harness changes, each because the old code
reached into Next.js or the TypeScript server:

- `global-setup` applies migrations with `ekartoteka migrate`.
- `playwright.config.ts` starts the Go binary; ports and the database come
  from an `E2E_SLOT`, so several runs can coexist on one machine.
- `fixtures.ts` waits for the React root on `#root` instead of `document`.
- `isServerActionResponse` matches a successful mutation request to the API.
- The OTLP mock accepts protobuf; the HTTP scope constant names the Go
  instrumentation.
- Helpers that imported server modules (`settlement-data`, the confirmation
  token rule, the PDF fixtures, email messages, the cron runtime) move to
  `e2e/support/` or call `bin/e2etool`, which is built from the same Go
  packages as the server and is not part of the production image.

### 13. Delivery

Foundation first (Go platform, web platform, E2E harness), then one vertical
slice per domain: Go store, use cases, handlers and tests; then its pages and
component tests; then its E2E specs. Slices are built in separate worktrees
and merged. The cutover removes `src/` and `prisma/`, updates CI, Docker, the
docs, the specs and the infrastructure manifests.

## Risks / Trade-offs

- [PDF extraction differs from PDF.js on real printouts, which are not in the
  repository] -> differential corpus in the spike; a CLI to compare real files
  before production; the engine is behind an interface.
- [Pixel differences from client rendering or font loading] -> same CSS, fonts
  and components; the visual projects run on every slice.
- [Everyone is signed out once at the cutover] -> accepted by the owner.
- [Adopting the Prisma history marks a migration applied that was not] -> the
  adoption records only rows Prisma finished, refuses anything else, and is
  tested against a database migrated by Prisma.
- [Email markup drift] -> golden files from the old templates plus the visual
  test.
- [Read-after-write on a lagging replica] -> use cases read from the writer
  after a write; E2E runs with the replica URL set.
- [Public page bodies are no longer in the initial HTML] -> metadata stays
  server-rendered; crawlers that run no JavaScript see less. Accepted; noted
  in `public-seo`.
- [Old shell after a rolling update requests a removed chunk] -> one reload on
  `vite:preloadError`.
- [Scope: about 25k lines of server code and 60k lines of tests] -> vertical
  slices with their own E2E subset, each verified before merge.

## Migration Plan

1. Release the Go image under the next minor version.
2. Staging: update the image, change the migration job command to
   `/ekartoteka migrate` (it adopts the Prisma history on its first run),
   drop `NODE_OPTIONS`. Compare real settlement
   printouts with `e2etool settlements parse`.
3. Production: same change. The database and URLs are unchanged; users sign
   in again.
4. Rollback: revert the manifest to the previous image and job command. The
   Prisma history is still in place until the first new migration.

## Open Questions

- Whether the Grafana alerts (outside this repository) reference Node runtime
  metrics; the dashboard here is updated, alerts must be checked on the
  cluster.
