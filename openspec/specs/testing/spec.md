# Capability: Testing

## Purpose

Defines the testing strategy, tooling, and conventions for the application. All business logic must be covered by unit tests, and all user flows must be covered by end-to-end tests.

## Stack

- **Server unit and integration tests**: `go test` with `_test.go` files next to the code, asserting with testify (`require` for preconditions, `assert` for checks); store tests run against PostgreSQL
- **SPA unit and component tests**: Vitest + React Testing Library (`web/vitest.config.ts`)
- **E2E tests**: Playwright (`playwright.config.ts`)
- **Performance tests**: k6 (`perf/`), see `openspec/specs/performance-testing/spec.md`
- **Helm chart tests**: `scripts/check-chart.sh` against the baselines in `deploy/helm/atu-ekartoteka/ci/`, with rendered output compared to the snapshots in `deploy/helm/atu-ekartoteka/tests/snapshots/`
- **Coverage thresholds**: the SPA must reach 95% lines, branches, functions, and statements (Vitest); the server must reach 95% statement coverage on the gate set (`make cover`)

---

## Requirements

### Requirement: Testify assertions in Go tests

The system SHALL use `github.com/stretchr/testify` for assertions in Go tests: `require` for preconditions and fatal checks (setup errors and values later lines depend on), `assert` for the checks themselves, `assert.JSONEq` for JSON bodies. Go test files SHALL NOT call `t.Error`, `t.Errorf`, `t.Fatal` or `t.Fatalf` (or the `b.`/`tb.` variants); testifylint and forbidigo enforce this in `make lint`.

#### Scenario: A failing precondition stops the test

- **GIVEN** a Go test whose setup returns an error
- **WHEN** the error is asserted with `require.NoError`
- **THEN** the test stops immediately instead of continuing with an invalid value

#### Scenario: Lint rejects hand-written test failures

- **GIVEN** a `_test.go` file calling `t.Errorf`
- **WHEN** `make lint` runs
- **THEN** forbidigo reports the call with the message "use testify assert/require"

#### Scenario: Error assertions use require when the error is used later

- **GIVEN** a Go test that asserts on an error and then uses the accompanying value
- **WHEN** the test is linted
- **THEN** testifylint requires the `require` form (`require.Error`, `require.NoError`, `require.ErrorIs`)

---

### Requirement: Unit Test Placement

The system SHALL co-locate unit and integration tests with the implementation files they cover.

#### Scenario: Server business logic test location

- **GIVEN** a Go package with business logic (use case, parser, validator, importer, store)
- **WHEN** tests are written for it
- **THEN** the test file is a `_test.go` file in the same package directory

#### Scenario: SPA business logic test location

- **GIVEN** a module with business logic (hook, parser, utility, React component) in `web/src`
- **WHEN** tests are written for it
- **THEN** the test file is placed in a `__tests__` folder adjacent to the implementation file, not in a centralised test directory

#### Scenario: Test file naming

- **GIVEN** an implementation file (e.g., `service.go`, `parser.ts`, `MyComponent.tsx`)
- **WHEN** a test file is created for it
- **THEN** the test file is named `<implementation-name>_test.go` for Go, `<implementation-name>.test.ts` for TypeScript, or `.test.tsx` for React components

---

### Requirement: Unit Test Scope

The system SHALL have unit tests for all non-trivial business logic.

#### Scenario: HTTP handler tests

- **GIVEN** an `httpapi` handler
- **WHEN** tests are written
- **THEN** the handler is exercised with `net/http/httptest` and fake dependencies (stores, mail, session), covering success paths, error paths, and authorization checks

#### Scenario: Database-backed store tests

- **GIVEN** a store test that needs PostgreSQL
- **WHEN** it runs
- **THEN** it creates a throwaway database on the server named by `TEST_DATABASE_URL` when that variable is set, otherwise on a PostgreSQL testcontainer started on demand (image pinned by tag and digest, tracked by Renovate), and drops the database afterwards

#### Scenario: Parser and importer tests

