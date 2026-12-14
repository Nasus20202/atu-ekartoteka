# Configuration

The app is configured with environment variables. Locally they come from
`.env` (start from `.env.example`). With Docker, copy `.env.docker.example` to
`.env`; the compose files pass it to the containers. Secrets stay server-side:
they are read only by the Go server and are never sent to the browser.

Changing a variable needs a restart.

## The minimum

| Variable       | What it is                                                                                                              |
| -------------- | ----------------------------------------------------------------------------------------------------------------------- |
| `DATABASE_URL` | PostgreSQL connection string, e.g. `postgresql://user:pass@host:5432/atu_ekartoteka`.                                   |
| `AUTH_SECRET`  | Encrypts session cookies and signs tokens. Long and random (`openssl rand -base64 32`). Changing it signs everyone out. |
| `AUTH_URL`     | The public URL people open, e.g. `https://ekartoteka.example.com`.                                                      |

With `APP_ENV=production` the server does not start unless `AUTH_SECRET` is at
least 32 bytes long and `AUTH_URL` is set. `AUTH_URL` alone decides the address
used in redirects and whether cookies are marked `Secure`, so it must be the
address in the browser's address bar, with `https://` when the site is served
over HTTPS. Outside production an unset `AUTH_SECRET` is replaced by a random
one on every start (everyone is signed out by a restart) and an unset
`AUTH_URL` by `http://localhost:<PORT>`.

`DATABASE_URL` is passed to pgx unchanged, so any parameter pgx understands
works, for example `?search_path=<schema>` or `?pool_max_conns=<n>`.

## What turns on when

Each optional feature is enabled by its variables being set. Without them the
feature is off and the app still works.

| Feature        | Enabled by                                          | When it is off                                                                                       |
| -------------- | --------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| Email          | `SMTP_HOST`                                         | Nothing is sent. Each skipped email is logged with its message type only (full text in development). |
| Captcha        | `TURNSTILE_SITE_KEY` **and** `TURNSTILE_SECRET_KEY` | No captcha widget, no check on register, login, password reset.                                      |
| Google sign-in | `GOOGLE_CLIENT_ID` **and** `GOOGLE_CLIENT_SECRET`   | The Google button is hidden.                                                                         |
| Telemetry      | `OTEL_EXPORTER_ENDPOINT`                            | Nothing is exported.                                                                                 |
| Analytics      | `TRACKING_SCRIPT`                                   | No script is served.                                                                                 |
| Read replicas  | `DATABASE_REPLICA_URLS`                             | All queries go to `DATABASE_URL`.                                                                    |

Email matters for production. Registration, email verification, password
reset, account approval and the invitation of owners all send mail. Without
SMTP, a user who forgets a password has no way to reset it.

`.env.example` sets `SMTP_HOST` to the local mock (`localhost`, port `1025`,
no TLS, no AUTH), so mail is captured instead of sent. Clear `SMTP_HOST` to
turn sending off, or set your provider's host, port and credentials.

## Database

| Variable                              | Default | Notes                                                                                                                                           |
| ------------------------------------- | ------- | ----------------------------------------------------------------------------------------------------------------------------------------------- |
| `DATABASE_URL`                        | -       | Used for all writes, and for reads when there are no replicas.                                                                                  |
| `DATABASE_REPLICA_URLS`               | empty   | Comma-separated connection strings. Display reads go to the replicas, writes to `DATABASE_URL`; reads that guard a write always use the writer. |
| `READER_STICKY_WINDOW`                | `5s`    | Read-your-writes window: after a successful mutation the client reads from the writer for this long (Go duration).                              |
| `DATABASE_MAX_REPLICA_LAG`            | unset   | Replicas lagging further than this are skipped (Go duration); unset disables the check.                                                         |
| `DATABASE_POOL_MAX`                   | unset   | Connections per pool: the primary and each replica each get their own pool. Unset keeps pgxpool's default (or `pool_max_conns` in the URL).     |
| `DATABASE_POOL_CONNECTION_TIMEOUT_MS` | `5000`  | How long a query waits for a free connection before failing.                                                                                    |
| `RUN_MIGRATIONS_ON_STARTUP`           | `false` | Docker image only. When `true`, the container runs `ekartoteka migrate` before starting.                                                        |

For the PostgreSQL container in `docker-compose.prod.yaml`, `POSTGRES_USER`,
`POSTGRES_PASSWORD`, `POSTGRES_DB` and `POSTGRES_PORT` set the database up on
first start.

## Email

| Variable                 | Default               | Notes                                                                                                                        |
| ------------------------ | --------------------- | ---------------------------------------------------------------------------------------------------------------------------- |
| `SMTP_HOST`              | unset                 | Turns sending on.                                                                                                            |
| `SMTP_PORT`              | `465`                 | The compose files default to `587`.                                                                                          |
| `SMTP_SECURE`            | `true`                | Anything except `false` means implicit TLS (port 465). Set `false` for STARTTLS (587). The compose files default to `false`. |
| `SMTP_USER`, `SMTP_PASS` | unset                 | Credentials.                                                                                                                 |
| `EMAIL_FROM`             | `noreply@example.com` | Must be an address your SMTP provider lets you send from.                                                                    |
| `EMAIL_FROM_NAME`        | unset                 | Display name of the sender.                                                                                                  |
| `APP_URL`                | unset                 | Base of the links inside emails. Set it to the same value as `AUTH_URL`.                                                     |

