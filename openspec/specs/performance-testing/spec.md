# Capability: Performance Testing

## Purpose

Guards response times and error rates under concurrent load. k6 scenarios run in CI against the production Docker image, so a change that slows the app or makes it fail under load is caught before the image is published.

## Stack

- **Load tool**: k6 (`perf/load-test.ts`), version pinned in `.github/workflows/test-and-build.yaml`
- **Target**: the Docker image started with `docker-compose.e2e.yaml` and seeded with `e2e/utils/seed-test-data.ts` (admin account) and `perf/seed/seed-perf-data.ts` (production-sized dataset)
- **Configuration**: peak load and timing in `perf/lib/config.ts`, latency limits in `perf/lib/thresholds.ts`
- **Dependencies**: `perf/` is its own pnpm workspace package (`perf/package.json`) that holds the k6 type package; the k6 binary is not an npm dependency and is installed in CI

---

## Requirements

### Requirement: Scenarios

The load test SHALL exercise the main traffic types at the same time.

#### Scenario: Public pages

- **GIVEN** an anonymous visitor
- **WHEN** the `public` scenario runs
- **THEN** it requests `/api/health`, `/api/config/turnstile`, `/login`, `/register` and `/forgot-password` at a fixed arrival rate

#### Scenario: Credential logins

- **GIVEN** the seeded tenant accounts
- **WHEN** the `login` scenario runs
- **THEN** each iteration clears its cookies and signs in as a random tenant through the credentials provider, so every iteration pays for a full bcrypt comparison

#### Scenario: Tenant journey

- **GIVEN** a signed-in tenant (each virtual user signs in once, as its own tenant)
- **WHEN** the `user_journey` scenario runs
- **THEN** it visits the dashboard, charges, the tenant's apartment charges, payments, the tenant's payment details for a random seeded year, the tenant's apartment settlements and profile pages with think time between them, reading each streamed response to its end

#### Scenario: Admin journey

- **GIVEN** a signed-in admin
- **WHEN** the `admin_journey` scenario runs
- **THEN** it calls the JSON reads behind the admin apartments, users and import pages, for a random HOA and apartment each iteration

#### Scenario: Settlement import preview

- **GIVEN** a signed-in admin
- **WHEN** the `import_preview` scenario runs
- **THEN** it previews six copies of a real settlement printout per iteration at a fixed arrival rate against the read-only preview endpoint, so the PDF parse cost is guarded by the scenario and per-endpoint thresholds

### Requirement: Production-Sized Dataset

The load test SHALL run against a dataset of production scale, so query cost reflects table size and virtual users do not all read the same cached rows.

#### Scenario: Seeded volume

- **GIVEN** the default seed
- **WHEN** `perf/seed/seed-perf-data.ts` runs
- **THEN** it creates 100 HOAs with 100 apartments each, 1000 tenants owning evenly spaced apartments, and 200 charges, 3 notifications, 6 payment years, 12 utility settlements (each with summaries, lines and meter readings) and 6 annual cost settlements with their items per apartment

#### Scenario: Fast loading

- **GIVEN** the default seed
- **WHEN** it loads the charges
- **THEN** it inserts them over parallel connections, so the 2 million rows take well under a minute

#### Scenario: Overridable volume

- **GIVEN** a developer who needs a smaller or larger dataset
- **WHEN** they set `PERF_SEED_*` variables for the seed and `PERF_TENANTS` / `PERF_APARTMENTS` for k6
- **THEN** both use the same sizes

---

### Requirement: Increasing Load Profile

Every scenario SHALL reach its peak load gradually, so the results show how latency grows with load rather than only at a single level.

#### Scenario: Stepped ramp

- **GIVEN** a scenario with a peak load (virtual users or iterations per second)
- **WHEN** the test runs
- **THEN** the load rises to 25%, 50%, 75% and 100% of the peak, holding each step, then holds the peak and drains to zero

#### Scenario: Overridable load

- **GIVEN** a developer or CI job that needs a different load
- **WHEN** it sets `PERF_USER_VUS`, `PERF_ADMIN_VUS`, `PERF_PUBLIC_RATE`, `PERF_LOGIN_RATE` or the `PERF_*` step durations
- **THEN** the test uses those values instead of the defaults

---

### Requirement: Thresholds

The run SHALL fail when the app returns errors or responds slower than the agreed limits.

#### Scenario: Errors

- **GIVEN** a completed run
- **WHEN** more than 0.1% of requests fail or of checks fail
- **THEN** the run fails

#### Scenario: Schedule kept

- **GIVEN** the arrival-rate scenarios (`public`, `login`)
- **WHEN** k6 cannot start an iteration on time because all virtual users are busy
- **THEN** the dropped iteration is counted and any dropped iteration fails the run

#### Scenario: Latency per scenario

- **GIVEN** the requests of one scenario
- **WHEN** their average or p95 duration exceeds that scenario's limit
- **THEN** the run fails

#### Scenario: Latency per endpoint

- **GIVEN** a tracked endpoint (the dashboard pages, the admin pages and lists, and login)
- **WHEN** its p95 duration exceeds its limit
- **THEN** the run fails, even if the scenario as a whole stays within its limit

#### Scenario: Limits follow measurements

- **GIVEN** the limits in `perf/lib/thresholds.ts`
- **WHEN** they are set or changed
- **THEN** each is twice the value measured in CI at peak load times that metric's run-to-run spread across recent CI runs (worst over median, at least 1.25), rounded up, with a floor of 10ms (avg) and 50ms (p95) because runner stalls reach the p95 of millisecond endpoints, so a 2-3x slowdown of a slower endpoint and a 10x slowdown of a millisecond one fail while a slower shared runner does not

#### Scenario: Slow runner

- **GIVEN** a CI run whose thresholds fail
- **WHEN** the job sees the failure
- **THEN** it runs the load test once more and fails only if that run fails too, so a runner stall that slows one run does not fail the job while a regression, which slows every run, does

#### Scenario: Removed route

- **GIVEN** an API route that was deleted
- **WHEN** the run starts
- **THEN** no scenario requests it and no threshold refers to it

### Requirement: Reporting

Each run SHALL publish a readable summary.

#### Scenario: Job summary

- **GIVEN** a completed run, passing or failing
- **WHEN** CI finishes the performance job
- **THEN** `perf-results/summary.md` (peak load, request and iteration counts, dropped iterations, time to first byte, data received and every threshold with its observed values) is added to the job summary and to the performance section of the pull request's `CI results` comment, and `perf-results/` is uploaded as an artifact

#### Scenario: Failure logs

- **GIVEN** a failed performance job
- **WHEN** application logs are printed
- **THEN** only the last lines are shown, so the k6 summary stays readable

### Requirement: Streamed Page Checks

A page request SHALL pass only when the response is the page, not a redirect that
was sent after the shell. A page check SHALL verify the status and that the body
carries no redirect marker.

#### Scenario: Expired session

- **GIVEN** a virtual user whose session no longer works
- **WHEN** it requests a streamed page and the server redirects after sending the shell
- **THEN** the check fails although the status is 200