- **GIVEN** a file parser or importer (e.g., LOK, NAL-CZYNSZ, WPLATY parsers)
- **WHEN** tests are written
- **THEN** representative input files or strings are used to verify output shape and edge cases (empty input, malformed lines, encoding issues)

#### Scenario: React component tests

- **GIVEN** a React component with conditional rendering, form validation, or user interaction logic
- **WHEN** tests are written
- **THEN** React Testing Library is used to assert rendered output and user events, without testing implementation details

#### Scenario: Coverage threshold

- **GIVEN** the full test suite runs with coverage enabled
- **WHEN** the coverage report is generated
- **THEN** line, branch, function, and statement coverage must each be at or above 95%

---

### Requirement: Unit Test Infrastructure

The system SHALL provide a shared setup for all unit tests.

#### Scenario: jsdom environment

- **GIVEN** any unit test file
- **WHEN** the test runs
- **THEN** the DOM environment is jsdom (configured in `web/vitest.config.ts`) so React components can be rendered without a browser

#### Scenario: Global test setup

- **GIVEN** tests that assert DOM state
- **WHEN** the suite initialises
- **THEN** `@testing-library/jest-dom` matchers are loaded via `web/src/__tests__/setup.ts`, so assertions like `toBeInTheDocument()` are available globally

---

### Requirement: E2E Test Placement

The system SHALL store all end-to-end tests in the `e2e/` directory, organised by feature area.

#### Scenario: E2E directory structure

- **GIVEN** end-to-end tests covering different parts of the application
- **WHEN** new specs are added
- **THEN** they are placed in a subdirectory matching the feature area:
  - `e2e/auth/` - login, registration, email verification, password reset, logout, orphaned session, access control
  - `e2e/admin/` - admin flows, grouped by topic in `apartments/`, `hoa/`, `import/`, `settlements/`, `users/` and `votings/`; pages that span topics stay in `e2e/admin/`
  - `e2e/dashboard/` - tenant dashboard, charges, payments, settlements, votings, profile
  - `e2e/integrations/` - only flows that need a mocked external service

#### Scenario: E2E file naming

- **GIVEN** an E2E test file
- **WHEN** it is created
- **THEN** it is named `<feature>.spec.ts`

---

### Requirement: E2E Test Infrastructure

The system SHALL provide global setup and teardown that prepares known database states before each E2E run: the functional database `e2e` and the visual database `e2e_visual`. E2E code that queries the database directly SHALL load its SQL from files in `e2e/test-data/seed/`.

#### Scenario: Database seeding before run

- **GIVEN** the E2E suite is about to start
- **WHEN** `e2e/global-setup.ts` runs
- **THEN** the functional database and `e2e_visual` are created if missing, migrated, cleaned and seeded, so every run starts from the same state

#### Scenario: Database teardown after run

- **GIVEN** the E2E suite has finished
- **WHEN** `e2e/global-teardown.ts` runs
- **THEN** test data is cleaned from both databases

#### Scenario: External services disabled during E2E

- **GIVEN** the functional and visual app servers
- **WHEN** E2E tests run
- **THEN** Cloudflare Turnstile and SMTP (`SMTP_HOST`) are disabled via environment overrides on the functional server, SMTP is disabled on the visual server, and Google sign-in is disabled on the functional app, so UI flows are not blocked by external services

#### Scenario: Visual app shows the Google button

- **GIVEN** the visual app server
- **WHEN** it is started
- **THEN** it has dummy Google client credentials, so the login page renders the Google button, and no flow ever contacts Google

#### Scenario: Visual app stubs the Turnstile widget

- **GIVEN** the visual app server with dummy Turnstile credentials
- **WHEN** a visual test opens an auth page
- **THEN** the Cloudflare `api.js` request is intercepted and replaced with a visible, deterministic fake widget that never solves itself or contacts Cloudflare, so the challenge slot is part of the snapshot

#### Scenario: External services mocked on the integrations server

- **GIVEN** the integrations app server
- **WHEN** it is started
- **THEN** SMTP, Turnstile, Google and OpenTelemetry export are enabled and point at the local mock server, never at the real services

