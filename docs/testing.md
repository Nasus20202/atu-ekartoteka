# Testing

| Kind                 | Tool                        | Where                       | Needs                    |
| -------------------- | --------------------------- | --------------------------- | ------------------------ |
| Unit and component   | Vitest, Testing Library     | `__tests__/` next to code   | nothing                  |
| Browser (functional) | Playwright                  | `e2e/`                      | PostgreSQL, a build      |
| Visual               | Playwright snapshots        | `e2e/visual/`               | PostgreSQL, a build      |
| Load                 | k6                          | `perf/`                     | the Docker stack         |
| Static checks        | govulncheck, deadcode, knip | `Makefile`, `web/knip.json` | network for the Go tools |

Write unit tests for business logic and every hook, and an e2e test for every
user flow. SPA unit coverage is enforced at 95%; the Go code has its own
table-driven tests next to each package (`make test`), asserting with testify
(`require` for preconditions, `assert` for checks - enforced by testifylint
and forbidigo in `make lint`), with a 95% statement-coverage gate (`make cover`).

## Unit tests

```bash
pnpm test            # watch mode (SPA, Vitest)
pnpm test --run      # once
pnpm test:coverage   # once, with thresholds
make test            # Go tests
```

SPA tests run in jsdom and do not need a database. Put a test in the
`__tests__` folder beside the file it covers; Go tests are `_test.go` files
next to the code they cover.

Go tests that need PostgreSQL create their throwaway databases on the server
named by `TEST_DATABASE_URL` when it is set. When it is unset, they start a
PostgreSQL testcontainer on demand (Docker must be running), with the image
pinned by tag and digest in `internal/platform/database/dbcontainer` and
tracked by Renovate like the compose files. Each test binary gets one
container; the testcontainers reaper removes it when the binary exits.

A run must be silent. Anything a test prints through `stderr` or `stdout` - a
React `act` or suspension warning, a jsdom "not implemented" -
is a defect to fix, not noise to scroll past. Run `CI=1 pnpm test` to get the
whole log in one pass:

## Static checks

CI runs four checks that need no database. Run them from the repository root:

| Check                    | What it finds                                                                                         | Fails when                                        |
| ------------------------ | ----------------------------------------------------------------------------------------------------- | ------------------------------------------------- |
| `make vulncheck`         | Known vulnerabilities in Go dependencies and the standard library that the code reaches (govulncheck) | a reachable vulnerability is found                |
| `make deadcode`          | Functions and methods no entry point reaches, tests included (deadcode)                               | any finding, except in generated `*.sql.go` files |
| `pnpm --filter web knip` | Unused files, exports and production dependencies of the SPA (knip, `web/knip.json`)                  | any finding                                       |

The Go tools (golangci-lint, govulncheck, deadcode, helm, kubeconform,
helm-docs, regctl) run with `go tool` from the separate module `tools/go.mod`,
so their dependencies stay out of the app's `go.mod` and Renovate updates them
like any other module. The first run downloads and builds the tool.

### Helm chart

`./scripts/check-chart.sh` validates the chart in `deploy/helm/atu-ekartoteka`
against the baseline values in its `ci/` directory: strict lint, rendering,
kubeconform schema validation, structural assertions and rejection of invalid
values. It also compares the rendered manifests with the committed snapshots in
`tests/snapshots/`, so a change to the rendered output fails the check until
you regenerate the snapshots and review the diff:

```sh
UPDATE_SNAPSHOTS=1 ./scripts/check-chart.sh
```

Commit the regenerated snapshots together with the change that caused them.
The render is deterministic — fixed release name, namespace and kube version,
and the chart keeps a placeholder version in the repo (the release workflow
stamps the real one at publish time) — so a snapshot changes only when the
chart or a pinned tool version changes. Set `KUBE_VERSION` to validate against
a different Kubernetes version; the default is tracked by Renovate.
kubeconform downloads the schemas it validates against, so a download that
fails is retried before the check reports it; a chart defect still fails on the
first attempt.

## Browser tests

The suites sign in as seeded users and click through the real app: the Go
server (`bin/ekartoteka serve`) serving the built SPA from `web/dist`. They catch what unit tests cannot: broken
pages, wrong redirects, access rules, layout changes.

Specs are grouped by who uses the page and then by topic: `e2e/auth/`,
`e2e/dashboard/`, and `e2e/admin/<topic>/`. `e2e/integrations/` holds only the
flows that need a mocked service, such as email. A spec named
`*.desktop.spec.ts` checks a desktop-only layout and is skipped by the phone
projects.

### Running

You need PostgreSQL, and `DATABASE_URL` in `.env` pointing at a server where
the tests may create databases, for example
`postgresql://postgres:postgres@localhost:5432/e2e`.

