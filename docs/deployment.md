# Deployment

How to run the app on a server, upgrade it, and see what it is doing.

The app ships as a Docker image (`ghcr.io/nasus20202/atu-ekartoteka`): one Go
binary and the built SPA. It needs a PostgreSQL database and nothing else.
There are two compose files:

| File                       | Use it for                                                                                                                                               |
| -------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `docker-compose.prod.yaml` | A real installation. Runs the published image, configurable database credentials.                                                                        |
| `docker-compose.yaml`      | Trying the whole stack locally. Builds the image from source, fixed database credentials (`atu_user` / `atu_password`), database port published on 5432. |

## Install

```bash
cp .env.docker.example .env
```

Edit `.env`. At minimum:

- `POSTGRES_PASSWORD` - a strong password for the database.
- `AUTH_SECRET` - `openssl rand -base64 32` (at least 32 bytes; the server
  refuses to start in production without it).
- `AUTH_URL` and `APP_URL` - the public URL, for example
  `https://ekartoteka.example.com`.
- `SMTP_*`, `EMAIL_FROM` - so the app can send email. See
  [Configuration](configuration.md).

Captcha (`TURNSTILE_*`) and Google sign-in (`GOOGLE_*`) are off while their
variables are empty. Set the Turnstile keys on a public installation, so
registration, login and password reset are protected from bots.

Then:

```bash
docker compose -f docker-compose.prod.yaml up -d
docker compose -f docker-compose.prod.yaml ps
```

The app listens on `APP_PORT` (default 3000). Put a reverse proxy with HTTPS in
front of it; the app sends HSTS and Content Security Policy headers, so it
is meant to be served over HTTPS. Set `AUTH_URL` to the public `https://`
address: the app does not read the proxy's forwarded headers.

Register the first account at `/register`: while no administrator exists it
becomes one. Do this right after deploying, before anyone else can.

### What runs