#### Scenario: E2E helper location

- **GIVEN** a helper shared by E2E specs
- **WHEN** it is added to `e2e/utils`
- **THEN** it goes in the folder of what it works on: `db`, `accounts`, `hoa`, `settlements`, `voting`, `page` or `mocks`

#### Scenario: Test data SQL kept in files

- **GIVEN** an E2E helper or spec that reads or writes the database directly
- **WHEN** it runs a query
- **THEN** the SQL is loaded from a file in `e2e/test-data/seed/` with `loadSql`, not written inline in TypeScript
- **AND** ESLint reports SQL written inline in `e2e/` code

#### Scenario: Functional and visual data are separate

- **GIVEN** the functional and visual suites run in the same invocation
- **WHEN** functional specs create, change or delete users and apartments
- **THEN** they write only to the `e2e` database, the functional seed creates no visual users, and visual tests read only `e2e_visual`

#### Scenario: Two app servers during local runs

- **GIVEN** a developer runs the E2E suite from one checkout without `PLAYWRIGHT_SKIP_WEBSERVER`
- **WHEN** the E2E script runs the production build and Playwright starts its web servers
- **THEN** the same build of the Go server (`bin/ekartoteka serve`, serving `web/dist`) runs for the functional app on port 3000 against `e2e`, the visual app on port 3001 against `e2e_visual`, and the integrations app on port 3002 against `e2e`; `E2E_SLOT` moves all three ports and database names together

### Requirement: E2E Test Scope

The system SHALL have end-to-end tests covering all primary user flows.

#### Scenario: Authentication flows

- **GIVEN** the auth E2E suite
- **WHEN** it runs
- **THEN** it covers: credentials login, Google OAuth (where applicable), user registration, email verification, password reset, logout, orphaned-session sign-out, and route-level access control

#### Scenario: Admin flows

- **GIVEN** the admin E2E suite
- **WHEN** it runs
- **THEN** it covers: listing and searching users, approving/rejecting users, listing/searching apartments, renaming an association, deactivating and activating an apartment, assigning apartments to users, and uploading import files

#### Scenario: Tenant dashboard flows

- **GIVEN** the dashboard E2E suite
- **WHEN** it runs
- **THEN** it covers: viewing assigned apartments, browsing charges and payments per apartment, and updating the user profile
- **AND** an apartment of another resident is refused on its charges and payments pages, offers no PDF, is missing from the lists, and sends a signed-out visitor to the login page

#### Scenario: Settlement import flows

- **GIVEN** the admin E2E suite
- **WHEN** it runs
- **THEN** it uploads settlement PDFs that the tests generate from fictional printed rows, and covers utility and annual settlements, the findings of the checks, several files at once, the clean import, the import without validation and the way to the tenant's page

#### Scenario: Voting flows

- **GIVEN** the admin, dashboard and integrations E2E suites
- **WHEN** they run
- **THEN** they cover drafting, publishing, closing and archiving a voting, meeting votes, results, the notice to owners, who may open a voting, the tenant's badge, dashboard card and ballot, and in the integrations suite the voting emails

---

### Requirement: E2E Browser Target

The system SHALL run the functional E2E tests on Chromium, Firefox and WebKit, each as its own desktop project and as a separate CI job.

#### Scenario: Browser projects

- **GIVEN** the Playwright configuration
- **WHEN** tests are executed
- **THEN** the `chromium`, `firefox` and `webkit` projects run the functional tests on their `Desktop Chrome`, `Desktop Firefox` and `Desktop Safari` profiles
- **AND** the admin tests run in `chromium-admin`, `firefox-admin` and `webkit-admin`, one test at a time, because they share seeded state

#### Scenario: Phone projects

- **GIVEN** the Playwright configuration
- **WHEN** tests are executed
- **THEN** the `chromium-mobile` (Pixel 7), `webkit-mobile` (iPhone 13) and `firefox-mobile` (Firefox at the Pixel 7 viewport, without touch emulation) projects run the functional tests, except the cron tests

