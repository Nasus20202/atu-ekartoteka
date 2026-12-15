# Architecture

## The pieces

- **One Go binary** (`cmd/ekartoteka`) serves the API, the page shell and the
  built SPA. Subcommands: `serve` (default), `migrate`, `routes`. Package rules
  are enforced by `internal/archtest` tests.
- **React SPA** (`web/`) - Vite, React 19, TanStack Router (loaders read through
  TanStack Query with intent preload, `beforeLoad` guards), Tailwind v4,
  TanStack Query (`useInfiniteQuery` for paged lists), TanStack Form with zod
  schemas, TanStack Table, react-markdown for the privacy policy (never raw
  HTML), and a console browser logger with censored fields. shadcn/ui. The
  server renders the head (title, description, robots, Open Graph) for each
  route and serves `index.html`; everything below is client rendered.
- **PostgreSQL** through **pgx** pools and **sqlc**-generated queries. Money
  values are `shopspring/decimal` end to end. If `DATABASE_REPLICA_URLS` is
  set, reads go to the replicas, writes to the primary; a use case that reads
  right after a write stays on the writer, and a client that just changed data
  reads from the writer for `READER_STICKY_WINDOW` (a route that never writes
  is registered with `httpx.ReadOnly`, so it does not).
- **Sessions** are the app's own: an HS256 JWT (lestrrat-go/jwx) in the
  `ekartoteka_session` cookie (`__Host-` prefixed on HTTPS), carrying only
  the account ID (`sub`). Roles, status and `mustChangePassword` are
  read from the database on every check; short-lived confidential values
  (the Google sign-in flow) are JWE-sealed instead.
- **Email** is sent over SMTP; each message is an HTML and a plain-text Go
  template (`internal/platform/email/templates`) inside one shared layout.
- **Cloudflare Turnstile** protects register, login and password reset.
- **A cron scheduler** runs the hourly cleanup jobs inside the server process;
  each run is claimed in the `CronRun` table, so several replicas still run a
  job once per tick.
- **OpenTelemetry** exports traces, metrics and logs over OTLP, over gRPC or
  HTTP/protobuf, when an endpoint is set. Logs are zap JSON on stdout: UTC
  millisecond `ts`, dotted logger name, `caller`, `msg`, and
  `request_id`/`trace_id`/`user_id` from the request context when known.
- **PDFs** (charges, payments, notice, settlements) are generated in the
  browser from `@react-pdf/renderer` components, loaded on demand.
- **Settlement printouts** are read on the server by a pure-Go
  positioned-text extractor (`giraffesyo/pdf`, stdlib only, behind
  `internal/settlements/parse/pdfreader`). It produces identical records
  and rows to the pdf_oxide reader it replaced on the fixture printouts,
  at roughly 0.4 ms per printout; the printout fixtures pin the
  behaviour if the library is ever swapped again.

## The data model

Defined by the migrations in `migrations/` (the schema the sqlc generators
read):

- `HomeownersAssociation` (HOA) - an association, identified by the ID from the
  legacy system (`externalId`). Holds the notice header and footer and the
  `.wmb` data dates.
- `Apartment` - belongs to one HOA, optionally to one `User`. Identified by
  legacy owner ID plus legacy apartment ID. Can be inactive.
- `Charge`, `ChargeNotification`, `Payment` - per apartment: monthly charge
  lines, the current notice lines, and one row per year with monthly payments.
- `UtilitySettlement` - one utility settlement of an apartment and period, with
  its summary rows (`UtilitySettlementSummary`), lines
  (`UtilitySettlementLine`) and meter readings (`MeterReading`), as printed. No
  utility type is stored: rows are grouped by the code in their names when they
  are shown or checked.
- `AnnualCostSettlement` - one annual cost settlement of an apartment and
  period, with its items (`AnnualCostSettlementItem`).
- `User` - role `ADMIN` or `TENANT`, status `PENDING`, `APPROVED` or
  `REJECTED`.
- `EmailVerification`, `PasswordReset` - single-use, expiring tokens.
- `AppSettings` - one row of admin settings: how many previous years residents
  see, and the privacy policy text. Each setting has its own query that
  selects only its column, so the long policy is never loaded with the history
  window.
- `CronRun` - claims for scheduled runs, so each tick runs once across
  instances.
- `goose_db_version` - migration history.

Imported charge and payment figures that the legacy exporter gets wrong are
stored in columns prefixed `legacy`. They are imported and validated, but
screens and queries use figures derived from the charge lines instead.
[Importing data](importing-data.md) explains why.

## How a request is handled

1. **The router** adds the security headers (CSP, HSTS, frame and
   content-type protection) and refuses cross-origin unsafe requests (no CSRF
   token endpoint exists; the session cookie is `SameSite=Lax`).
2. **Page requests** (`GET`/`HEAD` outside `/api/**` and assets) run the same
   guard chain, in this order, and answer `307` where it
   redirected: `mustChangePassword` (read from the database) -> `/change-password`; no session on
   `/dashboard/**` or `/admin/**` -> `/login?callbackUrl=<path>`;
   `/admin` -> `/admin/apartments`; `/admin/**` for a caller who is not an
   approved admin (read from the database) -> `/dashboard`. Otherwise the shell
   is served with the head for the route; an unknown path gets the shell with
   status 404. The route table is `internal/platform/webshell/routes.json`, the
   one hand-written source: the server embeds it and the SPA imports it
   (`@routes`). The server also builds `robots.txt` from it: each guarded
   route's first segment is disallowed, so a new guarded section needs no
   separate edit. Within one request the role, status and forced password
   change are read from the database once and shared by its checks.
   `pnpm generate:routes` writes the page patterns and guard names
   as TypeScript types, so a guard or page address the table does not declare
   fails the type check. A web test fails when the file-based route tree under
   `web/src/routes/` and the table list different pages.
