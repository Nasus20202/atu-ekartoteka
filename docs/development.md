Setup is in [Getting started](getting-started.md). This page is about working
in the codebase day to day.

## Commands

| Command                               | What it does                                                                         |
| ------------------------------------- | ------------------------------------------------------------------------------------ |
| `make build`                          | Build `bin/ekartoteka` and `bin/e2etool`.                                            |
| `bin/ekartoteka serve`                | Run the server on :3000, serving `web/dist` and the API.                             |
| `bin/ekartoteka migrate`              | Apply pending migrations (also: `migrate status`).                                   |
| `pnpm dev`                            | Vite dev server for the SPA on :3040, proxying the API to :3000.                     |
| `pnpm mocks`                          | Local mail, Google sign-in and captcha mocks. See [Testing](testing.md#local-mocks). |
| `make generate`                       | Regenerate the sqlc code from the SQL queries.                                       |
| `make migration NAME=add_meter_notes` | Create a new goose migration file in `migrations/`.                                  |
| `pnpm lint` / `lint:fix`              | ESLint (root harness and `web/`), including the project's own rules.                 |
| `pnpm format`                         | Prettier over the repository.                                                        |
| `pnpm tsc`                            | Type check the harness and the SPA.                                                  |
| `pnpm test`                           | SPA unit and component tests (Vitest, watch mode).                                   |
| `pnpm test:coverage`                  | Same, once, with the coverage thresholds.                                            |
| `make test`                           | Go tests.                                                                            |
| `make lint`                           | golangci-lint (pinned v2.1.6, reads Go 1.27 export data) over the Go code.           |
| `pnpm test:e2e*`                      | Browser tests. See [Testing](testing.md).                                            |
| `pnpm test:perf`                      | k6 load test. Seed first with `perf/seed/seed-perf-data.ts`.                         |

In `pnpm dev` the TanStack Query and Router devtools show as floating buttons that open closed panels; production builds leave them out.

## Before you push

A pre-commit hook runs `lint-staged` (Prettier and ESLint for TypeScript,
`golangci-lint fmt` for Go), then `go vet ./...`, `go test ./... -short`,
regenerates the OpenAPI document and the SPA's API types and fails if either
changed without being staged, and finally the SPA unit tests and `tsc`. It
blocks the commit if any step fails. CI runs the Go lint and tests, the web lint, type
check and unit tests with coverage, the browser suites and a security scan.
Running these first saves a round trip:

```bash
PATH=... make lint && make test && pnpm lint && pnpm tsc && pnpm test --run
```

Commit messages follow Conventional Commits (`feat(import): ...`,
`fix(auth): ...`, `docs: ...`).

## Changing the database

1. Run `make migration NAME=add_meter_notes`. This creates
   `migrations/<utc-timestamp>_add_meter_notes.sql` in goose format.
2. Write the SQL between `-- +goose StatementBegin` and `-- +goose StatementEnd`,
   so it runs as one statement in one transaction.
3. Apply it with `bin/ekartoteka migrate` and commit the file.

Never edit a migration that has been applied anywhere; add a new one. A
migration that drops or tightens a column must keep existing data: add the
column as nullable, backfill, then tighten. SQL lives in `migrations/` and in
the `store/*/queries.sql` files; everywhere else the database is reached
through the sqlc-generated code.

After changing a `queries.sql`, run `make generate` and commit the generated
code with the query. A test keeps the sqlc schema (read from `migrations/`)
equal to the migrated database.

Migrations are applied in production by the `ekartoteka-migrations` service,
see [Deployment](deployment.md).

## Adding a page, endpoint or job

- **SPA page** - add the page under `web/src/pages/` and its entry in
  `web/src/pages/routes.tsx` (TanStack Router), with its components in
  `web/src/components/<feature>/`. Guards run client-side
  against `/api/account/me`; the server answers the same decision for the
  initial HTML.
- **API endpoint** - a handler in `internal/<domain>/httpapi/` that decodes,
  calls one use case and encodes; register it with `Public`, `User` or `Admin`
  in `internal/app/router.go`. A test lists every route with its policy, so an
  unguarded route fails the build.
- **Business logic** - a use case in `internal/<domain>/usecase/`, database
  access in `internal/<domain>/store/` (`queries.sql` + sqlc). The import
  rules in `internal/archtest` enforce the layers.
- **Scheduled job** - register it in the cron runtime; each run claims its key
  in the `CronRun` table, so several instances still run it once.

Whatever you add, derive the user from the session and scope queries to the
caller's own apartments. [Code conventions](code-conventions.md) has the full
list of rules.

## Specifications

`openspec/` describes what the app does, one capability per folder, in
`GIVEN / WHEN / THEN` scenarios. When behaviour, an API, the data model or a
convention changes, update the matching `openspec/specs/<capability>/spec.md`
in the same pull request. For a large change, use the OpenSpec workflow instead
(`openspec/changes/<name>/` with a proposal, design, tasks and spec deltas, then
archive it). CI fails while an unarchived change is left in
`openspec/changes/`.

These files are written for coding agents as much as for people. This
documentation is for people; keep the two consistent, but do not copy one into
the other.

## Releasing

The `Release version` workflow (run manually on `main`, choosing major, minor
or patch) bumps the version in `package.json` and prepends the commit subjects
since the last tag to `CHANGELOG.md`, so commit messages end up there as
written. Pushes to `main` and version tags build the Docker image, run all the
checks against it and, if they pass, publish it to `ghcr.io`.
