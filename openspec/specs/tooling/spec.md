# Capability: Tooling

## Purpose

Defines the tools, package manager, frameworks, and code quality standards used across the project. All contributors and automated processes must use these tools consistently.

## Stack

- **Server**: Go (`go.mod`), Gin behind `internal/platform/httpx`, goose migrations, sqlc queries, zap logging, golangci-lint v2
- **Package manager**: pnpm (workspace with one lockfile)
- **SPA**: React 19 and TypeScript, built with Vite 8, styled with Tailwind CSS v4 and shadcn/ui primitives
- **Formatter**: Prettier (SQL through `prettier-plugin-sql`), gofmt for Go
- **Linter**: ESLint (flat config) for TypeScript, golangci-lint for Go
- **Unit test runner**: Vitest (web) and `go test` (server)
- **E2E test runner**: Playwright

---

## Requirements

### Requirement: Package Manager

The project SHALL use pnpm as the sole package manager for the web workspace and its tooling.

#### Scenario: Installing dependencies

- **GIVEN** a developer or CI environment setting up the project
- **WHEN** dependencies need to be installed
- **THEN** `pnpm install` is used; `npm install` and `yarn` are not used

#### Scenario: Running scripts

- **GIVEN** any script defined in a `package.json`
- **WHEN** a developer or CI pipeline runs it
- **THEN** it is invoked with `pnpm <script>` (e.g., `pnpm dev`, `pnpm build`, `pnpm test`)

#### Scenario: Workspace packages

- **GIVEN** the root `pnpm-workspace.yaml`
- **WHEN** pnpm resolves the workspace
- **THEN** the packages are the root (`.`), `e2e/mocks`, `perf` and `web`, which share the single `pnpm-lock.yaml`

#### Scenario: Install scripts

- **GIVEN** the `allowBuilds` list in `pnpm-workspace.yaml`
- **WHEN** pnpm installs dependencies
- **THEN** only the packages listed there run their install scripts

### Requirement: Go Toolchain and Build

The server SHALL be built with the Go toolchain declared in `go.mod`, with cgo disabled, into one binary `bin/ekartoteka` plus the E2E helper `bin/e2etool`.

#### Scenario: Building the binaries

- **GIVEN** a developer or CI environment
- **WHEN** `make build` is run
- **THEN** `bin/ekartoteka` and `bin/e2etool` are written, with `CGO_ENABLED=0` and the version stamped into the server from the git tag (`git describe --tags --always --dirty` locally, the release tag in CI)

#### Scenario: Production image build

- **GIVEN** the CI pipeline builds the container image
- **WHEN** the image is built from `docker/Dockerfile`
- **THEN** the Go binary is built in a `golang` builder stage and the SPA in a `node` builder stage, and the runtime stage is `distroless/cc` with the `nonroot` user

### Requirement: Make Targets

The repository SHALL provide Make targets for the server build, code generation, migrations, tests, coverage, linting and the OpenAPI spec.

#### Scenario: Code generation

- **GIVEN** a `sqlc.yaml` file under `internal/`
- **WHEN** `make generate` is run
- **THEN** `sqlc generate` runs once for each configuration file

#### Scenario: New migration

- **GIVEN** a snake_case name such as `add_meter_notes`
- **WHEN** `make migration NAME=add_meter_notes` is run
- **THEN** an empty goose migration stamped with the UTC time is created under `migrations/`, and an invalid name fails with a message

#### Scenario: Server tests

- **GIVEN** a developer or CI environment
- **WHEN** `make test` is run
- **THEN** `go test ./... -count=1` runs the whole server suite

#### Scenario: Coverage gate

- **GIVEN** `make cover` is run
- **WHEN** the statement coverage of the Go packages is below `COVER_MIN` (75 by default)
- **THEN** the target fails with "coverage below minimum"

#### Scenario: OpenAPI spec

- **GIVEN** the registered routes
- **WHEN** `make openapi` is run
- **THEN** the binary prints the OpenAPI document to `web/openapi.json`

### Requirement: Go Lint and Format

Go code SHALL be formatted with gofmt and SHALL pass golangci-lint v2 with the configuration in `.golangci.yml`.

#### Scenario: Linting

- **GIVEN** the Go sources
- **WHEN** `make lint` is run
- **THEN** it refuses any golangci-lint that is not version 2 and otherwise runs `golangci-lint run ./...`

#### Scenario: Formatting on commit

- **GIVEN** a staged `.go` file
- **WHEN** a git commit is made
- **THEN** `gofmt -l -w` runs on it via lint-staged

#### Scenario: Enabled linters