3. **API routes** are registered with `Public`, `User` or `Admin`; the router
   refuses a route without a policy, and a test lists every route with its
   policy (`bin/ekartoteka routes`). `User` answers 401 to anonymous callers;
   `Admin` reads the role and status from the database on every request.
4. **Handlers** (`internal/<domain>/httpapi`) decode, call one use case and
   encode. A use case returns a typed result; the handler maps `invalid`,
   `not-found` and failures to 400/404/500 with English messages (the SPA translates them to Polish) and the codes
   the browser client checks.
5. **Use cases** (`internal/<domain>/usecase`) and **stores**
   (`internal/<domain>/store`) hold the business logic and the SQL. Tenant
   queries are scoped to the signed-in user's own apartments; the owner is
   always taken from the session, never from the URL or request body.

The imports (and the database validation next to them) are the exception to
the size of an endpoint: they post a JSON body with gzipped files to routes
under `/api/admin/import`, and the pipeline streams it.

The settlement views serve two readers with the same components. Which records
they get is decided by two separate queries: one takes the signed-in user and
the history window, the other takes only the apartment and is called after the
admin check.

## Authorization

The session token carries only the user ID. Role, account status and
`mustChangePassword` are read from the database on every check, through the
helpers in `internal/auth`. Consequences:

- Approving, rejecting or demoting someone, or forcing a password change,
  takes effect on their next request, not when their token expires.
- The SPA repeats the guards on client-side navigation using
  `/api/account/me`; the server stays the authority because every API call is
  checked.
- A pending or rejected user can sign in, but sees no tenant data.

## Where things are

| What                                                                       | Where                                                                                                                                                 |
| -------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- |
| Go entry point and commands                                                | `cmd/ekartoteka/`, `internal/app/` (router, wiring)                                                                                                   |
| E2E test helpers                                                           | `cmd/e2etool/`, `internal/e2etool/` (not shipped in the image)                                                                                        |
| Domain slices                                                              | `internal/<domain>/` (`admin`, `apartments`, `auth`, `charges`, `hoa`, `import`, `payments`, `privacy`, `settings`, `settlements`, `users`, `voting`) |
| SQL, queries and mappers                                                   | `internal/<domain>/store/` (`queries.sql` + sqlc)                                                                                                     |
| Use cases                                                                  | `internal/<domain>/usecase/`                                                                                                                          |
| HTTP handlers                                                              | `internal/<domain>/httpapi/`                                                                                                                          |
| Platform (config, database, email, httpx, session, cron, clock, telemetry) | `internal/platform/`                                                                                                                                  |
| Page shell and route table                                                 | `internal/platform/webshell/`                                                                                                                         |
| SQL migrations (goose)                                                     | `migrations/`                                                                                                                                         |
| SPA source                                                                 | `web/src/` (`components/<feature>`, `hooks`, `lib/<domain>`, `platform/`)                                                                             |
| SPA platform glue (router, session, api, guards)                           | `web/src/platform/`                                                                                                                                   |
| Behaviour specifications                                                   | `openspec/specs/`                                                                                                                                     |

## Domain slices

Each domain package keeps the layers of a slice, and a package imports only
the layers listed for it (`internal/archtest` enforces this):

| Package                          | Holds                                       | May import                               |
| -------------------------------- | ------------------------------------------- | ---------------------------------------- |
| `internal/<d>` (root)            | models, pure rules, constants, DTOs         | `internal/shared`, other domain roots    |
| `internal/<d>/parse`, `validate` | pure parsing and checks                     | domain roots, `shared`                   |
| `internal/<d>/store`             | SQL: `queries.sql`, generated code, mappers | domain roots, `platform/database`        |
| `internal/<d>/usecase`           | entry points returning a typed result       | roots, stores, gateways, `platform`      |
| `internal/<d>/httpapi`           | handlers: decode, call one use case, encode | usecase, store (reads), `platform/httpx` |
| `internal/<d>/gateway`           | external services                           | `platform`                               |

Only `store` packages and `platform/database` import `pgx`. SQL lives only in
`store` packages and in `migrations/`; all filtering, sorting, pagination and
aggregation is done in SQL, never on loaded rows. Files stay under 200 lines
(generated code excepted). Tests are `_test.go` files next to the code.

## PDFs

Residents download charges for a month, payments for a year, the current
notice, and from the settlements page the utility settlement, the meter readings
and the annual costs. They are generated in the browser, on demand, from
`@react-pdf/renderer` components. The PDF library is loaded only when someone
clicks a download button, so it does not weigh on the first page load.

Text is set in Geist (regular and bold), registered with the document
renderer; react-pdf cannot synthesise bold, so each weight is a separate file.
The date printed on a document is the browser's clock.

How the PDFs are checked is in [Testing](testing.md#pdf-snapshots).