```bash
pnpm test:e2e              # Chromium: functional, admin, mobile, integrations, visual
pnpm test:e2e:visual       # visual projects only
pnpm test:e2e:firefox      # Firefox: functional, admin and phone-width tests
pnpm test:e2e:webkit       # WebKit (Safari engine): functional, admin and phone tests
pnpm test:e2e:ui           # Playwright UI mode
```

These scripts run `pnpm build:e2e` first, which is `make build` (the Go
binary in `bin/ekartoteka`) and `pnpm --filter web build` (the SPA in
`web/dist`). To run one project or one file, build once and call Playwright
directly:

```bash
pnpm build:e2e
pnpm exec playwright test --project=chromium e2e/dashboard/payments.spec.ts
pnpm exec playwright test --project=visual-desktop --grep "charges"
```

Without `bin/ekartoteka` or `web/dist/index.html` the run stops at once and
names the command to run.

Run one browser at a time: all browsers share the same databases.

#### Several runs on one machine

`E2E_SLOT` (a whole number, default `0`) moves a run to its own ports and
databases, so runs in different checkouts do not meet. Every port moves by
`10 x slot` and both database names get a `_s<slot>` suffix on the server
named by `DATABASE_URL`:

| Slot | Functional | Visual | Integrations | Mocks HTTP / SMTP | Databases                 |
| ---- | ---------- | ------ | ------------ | ----------------- | ------------------------- |
| 0    | 3000       | 3001   | 3002         | 4010 / 1025       | `e2e`, `e2e_visual`       |
| 7    | 3070       | 3071   | 3072         | 4080 / 1095       | `e2e_s7`, `e2e_visual_s7` |

```bash
E2E_SLOT=7 pnpm exec playwright test --project=chromium e2e/auth
```

The database name in `DATABASE_URL` is ignored; only its server is used.
`e2e/config/endpoints.ts` derives the ports and `e2e/utils/db/database-urls.ts`
the database names. `PLAYWRIGHT_BASE_URL`, `PLAYWRIGHT_VISUAL_BASE_URL`,
`PLAYWRIGHT_INTEGRATIONS_BASE_URL`, `MOCK_URL` and `MOCK_HOST` still override
the derived addresses.

A failed run leaves traces and screenshots in `test-results/`. Open the report
with `pnpm exec playwright show-report`. If a run is killed, stop leftover
servers with `pkill -f "bin/ekartoteka serve"`, otherwise the next run reuses
them and may serve an old build.

### How it is set up

Each Playwright project picks tests, a browser and an app instance:

| Project                    | Browser         | App port | Covers                                                 |
| -------------------------- | --------------- | -------- | ------------------------------------------------------ |
| `chromium`                 | Chromium        | 3000     | Resident and public pages                              |
| `chromium-admin`           | Chromium        | 3000     | Admin pages, users, import                             |
| `chromium-mobile`          | Chromium, phone | 3000     | Layout on a phone                                      |
| `chromium-integrations`    | Chromium        | 3002     | Email, Turnstile, Google sign-in against mock services |
| `visual-desktop`           | Chromium        | 3001     | Screenshots and PDFs against committed baselines       |
| `visual-mobile`            | Chromium, phone | 3001     | Screenshots on a phone                                 |
| `firefox`, `firefox-admin` | Firefox         | 3000     | Functional and admin tests again                       |
| `webkit`, `webkit-admin`   | WebKit (Safari) | 3000     | Functional and admin tests in the Safari engine        |
| `webkit-mobile`            | WebKit, phone   | 3000     | Layout on an iPhone                                    |
| `firefox-mobile`           | Firefox, phone  | 3000     | Layout at phone width (no touch emulation)             |

Ports are those of slot 0. Three app instances run from the same build:

- **Functional** (3000, database `e2e`) has email, Turnstile and Google off, so
  tests do not depend on them.
- **Visual** (3001, database `e2e_visual`) accepts a fixed "now" so dates in
  screenshots do not change.
- **Integrations** (3002) has SMTP, Turnstile, Google and OpenTelemetry
  switched on and pointed at the mock server. The metrics specs
  (`opentelemetry-metrics`, `opentelemetry-voting-metrics` and
  `opentelemetry-admin-metrics`) run their flows,
  then wait for the first export that carries them. The server pushes metrics
  every 2 seconds (`OTEL_METRIC_EXPORT_INTERVAL` in `playwright.config.ts`)
  instead of every minute, so the wait is short.