In production the SMTP server's TLS certificate must be valid. In development
invalid certificates are accepted.

## Captcha and Google

**Turnstile** - create a widget in the Cloudflare dashboard and set both keys.
When both are set, a missing or invalid token is refused, and so is a request
for which Cloudflare cannot be reached. Setting only one key leaves the captcha
off. `.env.example` uses Cloudflare's test keys, `1x00000000000000000000AA` and
`1x0000000000000000000000000000000AA`. The site key `2x00000000000000000000AB`
makes the widget fail every time, to try the refusal path.

**Google** - in Google Cloud Console, create OAuth credentials, add
`<AUTH_URL>/api/auth/callback/google` as a redirect URI, and set the client ID
and secret.

`.env.example` sets `TURNSTILE_VERIFY_URL` and `GOOGLE_ISSUER_URL` to the local
mocks, next to Cloudflare's test keys and a dummy Google client, so local work
needs no accounts. See [Testing](testing.md#local-mocks). To use real services,
set the real keys and credentials and remove those two variables. Do not set
them in production: captcha checks and Google sign-in would go to the mock.

## Analytics

`TRACKING_SCRIPT` is JavaScript that runs on every page, served from
`/api/tracking`. `TRACKING_ORIGINS` is a space-separated list of origins the
script may load from or send data to; the Content Security Policy blocks
anything not listed. See `.env.example` for Plausible and Umami snippets.

Only add a script you trust. An analytics script that stores or reads data in the
browser needs the visitor's consent first, and the privacy policy must describe
it (see [privacy policy](privacy-policy.md)).

## Reverse proxy

| Variable            | Default | Notes                                                                                                                                                                                                                                                                                    |
| ------------------- | ------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `TRUSTED_PROXIES`   | empty   | Comma-separated addresses or CIDR ranges of the proxies in front of the app. The client address (used by the per-address rate limits) is taken from `X-Forwarded-For` only for requests that come through one of them. Empty: the connection address is used and the header is ignored.  |
| `HTTP_IDLE_TIMEOUT` | `2m`    | How long an idle keep-alive connection stays open (Go duration). Behind a gateway, set it above the gateway's upstream idle timeout (Envoy Gateway defaults to 1h), for example `2h`; a shorter value lets the gateway reuse a connection the app has closed, and the client gets a 503. |

## Logging and telemetry

| Variable                          | Default                                           | Notes                                                                                                               |
| --------------------------------- | ------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------- |
| `LOG_LEVEL`                       | `debug` in development, `info` otherwise          | `debug`, `info`, `warn`, `error`.                                                                                   |
| `ENABLE_TEST_LOGS`                | `false`                                           | Test runs are silent unless this is `true`.                                                                         |
| `OTEL_EXPORTER_ENDPOINT`          | unset                                             | OTLP endpoint for traces, metrics and logs: `http://localhost:4318` for HTTP, or `http://localhost:4317` with gRPC. |
| `OTEL_EXPORTER_OTLP_PROTOCOL`     | `http/protobuf`                                   | `grpc` or `http/protobuf`. Match the endpoint port: 4317 for gRPC, 4318 for HTTP.                                   |
| `OTEL_METRIC_EXPORT_INTERVAL`     | `60000`                                           | How often metrics are pushed, in milliseconds.                                                                      |
| `OTEL_SERVICE_NAME`               | `atu-ekartoteka`                                  | Service name in the telemetry backend.                                                                              |
| `OTEL_RESOURCE_ATTRIBUTES`        | unset                                             | Extra resource attributes, standard OpenTelemetry format.                                                           |
| `K8S_NAMESPACE`                   | unset                                             | Sets the `k8s.namespace.name` resource attribute on every signal.                                                   |
| `K8S_POD_NAME`                    | unset                                             | Sets the `k8s.pod.name` resource attribute on every signal.                                                         |
| `OTEL_GO_X_RUNTIME_METRICS_OPTIN` | `go.memory.gc.cycles,go.memory.gc.pause.duration` | Opt-in Go runtime metrics; the default feeds the dashboard's GC panel.                                              |

## Docker only

| Variable    | Where used                 | Notes                                                                                              |
| ----------- | -------------------------- | -------------------------------------------------------------------------------------------------- |
| `APP_PORT`  | `docker-compose.prod.yaml` | Host port for the app (default `3000`).                                                            |
| `APP_IMAGE` | `docker-compose.prod.yaml` | Image to run. Defaults to the published image.                                                     |
| `WEB_DIR`   | all                        | Where the server finds the built SPA. Defaults to `web/dist`, set to `/app/web/dist` in the image. |
| `APP_ENV`   | all                        | Set to `production` by the compose files and Dockerfile.                                           |