#### Scenario: Default local run is Chromium only

- **GIVEN** a developer machine
- **WHEN** `pnpm test:e2e` is run
- **THEN** only the Chromium-based projects (`chromium*` and `visual-*`) run, and Firefox and WebKit run through `pnpm test:e2e:firefox`, `pnpm test:e2e:webkit` or the CI matrix

#### Scenario: Browser matrix in CI

- **GIVEN** the E2E workflow runs in CI
- **WHEN** it starts
- **THEN** each browser runs in its own job with its own database stack, so the browsers run in parallel
- **AND** the Chromium job starts the functional, visual and integrations apps with the mocks, while the Firefox and WebKit jobs start only the database and the functional app
- **AND** the Build stage builds the mocks image in parallel with the app image and uploads it, so the Chromium job loads it instead of building it
- **AND** the E2E jobs start only after the checks and the Build stage passed

#### Scenario: WebKit renders at scale factor 1

- **GIVEN** the `webkit`, `webkit-admin` and `webkit-mobile` projects
- **WHEN** they run
- **THEN** they use a device scale factor of 1 instead of the 2x and 3x of the Safari profiles, so software rendering on the CI runner can keep up

#### Scenario: Visual tests stay on Chromium

- **GIVEN** the visual regression projects
- **WHEN** they run
- **THEN** they run only on Chromium, because screenshot baselines are stored per browser

---

### Requirement: CI Behaviour

The system SHALL enforce stricter test behaviour in continuous integration environments.

#### Scenario: No `.only` in CI

- **GIVEN** the Playwright configuration with `forbidOnly: !!process.env.CI`
- **WHEN** a test file containing `test.only` or `describe.only` is pushed
- **THEN** the CI run fails immediately

#### Scenario: Retries in CI

- **GIVEN** a flaky E2E test in CI
- **WHEN** it fails on the first attempt
- **THEN** Playwright retries it up to 2 times before marking it as passed; no retries occur locally

#### Scenario: Flaky tests fail the run

- **GIVEN** the Playwright configuration with `failOnFlakyTests: true`
- **WHEN** a test fails on one attempt and passes on a retry
- **THEN** the run is reported as failed even though every test ended green, so the flake is fixed instead of hidden by the retry

---

### Requirement: Helm Chart Rendering Tests

The Helm chart SHALL be checked by `scripts/check-chart.sh` against the baseline values in `deploy/helm/atu-ekartoteka/ci/`: strict lint, rendering, kubeconform schema validation, structural assertions on the rendered kinds and hooks, and rejection of invalid values. The rendered manifests of every baseline SHALL match the committed snapshots in `deploy/helm/atu-ekartoteka/tests/snapshots/`, so a change to the rendered output fails the check with a diff until the snapshot is regenerated with `UPDATE_SNAPSHOTS=1 ./scripts/check-chart.sh` and reviewed. The render SHALL stay deterministic: fixed release name, namespace and kube version, the `0.0.0` chart version placeholder kept in the repo and no `lookup` or `.Capabilities` fields in the templates.

#### Scenario: A change alters the rendered manifests

- **GIVEN** a committed snapshot for a baseline values file
- **WHEN** a template or values change alters the rendered output
- **THEN** the check fails with the diff, and the regenerated snapshot is reviewed and committed together with the change

#### Scenario: A snapshot is missing

- **GIVEN** a baseline values file without a committed snapshot
- **WHEN** the check runs
- **THEN** it fails and points to the `UPDATE_SNAPSHOTS=1` regeneration command

#### Scenario: A schema download fails

- **GIVEN** the kubeconform validation of a rendered baseline
- **WHEN** downloading a schema fails, for example on a raw.githubusercontent.com error or rate limit
- **THEN** the check retries the validation up to three times, keeping the schemas the earlier attempts downloaded, and reports `schema <baseline>` only when a download still fails or the manifests are invalid

---

### Requirement: Visual Regression Tests