Before the first server starts, Playwright creates both databases if missing
and applies the migrations with `bin/ekartoteka migrate`
(`e2e/prepare-databases.ts`). Global setup then removes earlier test data and
seeds fresh data, so every run starts from the same state. The seed SQL is in `e2e/test-data/seed/*.sql`; load it with `loadSql()`
instead of writing queries inline (ESLint enforces this). Sample import files are
in `e2e/test-data/import/`.

Projects run in parallel against one database, and some specs create their own
HOA and delete it when they finish (`e2e/utils/hoa/scroll-test-hoa.ts`). A test that
needs a HOA therefore opens the seeded one (`TEST_HOA` in
`e2e/utils/hoa/admin-apartments.ts`) instead of the first card in the list: a card
another spec owns can disappear between the render and the click, and the page
then shows "not found".

The Docker stack reads lists from a replica that replays one second behind
the primary, and signing in does not make the browser read from the primary.
Shared helpers are in `e2e/utils`, grouped by what they work on: `db` (connection,
SQL files, seeding, replica waits), `accounts`, `hoa` (associations, apartments,
charges, import files), `settlements`, `voting`, `page` (clicking, scrolling,
waiting) and `mocks` (mail, captcha, telemetry).

A helper that writes straight to the database (seeding, changing or deleting
rows a page then shows) therefore waits before it returns: for one row with
`waitForReplicaVisible`, or for the replica to replay everything written so far
with `waitForReplicaCatchUp` (both in `e2e/utils/db/wait-for-replica.ts`).

`e2e/fixtures.ts` wraps `page.goto`, so a navigation the browser aborts does not
fail the test: the wrapper waits for the navigation that won, then for React to
mount on `#root` and for every loading skeleton on the page to be replaced by
its data (`e2e/utils/page/wait-for-settled-page.ts`). A server redirect and a soft
navigation the app is still running both abort the request; Chromium resolves
the redirected page, Firefox rejects it with `NS_ERROR_FAILURE`,
`NS_BINDING_ABORTED` or, when it has no message for the code, `<unknown error>`.

`e2e/mocks` is a small server Playwright starts for the integrations project: it
captures email (SMTP on port 1025), serves a sign-in form for Google's OpenID
endpoints and verifies Turnstile tokens, and receives OpenTelemetry exports as
OTLP/HTTP protobuf or JSON at `/otlp/v1/{traces,metrics,logs}` (HTTP on port 4010; both
move with `E2E_SLOT`, which Playwright passes as `MOCK_HTTP_PORT` and
`MOCK_SMTP_PORT`). The specs
read them back from `/otlp/captured/{signal}`; the newest 2000 exports of each
signal are kept, as are the newest 2000 mails, sign-ins and captcha checks. `e2e/mocks/otlp/otlp.proto` lists the OTLP fields the mock decodes;
any other field is dropped, so add it there before a spec reads it.
The server logs JSON lines to stdout; set
`LOG_LEVEL` (default `info`) to change how much. `pnpm mocks` runs it on its own.
Its dependencies are listed in
`e2e/mocks/package.json`; `docker/Dockerfile.mocks` exports only that package
with `pnpm deploy --prod`, so the image does not contain the app's dev
dependencies.

Visual comparisons run in Chromium only, because pixel output differs between
browsers.

### In CI

The `CI` workflow runs in four stages, each waiting on the one before:

1. **Checks**: Go and web lint and tests, security scan, Helm chart validation.
2. **Build**: the app image (amd64 and arm64 on `main` and tags, amd64 only on
   pull requests) and the mocks image.
3. **Test image**: E2E, performance and the container scan, all against the
   built image.
4. **Publish**: the image and the Helm chart, on `main` and version tags only.

A failing stage skips the ones after it, so a lint error never starts a build.
`CI passed` is the one job that is red unless everything that ran passed; make it
the required status check of `main`.

The `E2E` workflow runs one job per browser in parallel. Each job uploads its
report, and on failure its screenshots. `docker-compose.e2e.yaml` is the
production image run three times, plus the mocks and a database. The Chromium
job starts all of it; the Firefox and WebKit jobs run only functional projects,
so they start just the database and the main app (`services` in the matrix).
The Build stage builds the app and the mocks image in parallel and uploads both,
so the test jobs only load them.
The WebKit projects render at a device scale factor of 1: the Safari profiles
default to 2x and 3x, which software rendering on the runner cannot keep up
with (`e2e/config/webkit.ts`).
`docker compose -f docker-compose.e2e.yaml up --build --wait` runs the same stack
locally. It sets `OTEL_METRIC_EXPORT_INTERVAL` to 2 seconds on the
integrations app, like `playwright.config.ts`, so the metrics specs do not
wait a minute for an export.