- **GIVEN** `.golangci.yml`
- **WHEN** golangci-lint runs
- **THEN** the standard linters run together with `gosec`, `gocritic`, `errorlint`, `noctx`, `revive`, `unparam` and `rowserrcheck`, among others

### Requirement: Prettier

All web and documentation files SHALL be formatted with Prettier using the project configuration.

#### Scenario: Formatting on commit

- **GIVEN** any staged `.js`, `.jsx`, `.ts`, `.tsx`, or `.mjs` file
- **WHEN** a git commit is made
- **THEN** `prettier --write` and `eslint --fix` run on it via lint-staged before the commit is recorded

#### Scenario: Prettier configuration

- **GIVEN** the `.prettierrc.json` file
- **WHEN** Prettier formats any file
- **THEN** it applies: single quotes, semicolons, trailing commas (`es5`), 80-character print width, 2-space indent, no tabs, `lf` line endings, and arrow function parentheses always

#### Scenario: SQL formatting

- **GIVEN** a `.sql` file
- **WHEN** Prettier formats it
- **THEN** `prettier-plugin-sql` is used with PostgreSQL syntax and upper-case keywords

#### Scenario: JSON, CSS and Markdown formatting

- **GIVEN** staged `.json`, `.css`, `.md`, or `.sql` files
- **WHEN** a git commit is made
- **THEN** `prettier --write` is run on them via lint-staged

#### Scenario: Format check in CI

- **GIVEN** the CI pipeline
- **WHEN** `pnpm format:check` is run
- **THEN** Prettier exits non-zero if any file is not formatted correctly

---

### Requirement: ESLint

All TypeScript sources SHALL pass ESLint with zero errors.

#### Scenario: Import sorting

- **GIVEN** any source file with import statements
- **WHEN** ESLint runs
- **THEN** `simple-import-sort` enforces alphabetical import order; violations are auto-fixed

#### Scenario: Unused imports

- **GIVEN** any source file
- **WHEN** ESLint runs
- **THEN** `unused-imports` reports and auto-removes unused import statements and unused variables (except those prefixed with `_`)

#### Scenario: No relative imports in the SPA

- **GIVEN** any source file under `web/`
- **WHEN** ESLint runs
- **THEN** imports using `../` or `./` patterns are forbidden; the `@/` alias must be used instead (e.g., `@/components/...`)

#### Scenario: No duplicate imports

- **GIVEN** a file with multiple imports from the same module
- **WHEN** ESLint runs
- **THEN** `import/no-duplicates` reports them as an error; they must be merged into a single import statement

#### Scenario: Prettier rule enforced via ESLint

- **GIVEN** any source file
- **WHEN** ESLint runs
- **THEN** `eslint-plugin-prettier` reports formatting violations as ESLint errors, making Prettier the single source of formatting truth

#### Scenario: Module size limit

- **GIVEN** a non-test source file under `web/src/`
- **WHEN** ESLint runs
- **THEN** a file with more than 200 lines of code (blank lines and comments not counted) is reported as an error

#### Scenario: Server-only packages refused in the SPA

- **GIVEN** a source file under `web/src/` that imports `next`, `next-auth` or `next-themes`
- **WHEN** ESLint runs
- **THEN** `no-restricted-imports` reports an error, because the SPA has no server framework

#### Scenario: Identifiers named legacy refused

- **GIVEN** a non-test source file under `web/src/` that declares an identifier starting with `legacy`
- **WHEN** ESLint runs
- **THEN** it reports an error, because such fields hold incorrect imported values and screens use figures derived from charge records

#### Scenario: TypeScript `any` allowed in tests

- **GIVEN** a test file (`**/__tests__/**` or `**/*.test.ts/tsx`)
- **WHEN** ESLint runs
- **THEN** `@typescript-eslint/no-explicit-any` is disabled so test mocks can use `any` freely

#### Scenario: Playwright rules in E2E files

- **GIVEN** a file in `e2e/**`
- **WHEN** ESLint runs
- **THEN** `eslint-plugin-playwright` rules are applied: `expect-expect` is an error, `no-focused-test` is an error, `valid-expect` is an error, `no-conditional-in-test` is an error, `no-skipped-test` is a warning, `no-wait-for-timeout` is a warning

### Requirement: Vite Build and Dev Server

Vite SHALL build the SPA into `web/dist` and SHALL run the development server on port 3040 (`WEB_PORT`), proxying the API to the Go server.

#### Scenario: Development server

- **GIVEN** a developer runs `pnpm dev`
- **WHEN** a request is made to `/api/*`
- **THEN** Vite forwards it to `WEB_API_TARGET` (default `http://localhost:3000`), the Go server