| Service                 | What it does                                                                         |
| ----------------------- | ------------------------------------------------------------------------------------ |
| `db`                    | PostgreSQL with a named volume (`postgres_data`).                                    |
| `ekartoteka-migrations` | Runs `bin/ekartoteka migrate` once and exits. The app starts only after it succeeds. |
| `ekartoteka`            | The app. Healthy when `/api/health/readiness` answers.                               |
| `otel-lgtm`             | Optional Grafana stack. Start it with `--profile otel`, see [Telemetry](#telemetry). |

Migrations run as a separate job, not at app start, so a failed migration shows
up in `docker compose logs ekartoteka-migrations` instead of looping the app. If
you prefer the app to migrate itself, set `RUN_MIGRATIONS_ON_STARTUP=true`; with
several app containers each will try to migrate, so use it for a single
instance only.

### The migration job

The job runs `bin/ekartoteka migrate`, which applies the pending SQL
migrations from `migrations/` (goose format, embedded in the binary) under a
database session lock. Migration history is in the `goose_db_version` table.
The schema is one baseline migration; there is no adoption of older
migration histories.

**Staging reset for this release:** staging is rebuilt from scratch - drop
the staging database, run the migrations job on the empty database, then
re-import the data through the admin import. Production has no database to
carry over. The Kubernetes migrations job runs
`/app/bin/ekartoteka migrate` directly.

### Read replicas (staging)

Staging runs CloudNativePG with async streaming replication:
`DATABASE_URL` points at the `-rw` service and `DATABASE_REPLICA_URLS` at
the `-ro` service. Lag on the replica is real (seconds), so routing
follows the rule in `AGENTS.md`: display reads may use the replica, every
read that guards a write uses the writer, and a client that just mutated
data reads from the writer for `READER_STICKY_WINDOW` (default `5s`).
A replica that cannot be reached falls back to the writer with a warning
log and the `ekartoteka.db.reader_fallback` metric (labelled by pool); health
and readiness then report `degraded`, not failure. A writer outage still
fails readiness. Set `DATABASE_MAX_REPLICA_LAG` (for example `10s`) to
skip replicas lagging further than that; `ekartoteka.db.replica_lag` is
exported per reader pool.

Verify the split on staging:

- Grafana: DB spans and pool metrics carry `db.client.connection.pool.name`
  (`writer`, `reader-0`, ...); `ekartoteka.db.reader_fallback` stays at 0 and
  `ekartoteka.db.replica_lag` shows the current lag.
- Make a change in the admin UI and immediately reload the list: it must
  show the change (sticky window), then keep showing it from the replica.
- Browser dev tools: the answer to a save carries the
  `ekartoteka_writer_sticky` cookie, also when the answer has a JSON body;
  the read-only POSTs (the sign-in, the session refresh, the sign-out, the
  browser telemetry, the import validation, the settlement preview and the
  voting notification) do not.

## Releasing

The version is the git tag (`vX.Y.Z`); no package.json carries a version
field. `.github/workflows/release.yaml` (manual dispatch on `main`, with
a major/minor/patch increment) computes the next tag from the latest one,
prepends the `CHANGELOG.md` entry, commits it as
`ci: bump version to vX.Y.Z`, tags and publishes the GitHub release. The
image build stamps that version into the binary (`VERSION` build-arg ->
`-ldflags -X`), `GET /api/version` reports it, and the SPA footer shows
it from the API. Latest tag when this was written: v0.11.3, so the next
minor release is v0.12.0.

## Upgrade

1. Read [`CHANGELOG.md`](../CHANGELOG.md) for configuration changes.
2. **Back up the database** (see [Backups](#backups)).
3. Pull the new image and restart:

   ```bash
   docker compose -f docker-compose.prod.yaml pull
   docker compose -f docker-compose.prod.yaml up -d
   ```

   The migrations service runs first, then the app starts.

Migrations only go forward. To go back to an earlier version, restore the
backup taken in step 2.

Without Docker, run `bin/ekartoteka migrate` against the production database
before starting the new build.

## Backups

All state is in PostgreSQL. Dump it regularly and before every upgrade:

```bash
docker exec atu-postgres-prod pg_dump -U atu_user atu_ekartoteka > backup.sql
```

(Use the container name and user from your own setup.) Restore into an empty
database with `psql`. A volume snapshot of `postgres_data` also works, with the
database stopped. Test a restore at least once.

## Health checks

| Endpoint                | Answers                                             | Use it for                          |
| ----------------------- | --------------------------------------------------- | ----------------------------------- |
| `/api/health/liveness`  | The process is up. Does not touch the database.     | Restarting a hung container.        |
| `/api/health/readiness` | The database answers. Returns 503 when it does not. | Taking an instance out of rotation. |
| `/api/health`           | Both.                                               | Uptime monitors.                    |

Docker uses the readiness endpoint for the container's health status.

## Scheduled jobs

The app schedules its own jobs; there is no external cron to configure. Both
run every hour and delete expired rows:

- `cleanup-verifications` - expired email verification tokens.
- `cleanup-password-resets` - expired password reset tokens.

Each run is claimed in the database first, so with several app instances a job
still runs once per tick.

## Logs

The app writes structured logs to stdout: production JSON with `ts`
(RFC3339), `level`, `logger` (such as `auth`, `import:handler` or
`cron.scheduler`), `caller`, `msg` and `error`, plus `trace_id`,
`span_id`, `request_id` and `user_id` from the request context when
present; in development a readable console form of the same fields.
Set `LOG_LEVEL` to change the amount.

Passwords, tokens and secrets are not logged. Failed sign-ins are logged as
warnings with the reason, identifying the account by ID, so treat the logs as
personal data. The browser only ever sees a generic message, so the login page
does not reveal which accounts exist.

With `docker compose logs -f ekartoteka` you can follow them live.

## Telemetry

If `OTEL_EXPORTER_ENDPOINT` is set, the app exports traces, metrics and logs
over OTLP, as HTTP/protobuf by default or over gRPC with
`OTEL_EXPORTER_OTLP_PROTOCOL=grpc`. `docker compose --profile otel up -d` starts
a Grafana stack (Grafana on port 3001) with the dashboards from `grafana/`. If
the endpoint is unreachable the app keeps working and the data is dropped.

The compose files default `OTEL_EXPORTER_ENDPOINT` to `http://otel-lgtm:4318`,
the service from the `otel` profile. Without that service the export fails
quietly and the app is unaffected; set the variable to your own collector to
send the data elsewhere. Metrics are pushed every 60 seconds; set
`OTEL_METRIC_EXPORT_INTERVAL` (milliseconds) to change that.

With telemetry on, the browser sends its traces and web vitals too, through
the app: `POST /api/telemetry/traces` and `/api/telemetry/logs` (same origin,
no CSP change). The app forwards them to the collector on the same protocol as
its own exports. Each page view is a `page <route>` span with its API calls
under it, joined to the server spans; web vitals arrive as `browser.web_vital`
log records. They appear as service `<OTEL_SERVICE_NAME>-web`. The server
validates every record, keeps only the method, path and status of calls and
the web vital values, refuses an export with anything else, and rate-limits
the endpoints (60 posts a minute per address). Calls
to Turnstile and Google are client spans under the request that made them.

## Email

Without `SMTP_HOST` the app does not send email; each skipped message is
logged with its type only (the full text is logged in development). Test the SMTP settings by registering an
account and checking that the verification email arrives, and make sure
`EMAIL_FROM` is allowed by your provider.

## API documentation (Swagger UI)

The OpenAPI documentation is served at `/swagger/index.html` (spec at
`/swagger/doc.json`), generated from the registered routes. It is behind the
admin policy, so only a signed-in admin can open it, in every environment.

The container image is distroless static (`gcr.io/distroless/static:nonroot`, pinned by digest; the tag follows the current Debian, so Renovate's digest updates move it; the binary is fully static, so no glibc is needed); its HEALTHCHECK
runs the binary's own `healthcheck` command against the readiness endpoint.