CI retries a failing test up to twice. `failOnFlakyTests` is enabled as well,
so a test that only passes on a retry still fails the job and the flake gets
fixed instead of staying hidden. Local runs do not retry, so nothing is marked
flaky there.

On a pull request, every job (Go, web, each E2E browser, performance) writes
its result into one `CI results` comment, in its own section, through
`.github/scripts/ci-report.py`. A new push updates the sections in place. Each
section lists the steps that failed, how many tests passed, failed and were
skipped, and the names of the failed (and, for E2E, flaky) tests;
`.github/scripts/test-summary.py` builds that from `go test -json`, the vitest
JSON reporter and Playwright's output. The Go job also prints the output of each
failed test in its log.

## Local mocks

The same server runs for local development, so the app can send mail, sign in
with Google and check the captcha without real accounts. `.env.example` points
at it:

```bash
docker compose up -d db mocks   # or: pnpm mocks
```

Compose publishes the mock ports on all network interfaces (`4010:4010` and
`1025:1025`), so other machines on the network can reach them.

> **Warning:** anyone on the network can read the captured mail, including the
> sign-in and password reset links in it. Use the mocks only on a network you
> trust, and stop them with `docker compose stop mocks` when you do not need
> them.

Open http://localhost:4010 for an overview of the pages below. They are one
React app in `e2e/mocks/ui`, built with Tailwind, TanStack Router and TanStack
Query. Each page polls `/summary` every two seconds and reloads its list only
when that store changed. The mock server bundles the app in memory when a page
is opened, so there is no build step: edit a component and reload. The colours in `ui/styles.css` are copied from the
main app's `web/src/pages/globals.css`; change both together.

- **Email** - SMTP on `localhost:1025`. http://localhost:4010/inbox shows the
  captured mail, filters it by recipient or subject, and clears it.
- **Google sign-in** - the Google button opens a form at
  http://localhost:4010/google/authorize that asks for an email address and an
  optional name. One address is always the same Google account.
  http://localhost:4010/google lists who signed in and can queue an account,
  which then signs in once without the form. The specs queue theirs through
  `/google/identity`.
- **Telemetry** - set `OTEL_EXPORTER_ENDPOINT=http://localhost:4010/otlp` in
  `.env` to send the app's telemetry to the mock, then open
  http://localhost:4010/telemetry. It shows each trace as a timeline of spans,
  the logs by level or by trace, and a graph of every metric series. The mock
  takes OTLP over HTTP only, so leave `OTEL_EXPORTER_OTLP_PROTOCOL` unset. For
  dashboards and longer history use Grafana, see
  [Telemetry](deployment.md#telemetry).
- **Captcha** - Cloudflare's test keys. The widget produces Cloudflare's dummy
  token, which the mock accepts. The site key `2x00000000000000000000AB` makes
  the widget fail every time, to try the refusal path.
  http://localhost:4010/turnstile lists the tokens the app asked to verify. The widget script still
  loads from Cloudflare, so the machine needs internet access for it.

## Visual snapshots

Visual tests compare screenshots with images committed in
`e2e/visual/__screenshots__/`. The baselines are made on Linux, like CI, so
screenshots taken on macOS or Windows will differ.

After a deliberate UI change:

```bash
pnpm test:e2e:visual:update
```

Then look at every changed image and commit it with the code change that caused
it. A snapshot that changes without a code change is a regression, not a
baseline to update.

### PDF snapshots

`e2e/visual/pdf-documents.spec.ts` downloads each PDF the way a user does, by
clicking the real download button, renders every page to an image with
`pdfjs-dist` on a `@napi-rs/canvas` surface, and compares the image with the
stored one. Any change to layout, wording, font or numbers shows up as a diff.

The pages are rendered in Node, not in a browser, and the document date comes
from the frozen clock, so the output is the same on every run. Both libraries
are pinned to exact versions; after bumping either one, run this test before
merging.

To change a PDF on purpose: edit the PDF component, run
`pnpm test:e2e:visual:update`, and check each changed page for the text, figures,
bold weight and Polish characters.

Known limit: amounts are set in proportional digits, so columns of figures do
not line up as in a bank statement.

## Load tests

`pnpm test:perf` runs `perf/load-test.ts` with k6 against a running stack seeded
with `perf/seed/seed-perf-data.ts` (a production-sized dataset). Peak load and
timing are in `perf/lib/config.ts`, latency limits in `perf/lib/thresholds.ts`.
CI runs it against the Docker image before publishing. The limits are twice the worst value
measured in CI, so a slow runner passes and a real regression fails. A limit may be set by
judgement instead when one stalled run fails it while the other runs clear it by a wide margin
(the admin HOA apartments endpoint, 200 ms).