#### Scenario: Public auth form posts

- **GIVEN** a `POST` to `/register`, `/forgot-password`, `/reset-password` or `/verify-email` on the development server
- **WHEN** the request is received
- **THEN** it is forwarded to the Go server, while page loads of the same paths stay with Vite

#### Scenario: Production build

- **GIVEN** `pnpm build` is run
- **WHEN** the build completes
- **THEN** the SPA is written to `web/dist`, which the Go server serves from `WEB_DIR`

#### Scenario: Path alias resolution

- **GIVEN** source files using `@/` imports
- **WHEN** Vite or Vitest resolves modules
- **THEN** the aliases are taken from the shared `web/aliases.ts`, which also mirrors the TypeScript `paths` config

### Requirement: Vitest

Web unit and component tests SHALL be run with Vitest in a jsdom environment.

#### Scenario: Running tests

- **GIVEN** a developer or CI environment
- **WHEN** `pnpm test` is run
- **THEN** Vitest runs the test files under `web/src`

#### Scenario: Running tests once (CI mode)

- **GIVEN** a CI pipeline
- **WHEN** `pnpm test:coverage` is run
- **THEN** Vitest runs once and generates coverage reports in `text`, `json`, `json-summary`, `html`, and `lcov` formats under `web/coverage/`

#### Scenario: Pre-commit test run

- **GIVEN** a git commit is triggered
- **WHEN** the pre-commit hook runs
- **THEN** lint-staged runs first, then `pnpm test -- run` executes the web suite and `pnpm tsc` type-checks; the commit is blocked if any step fails

#### Scenario: Coverage thresholds

- **GIVEN** the coverage configuration in `web/vitest.config.ts`
- **WHEN** coverage is collected
- **THEN** lines, branches, functions, and statements must each reach 95%; Vitest fails if any threshold is not met

### Requirement: Playwright

End-to-end tests SHALL be run with Playwright from the `e2e/` folder against the built application.

#### Scenario: Browser projects

- **GIVEN** the Playwright configuration
- **WHEN** the suite runs
- **THEN** the desktop projects are `chromium`, `firefox` and `webkit` with their `-admin` variants (admin specs run one at a time), the phone projects are `chromium-mobile`, `webkit-mobile` and `firefox-mobile`, and the `chromium-integrations`, `visual-desktop` and `visual-mobile` projects cover the mock-backed flows and the screenshots
- **AND** each `pnpm test:e2e*` script selects a subset of them; the default `pnpm test:e2e` runs the Chromium and visual projects

#### Scenario: Application server

- **GIVEN** a local run of `pnpm test:e2e`
- **WHEN** Playwright starts its web servers
- **THEN** the application is built first (`pnpm build:e2e`), the server fails fast if the binary or the SPA build is missing, and otherwise `bin/ekartoteka serve` is started; an already running server is reused

#### Scenario: Running E2E tests in CI

- **GIVEN** the environment variable `CI` is set
- **WHEN** Playwright runs
- **THEN** it starts its own servers, uses 4 workers, retries each failing test up to 2 times, and reports with the GitHub annotations, the list reporter and the HTML report

#### Scenario: Trace and screenshot on failure

- **GIVEN** a failing E2E test
- **WHEN** Playwright captures diagnostics
- **THEN** the trace of the first failing attempt is kept and a screenshot is taken on failure, so a test that only passes on a retry still leaves a trace of its failure

#### Scenario: External services disabled by default

- **GIVEN** the Playwright `webServer` environment for the functional projects
- **WHEN** the application server is started
- **THEN** `TURNSTILE_SITE_KEY`, `TURNSTILE_SECRET_KEY`, and `SMTP_HOST` are set to empty strings, so Turnstile and email sending are disabled

#### Scenario: Retries that pass are failures

- **GIVEN** a test that passes only on a retry
- **WHEN** the run finishes
- **THEN** the run fails (`failOnFlakyTests`), so the flake is fixed rather than hidden

#### Scenario: Integrations project

- **GIVEN** the `chromium-integrations` project
- **WHEN** the application server is started
- **THEN** SMTP, Turnstile, Google sign-in and OpenTelemetry point at the local mock server

#### Scenario: Timeouts

- **GIVEN** the Playwright configuration
- **WHEN** tests run
- **THEN** each test has a 30-second timeout, each `expect` assertion has a 5-second timeout, and the web servers have 120 seconds to start

### Requirement: Unarchived OpenSpec Change Check

The CI lint job SHALL fail when any directory other than `archive/` exists under `openspec/changes/`, independently of any lint cache.

#### Scenario: Open change blocks CI