The system SHALL keep visual regression tests for the admin and tenant pages in `e2e/visual/`. These tests run against the visual app and its own database, so the data on screen is fixed.

#### Scenario: Admin pages are covered

- **GIVEN** the visual suite
- **WHEN** it runs
- **THEN** each admin page has a screenshot test at desktop and phone viewports: the HOA list, HOA apartments, apartment details, import, settings, users (pending, all as cards, all as a table, dark mode, create-user dialog) and users management

#### Scenario: Admin pages do not scroll horizontally

- **GIVEN** an admin visual test running on a phone viewport
- **WHEN** the page has finished loading
- **THEN** the document is no wider than the viewport

#### Scenario: Pinned page header is covered

- **GIVEN** the visual suite
- **WHEN** a tenant page is scrolled past its page header
- **THEN** the test waits for the scroll the deep link starts, asserts the header is pinned at that position, and compares the viewport with a snapshot in light and dark mode at desktop and phone viewports, with the navbar sticky as it is in the app

#### Scenario: Snapshot dates are stable

- **GIVEN** seeded visual users
- **WHEN** a snapshot shows their registration date
- **THEN** the creation timestamp is pinned in the seed, so the snapshot does not change between days

### Requirement: Streaming-Tolerant E2E Locators

End-to-end tests SHALL NOT assume a page contains one copy of its content right
after navigation. Locators that match text or inputs SHALL be visibility-aware, and
page navigation helpers SHALL wait for streamed content to settle and for
hydration before interacting.

#### Scenario: Navigating to a streamed page

- **WHEN** a test navigates to a page whose sections stream in
- **THEN** it interacts only after hidden streaming segments are gone

#### Scenario: Aborted navigation is recovered

- **GIVEN** a navigation the browser aborts because a server redirect or a soft navigation the app started replaces it
- **WHEN** `page.goto` rejects, including Firefox reporting the abort as `NS_ERROR_FAILURE`, `NS_BINDING_ABORTED` or only `<unknown error>`
- **THEN** the shared page fixture waits for the navigation that won to finish loading and for the streamed content and hydration, instead of failing the test

#### Scenario: Repeated navigations do not overtake each other

- **GIVEN** a test that opens the same page again after every link click, to follow several links in a row
- **WHEN** the client-side route change of a click is still rendering as the next `goto` is issued and aborts it
- **THEN** the test waits for the clicked page to settle before the next step and repeats the `goto` until the expected page is open, so a step never looks for its link on the page the previous click opened

#### Scenario: Login survives a lost form interaction

- **GIVEN** a fill or a Turnstile token that arrived before the login form was ready
- **WHEN** the login page reports the generic credential error or ignores the click
- **THEN** the login helper waits for the submit button to accept events before filling it, retries from a freshly loaded page, and sends a session that is already authenticated to its destination instead of filling the form again

#### Scenario: Actions wait for streamed content

- **GIVEN** a link click, a scroll or a reload that races a page that is still streaming or saving
- **WHEN** the click is lost, the reload is aborted, or the document is too short to scroll past the header
- **THEN** the test retries the action until the content it needs is on screen, instead of failing on the first attempt

#### Scenario: A confirmation dialog closes before the next assertion

- **GIVEN** a confirm dialog that renders in a portal with its own copy of the button that opened it
- **WHEN** a helper clicks the confirm button in the dialog
- **THEN** it waits for the dialog to close before the test asserts on the page, so a name the page and the dialog share cannot match two elements and fail on strict mode while the dialog animates out

#### Scenario: Measurements wait for animations

- **GIVEN** a test that measures an element or clicks at measured coordinates
- **WHEN** the page is still animating in
- **THEN** the test waits for every finite animation to end before measuring

#### Scenario: Tests act on data they own

- **GIVEN** projects that run in parallel against one database and specs that create and delete their own HOA
- **WHEN** a test needs a record it does not create itself
- **THEN** it opens the seeded record instead of the first row, so a record that another spec deletes mid-run cannot make the page show "not found"

#### Scenario: Accounts a test resets are not shared

