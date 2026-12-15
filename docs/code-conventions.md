# Code conventions

What reviewers and the linter expect. Items marked **(lint)** fail the lint
step (`make lint` for Go, `pnpm lint` for the rest); the rest are checked in
review. The same rules, phrased for coding agents, are in
[`AGENTS.md`](../AGENTS.md).

## Language

- Code, comments, tests, commits and technical docs are in English.
- Everything a user reads in the app is in Polish.

## General

- Prettier formatting for TypeScript, CSS, Markdown and SQL; gofmt for Go
  **(lint)**.
- Keep files under about 200 lines. Split by responsibility, not by line count.
- No magic numbers or strings. Name them as constants or types.
- Delete unused code instead of commenting it out. Do not add a dependency for
  something a few lines can do.
- Comments say why, not what. Do not add comments or docs that restate the code.
- No toast library: feedback goes in an `Alert` or inline state.

## Go layering

- Domain packages live in `internal/<domain>/`, one folder per layer: root
  models, `parse`/`validate`, `store`, `usecase`, `httpapi`, `gateway`. The
  matrix is in [Architecture](architecture.md#domain-slices); `internal/archtest`
  enforces it, and the layer rules apply to test files too.
- Only `store` packages and `internal/platform/database` import `pgx`. SQL
  lives only in `store/*/queries.sql` (through sqlc) and in `migrations/`.
- `httpapi` handlers decode, call one use case and encode; they never import
  another domain's `httpapi`.
- A write that spans several statements, or reads before it writes, goes
  through `db.InTx`; a single statement needs no transaction, and a flow that
  must not hold one across an external call (a code, an e-mail) says so in a
  comment.
- Domain roots import nothing from `internal/platform` except
  `internal/platform/clock`.
- The SPA talks to the server only through `web/src/platform/api`; components
  never build URLs to another domain's endpoints or reach into
  `web/src/lib/<domain>` types the API does not define.

## Components (SPA)

- Feature components go in `web/src/components/<feature>/`. `web/src/components/ui/`
  is for shadcn/ui primitives only: no data fetching, no feature logic.
- One component per file, `kebab-case.tsx`, named export.
- Props are a local `interface Props` (or `<Name>Props`). No `React.FC`, no
  `defaultProps`.
- Conditional classes use `cn()`. Animations reuse the utilities in
  `tailwind.config.ts` and `globals.css`, are wrapped in `motion-safe:`, and
  are turned off with `motion-reduce:animate-none`.
- Follow the shadcn/ui style. Design tokens and accessibility baseline are in
  `openspec/specs/visual-design/spec.md`.

## Hooks (SPA)

- A hook lives in `use-<name>.ts` and has a named `use<Name>` export. App-wide
  hooks go in `web/src/hooks/`; feature hooks sit next to their component.
- A hook owns state, effects and fetching; a component owns markup. Do not
  repeat fetching logic across components.
- Return a typed object with named fields rather than a tuple of booleans.
- Reads that a client component makes itself use TanStack Query with the shared options
  from `web/src/platform/api`.

## Database

- Filter, sort, paginate and aggregate in the SQL query. Do not load rows and
  then filter, sort or slice them in Go. `internal/archtest` fails the build on
  a `store` package that imports nothing and filters in memory.
- When SQL cannot express a grouping (such as by a field of a related record),
  you may group as far as possible in the query and combine the results in
  Go, but only after the maintainer approves it.
- No string-built SQL outside `queries.sql`: the sqlc generator type-checks
  every query against the schema.
- Money is `shopspring/decimal`. Never floats, never `float64` from JSON.
- Do not read `legacy*` columns outside the import and payment stores;
  see [Architecture](architecture.md#the-data-model).

## Security and access

These are the rules that protect residents' data. Do not work around them.

- **Role and status come from the database**, on every check. The session token
  holds only the user ID; never add a role, status, flag or permission to
  it.
- **Use the access helpers** in `internal/auth` (`IsApprovedAdmin`,
  `IsApprovedAccount` and similar). A new status is denied by default; extend
  the allowlist on purpose.
- **Every API route is registered with a policy** (`Public`, `User` or
  `Admin`) in `internal/app/router.go`. The router refuses a route without
  one, and a test lists every route with its policy **(test)**, so an
  unguarded route fails the build.
- **Scope by owner.** Take the user from the session, never from the request.
  Every tenant query is limited to the caller's own apartments, and an
  object fetched by a client-supplied ID needs an ownership check.
- **Hiding UI is not authorization.** Check on the server.
- **Secrets** live in server-side environment variables: not in client code,
  logs, error responses, fixtures or commits. Document each new variable in
  `.env.example`.
- **Passwords** are hashed with bcrypt and checked against `password-rules`.
  Reset and verification tokens are single-use, expire, and are consumed in
  the same transaction that uses them.
- **Emails** go through `NormalizeEmail` on every write and lookup, so one
  address is one identity regardless of case or spaces.
- **Bot protection:** register, login and password reset verify Turnstile
  server-side and refuse when the check cannot be completed.
- **Messages to users** are returned by the API in English (the SPA maps them
  to the Polish UI texts in `web/src/platform/api/error-messages.ts`) and must
  not reveal whether an account exists or which credential was wrong. A
  message kept in a `...Message` constant needs an entry in
  `web/src/platform/api/exact-messages.ts`; `internal/archtest` fails the build
  when one is missing.
- **Logs and traces** leave the process, so they carry no personal data. Log
  failures through the logger and identify people by account ID, never by
  e-mail address, name, password, token or IP address. Log nothing about an
  identity that does not exist. Pass errors as `{ error }`: the logger reduces
  them to name, code and a redacted message, because database and mail errors
  echo the values of the failed call.
- **Security headers** are set in `internal/app` and
  `internal/platform/httpx`. Do not loosen the CSP or add external origins
  without a security review.

## Tests

- Go packages have table-driven `_test.go` files next to the code; a ported
  module ports its old test cases.
- SPA business logic gets unit tests in a `__tests__` folder next to the code.
  Every hook has `__tests__/use-<name>.test.ts`, every component
  `__tests__/<component>.test.tsx`.
- Every user flow gets an end-to-end test in `e2e/`.
- SPA coverage thresholds are 95% for lines, branches, functions and
  statements.
- E2E database helpers load SQL from `e2e/test-data/seed/*.sql` through
  `loadSql`; do not inline SQL in the helpers **(lint)**.

More in [Testing](testing.md).

## Specs

A change to behaviour, API contracts, the data model, tooling or conventions
updates `openspec/` in the same pull request. See
[Development](development.md#specifications).