- **GIVEN** a pull request that leaves `openspec/changes/<name>/` in place
- **WHEN** the CI lint job runs
- **THEN** the job fails and the error lists the unarchived change names

#### Scenario: No open changes

- **GIVEN** `openspec/changes/` contains only `archive/`
- **WHEN** the CI lint job runs
- **THEN** the check passes

#### Scenario: Cached lint results

- **GIVEN** the CI lint cache was restored from an earlier run
- **WHEN** a change directory has been added since
- **THEN** the check still fails, because it reads the directory on every run

### Requirement: Runtime Configuration Without Rebuild

The SPA SHALL read the values that differ per deployment (the Turnstile site key, the Google sign-in configuration and the analytics tracking snippet) from public server endpoints at run time, so the same build runs in every environment.

#### Scenario: Turnstile and Google configuration

- **GIVEN** the image was built without the variables and the container sets them
- **WHEN** `/api/config/turnstile` or `/api/config/google` is requested
- **THEN** the response reflects the container's values

#### Scenario: Tracking snippet

- **GIVEN** `TRACKING_SCRIPT` is set at run time
- **WHEN** `/api/tracking` is requested
- **THEN** the configured snippet is returned as JavaScript with `Cache-Control: public, max-age=3600`

### Requirement: Typed API Client

The SPA SHALL call the JSON API through a client typed from the OpenAPI document that the Go server generates from its routes, and CI SHALL fail when either generated artifact is out of date.

#### Scenario: Spec generation

- **GIVEN** a change to the routes or their Go types
- **WHEN** `make openapi` is run
- **THEN** `web/openapi.json` is regenerated, and CI fails if the committed file differs

#### Scenario: Client types

- **GIVEN** `web/openapi.json`
- **WHEN** `pnpm --filter web generate:api` is run
- **THEN** openapi-typescript writes `web/src/platform/api/schema.d.ts`, and the SPA calls the API through openapi-fetch; CI fails if the committed file differs

### Requirement: Client Reads With TanStack Query

Data that a client component fetches by itself SHALL be read with TanStack Query, using the shared options in `web/src/platform/api/query-options.ts`.

#### Scenario: Shared options

- **GIVEN** a client query
- **WHEN** the data is older than 30 seconds, the window regains focus or the network reconnects
- **THEN** the query is revalidated in the background, the stale data stays on screen meanwhile

#### Scenario: Retry policy

- **GIVEN** a query whose request fails
- **WHEN** the failure is a network error or a 5xx response
- **THEN** it is retried once, with a delay of 100 ms to 1 s; a 4xx response is not retried

#### Scenario: Resource-only query keys

- **GIVEN** a feature that reads a resource
- **WHEN** its query key is built
- **THEN** the key names the resource and its parameters only, so cached pages render from the cache when they are visited again

### Requirement: Client Writes Use Mutations

Writes from the SPA SHALL be TanStack `useMutation` hooks in `web/src/mutations/<feature>/`, calling the typed API client. The large JSON import routes `/api/admin/import`, `/api/admin/import/validate`, `/api/admin/import/settlements` and `/api/admin/import/settlements/preview` SHALL be sent with `useMutation` and the shared `jsonPoster` function.

#### Scenario: Ordinary write

- **GIVEN** a developer adds a write to a feature
- **WHEN** the write is written
- **THEN** it is a `useMutation` hook in `web/src/mutations/<feature>/` that calls the typed client

#### Scenario: Import route uses the shared poster

- **GIVEN** a component that submits to `/api/admin/import/validate`
- **WHEN** the mutation is written
- **THEN** it uses `useMutation` with `jsonPoster`, and the server's `error` message is shown on failure

#### Scenario: Settlement routes use the shared poster

- **GIVEN** a component that submits settlement files
- **WHEN** the mutation is written
- **THEN** it uses `useMutation` with `jsonPoster`

### Requirement: E2E Mock Server

The repository SHALL contain a local mock server for E2E that Playwright, Docker Compose and the `pnpm mocks` script all start.

#### Scenario: Mock services

- **GIVEN** the mock server is running
- **WHEN** a test or the app talks to it
- **THEN** it provides an SMTP endpoint that stores received messages, an HTTP API to list and clear messages by recipient, an OIDC provider for Google sign-in, the Turnstile siteverify endpoint, and an OTLP receiver for telemetry

#### Scenario: Started with the suite

- **GIVEN** `pnpm test:e2e` is run locally
- **WHEN** Playwright starts its web servers
- **THEN** the mock server is started first and reused if already running; in Docker Compose it runs as its own service

#### Scenario: Mock server runs standalone