- **GIVEN** specs that reset or change the password of a forced-password-change account
- **WHEN** they run in parallel in several projects
- **THEN** each project and spec file uses its own account, so one spec cannot reset or change the password of an account another spec is signed in with

### Requirement: Email Template Tests

Email templates SHALL be covered by unit tests and visual screenshot tests.

#### Scenario: Unit tests per template

- **GIVEN** each of the five template pairs
- **WHEN** the unit tests run
- **THEN** they assert that all placeholders are substituted, user-supplied values are HTML-escaped in HTML and left as is in text, links are absolute and based on `APP_URL`, and the text variant contains the same links and values

#### Scenario: Plain-text bodies are pinned

- **GIVEN** each of the five email types rendered with fixed inputs
- **WHEN** the unit tests run
- **THEN** the complete plain-text body is compared with a stored snapshot, so any wording or layout change fails until the snapshot is updated

#### Scenario: Email screenshots

- **GIVEN** the visual suite
- **WHEN** it runs
- **THEN** each email is rendered with fixed variables and compared with a stored screenshot at desktop and phone viewports

### Requirement: Integration E2E Specs

E2E specs in `e2e/integrations/` SHALL exercise SMTP, Google sign-in and Turnstile against local mocks. A flow that needs none of the mocked services SHALL be tested outside this directory.

#### Scenario: Emails are delivered

- **GIVEN** the integrations app with SMTP pointing at the mock
- **WHEN** a user registers, asks for the verification email again, requests a password reset, or an admin approves an account
- **THEN** the spec reads the captured message for that recipient and follows its link to complete the flow

#### Scenario: Voting emails

- **GIVEN** the integrations app with SMTP pointing at the mock
- **WHEN** an admin notifies owners of a voting, or an owner asks to cast a vote
- **THEN** the specs read the notice and the confirmation email, and cover that the emailed link casts the vote, lists only the answered apartments, works once, only for its owner and only while it and the voting are open
- **AND** specs about votes already cast write them to the database instead of sending an email

#### Scenario: Google sign-in

- **GIVEN** the Google mock configured with a user
- **WHEN** the user clicks the Google button on the login page
- **THEN** they are redirected through the mock and land in the application with the expected account state

#### Scenario: Turnstile outcomes

- **GIVEN** the Turnstile mock returns success or failure
- **WHEN** a user submits login or registration
- **THEN** the action succeeds with a valid token and is rejected with an invalid one

### Requirement: OpenTelemetry E2E Specs

E2E specs in `e2e/integrations/` SHALL verify that the integrations app, with OpenTelemetry enabled, keeps serving requests and exports the expected telemetry to the OTLP mock.

#### Scenario: Export endpoint set on the integrations server

- **GIVEN** the integrations app server
- **WHEN** it is started
- **THEN** `OTEL_EXPORTER_ENDPOINT` points at the mock's `/otlp` path, so every integration spec runs with traces, metrics and logs enabled

#### Scenario: Server keeps serving with telemetry enabled

- **GIVEN** the integrations app with OpenTelemetry enabled
- **WHEN** the readiness probe and pages are requested
- **THEN** the server answers them successfully, and the HTTP instrumentation creates no server span for the readiness probe

#### Scenario: Requests and queries are traced

- **GIVEN** an incoming request to an application route
- **WHEN** the spec reads the traces the mock received
- **THEN** a server span named `{METHOD} {path}` with `service.name` `atu-ekartoteka` exists, and a database span is a child of a server span in the same trace

#### Scenario: Log severity and trace correlation

- **GIVEN** a failed login, a successful login, or a registration that sends the verification email
- **WHEN** the spec reads the logs the mock received
- **THEN** each record has the severity of its log line (`WARN` for the failed login, `INFO` otherwise), and its trace id matches the server span of the request that wrote it

#### Scenario: Login metrics are exported

- **GIVEN** credentials logins with a valid password, a wrong password, an unknown email and an invalid Turnstile token
- **WHEN** the first metric export carrying them arrives
- **THEN** `ekartoteka.auth.login` has a point for each combination of `result` and `reason`, with `provider` `credentials`