- **GIVEN** a developer wants the mocks without Playwright or Docker
- **WHEN** they run `pnpm mocks`
- **THEN** the mock server starts from `e2e/mocks/main.ts` on ports 4010 (HTTP, `MOCK_HTTP_PORT`) and 1025 (SMTP, `MOCK_SMTP_PORT`)

#### Scenario: Mocks image ships only mock runtime dependencies

- **GIVEN** the mocks image is built from `docker/Dockerfile.mocks`
- **WHEN** its dependencies are installed
- **THEN** only the production dependencies of the `e2e/mocks` workspace package are copied into the image, not the application's development dependencies, and the container runs as the `node` user

#### Scenario: Mock server logging

- **GIVEN** the mock server is running
- **WHEN** it handles a request, captures an email, issues or exchanges a Google code, verifies a Turnstile token, receives telemetry or hits an error
- **THEN** it writes a JSON log line through pino with a `name` of `mock:<subsystem>` (`mock:http`, `mock:smtp`, `mock:google`, `mock:turnstile`, `mock:otlp`, `mock:main`), filtered by `LOG_LEVEL` (default `info`)
- **AND** log lines never contain email bodies, Turnstile tokens, authorization codes or access tokens

#### Scenario: Browser-side Turnstile

- **GIVEN** a spec on the integrations project
- **WHEN** the page requests the Cloudflare widget script
- **THEN** Playwright serves a mock script that issues a valid or an invalid token, so the production CSP is unchanged

#### Scenario: Mail inbox UI

- **GIVEN** the mock server is running
- **WHEN** a developer opens `http://localhost:4010/inbox` (`/` redirects there)
- **THEN** the page lists captured mail newest first and filters it by recipient or subject
- **AND** it shows the HTML body in a sandboxed frame and the text body with clickable links
- **AND** it refreshes itself and has a "Clear all" button that empties the inbox

#### Scenario: Google sign-in form

- **GIVEN** the mock server is running and no identity is queued through `POST /google/identity`
- **WHEN** `GET /google/authorize` is called with a `redirect_uri`
- **THEN** it answers 200 with the static sign-in page `e2e/mocks/google-login/index.html`, a form asking for an email (required) and a name (optional)
- **AND** submitting the form redirects back to `redirect_uri` with a code, as the queued flow does
- **AND** the email is trimmed and lowercased, the name defaults to the part before `@`, and `sub` is derived from the email, so one address is always one Google account
- **AND** a queued identity takes priority over the form, and a request without `redirect_uri` answers 400

#### Scenario: Turnstile dummy token

- **GIVEN** the Turnstile widget runs with Cloudflare's test site keys
- **WHEN** it produces the dummy token `XXXX.DUMMY.TOKEN.XXXX` and the app verifies it at `/turnstile/siteverify`
- **THEN** the mock reports success
- **AND** any other unknown token is rejected

#### Scenario: Development environment defaults

- **GIVEN** a developer copies `.env.example` to `.env`
- **WHEN** they start the app
- **THEN** SMTP points at `localhost:1025` without AUTH or TLS, Turnstile uses Cloudflare's test keys with verification at the mock, and Google sign-in uses the mock issuer at `http://localhost:4010/google`
- **AND** the example documents how to switch each one to a real service

#### Scenario: Mocks service in Docker Compose

- **GIVEN** `docker-compose.yaml`
- **WHEN** `docker compose up -d db mocks` is run
- **THEN** the `mocks` service is built from `docker/Dockerfile.mocks`, publishes ports 4010 (HTTP) and 1025 (SMTP) on all network interfaces (`4010:4010` and `1025:1025`), so the captured mail and its sign-in links are readable by anyone on the network, and restarts unless stopped
- **AND** `pnpm mocks` starts the same server without Docker

### Requirement: Log Lines Carry No Personal Data

Server logs SHALL identify people by account ID only. The zap logger SHALL replace the fields `email`, `to`, `name`, `password` and `token` with a redaction marker at the top level and one level below, as a backstop for code that logs them by mistake.

#### Scenario: Pseudonymous fields are logged

- **GIVEN** a log call that records `user_id` or `admin_id`
- **WHEN** the line is written
- **THEN** the account ID is kept unchanged

#### Scenario: Censored fields

- **GIVEN** a log call with an `email`, `to`, `name`, `password` or `token` field at the top level or one level below it
- **WHEN** the line is written
- **THEN** the field's value is replaced by the redaction marker and the rest of the line is kept

#### Scenario: Errors are logged as error fields

- **GIVEN** a failure reported to the logger
- **WHEN** the line is written
- **THEN** the error is logged under the `error` key, so its message is reduced by the serializer