#### Scenario: Registration, verification and password reset metrics are exported

- **GIVEN** a registration, the verification link it emails, and a completed password reset
- **WHEN** the metric export arrives
- **THEN** `ekartoteka.auth.registration`, `ekartoteka.auth.email_verification` and `ekartoteka.auth.password_reset` each count the success

#### Scenario: Admin action metrics are exported

- **GIVEN** an admin approves an account, assigns an apartment to an existing account, enters a meeting ballot and deletes a draft voting
- **WHEN** the metric export arrives
- **THEN** `ekartoteka.auth.account_status` has an `approved` point, `ekartoteka.auth.assignment` a `success` point, `ekartoteka.voting.meeting_ballot` an `added` point and `ekartoteka.voting.status_change` a `deleted` point

#### Scenario: Metrics are pushed quickly in the integration tests

- **GIVEN** the integrations app instance
- **WHEN** it starts
- **THEN** `OTEL_METRIC_EXPORT_INTERVAL` is a few seconds, so the metrics specs wait seconds for an export instead of a minute

#### Scenario: Invite metric is exported

- **GIVEN** an administrator invites the owner of an unassigned apartment
- **WHEN** the metric export arrives
- **THEN** `ekartoteka.auth.invite` has a `success` point

#### Scenario: Email metrics are exported

- **GIVEN** the verification, admin notification and password reset emails sent during the flows above
- **WHEN** the metric export arrives
- **THEN** `ekartoteka.email.sent` has a `success` point for the `verification`, `admin_notification` and `password_reset` types

#### Scenario: Row counts are exported as metrics

- **GIVEN** the integrations app
- **WHEN** the metric export arrives
- **THEN** `ekartoteka.db.size` has a data point for each tracked table, and the `user` count is at least one

### Requirement: Delivered Email Assertions

Integration specs that cause an email to be sent SHALL assert the message captured by the SMTP mock, not only the flow that follows it.

#### Scenario: Whole message is checked

- **GIVEN** an email captured by the SMTP mock
- **WHEN** a spec asserts it
- **THEN** it checks the recipient, the sender address, the exact subject, that the HTML and text parts are both non-empty and free of unresolved placeholders, that the expected content and the brand and primary colour are present, that every link in the HTML is on the app origin and also appears in the text part, and that the call-to-action link is present in both parts

#### Scenario: Every email type is delivered

- **GIVEN** the integrations app
- **WHEN** a user registers, a password reset is requested, an admin approves an account, a user signs in with Google for the first time, or an admin bulk-creates accounts
- **THEN** the verification, password reset, account approved, admin notification and account activation emails are each captured and asserted, and the activation email's temporary password signs the owner in

### Requirement: Login Snapshot Shows Google Sign-In

The login page visual tests SHALL render the Google sign-in button.

#### Scenario: Login snapshots

- **GIVEN** the visual app with Google credentials configured
- **WHEN** the login page is snapshotted in light and dark mode at desktop and phone viewports
- **THEN** the specs assert the Google button is visible and the snapshots include it

### Requirement: PDF Visual Regression Tests

The system SHALL keep pixel-level regression tests for the generated PDF documents in `e2e/visual/`. The tests SHALL render every page of each PDF to an image and compare it with a committed baseline image, at the desktop viewport only.

#### Scenario: PDF documents are covered

- **GIVEN** the visual suite
- **WHEN** it runs
- **THEN** the charge, payment, and current notice PDFs each have at least one rendered-page comparison

#### Scenario: Pixel differences fail the test

- **GIVEN** a rendered PDF page that differs from its baseline by more than the configured tolerance
- **WHEN** the visual test runs
- **THEN** the test fails and the actual image is written to the test results

#### Scenario: Visual app fixes the clock

- **GIVEN** a PDF test running against the visual app
- **WHEN** the PDF is generated
- **THEN** the app uses the fixed clock so the printed date matches the baseline on any day
