# Capability: Observability

## Purpose

Provides structured logging, distributed tracing, and metrics collection so that the application's behaviour can be understood, debugged, and monitored in production. Logs are written by zap, traces and metrics are produced with the OpenTelemetry Go SDK, and all of them are exported over OTLP to a configurable collector, over gRPC or HTTP/protobuf as `OTEL_EXPORTER_OTLP_PROTOCOL` selects. The system degrades gracefully: if no collector endpoint is configured, telemetry is disabled and no errors are raised.

---

## Requirements

### Requirement: Structured Logging

The server SHALL emit structured logs with zap as JSON lines on stdout, carrying the message, level, UTC timestamp and the logger name.

#### Scenario: Log output format

- **GIVEN** any server code that logs through `logging.New`
- **WHEN** a log statement is emitted
- **THEN** it is written as a single JSON object with the keys `msg`, `level`, `ts` (UTC, millisecond ISO form), `logger` (the logger name) and `caller`, plus the fields passed to the call

#### Scenario: SPA log lines

- **GIVEN** browser code logging through the SPA logger in `web/src/lib/platform/logging`
- **WHEN** a log line is written
- **THEN** it goes to the console with its fields censored (personal-data fields are redacted and errors reduced to name, code and redacted message), with no logging library such as pino

#### Scenario: Log levels

- **GIVEN** the `LOG_LEVEL` environment variable
- **WHEN** the server starts
- **THEN** only entries at or above the configured level are written, to stdout and to the OpenTelemetry log export alike; without `LOG_LEVEL` the level is `info`, or `debug` when `APP_ENV` is `development`

#### Scenario: Logger naming

- **GIVEN** a module that needs logging
- **WHEN** it calls `logging.New("auth.google")`
- **THEN** every line from that module carries `"logger": "auth.google"`, so log aggregation can filter by subsystem

#### Scenario: Request correlation

- **GIVEN** a log line written while a request is handled
- **WHEN** the request has a request ID, a trace or a signed-in account
- **THEN** the line carries `request_id`, `trace_id` and `user_id` for the fields that are known

#### Scenario: Trace correlation with OpenTelemetry

- **GIVEN** OpenTelemetry is initialised (OTLP endpoint set)
- **WHEN** a log entry is emitted with a context that carries a span
- **THEN** the record also carries the active `trace_id` and `span_id`, so logs and traces can be correlated

#### Scenario: Access log

- **GIVEN** any request handled by the server
- **WHEN** the response is written
- **THEN** the request produces one access log line from the HTTP layer

---

### Requirement: Distributed Tracing

The server SHALL produce OTLP traces when `OTEL_EXPORTER_ENDPOINT` is set.

#### Scenario: SDK initialisation

- **GIVEN** `OTEL_EXPORTER_ENDPOINT` is set at server start
- **WHEN** telemetry is set up
- **THEN** the trace, metric and log exporters send OTLP/HTTP protobuf to `{OTEL_EXPORTER_ENDPOINT}/v1/traces`, `/v1/metrics` and `/v1/logs` (the default protocol)

#### Scenario: gRPC exporter

- **GIVEN** `OTEL_EXPORTER_ENDPOINT` is set and `OTEL_EXPORTER_OTLP_PROTOCOL` is `grpc`
- **WHEN** telemetry is set up
- **THEN** the trace, metric and log exporters send OTLP/gRPC to `{OTEL_EXPORTER_ENDPOINT}` as it is, without a signal path
- **AND** any other protocol value logs a warn line and the exporters use `http/protobuf`

#### Scenario: No endpoint configured

- **GIVEN** `OTEL_EXPORTER_ENDPOINT` is absent or empty
- **WHEN** telemetry is set up
- **THEN** no SDK is started; a single info log "OTEL_EXPORTER_ENDPOINT not set, skipping OpenTelemetry" is written; the server continues normally

#### Scenario: HTTP instrumentation

- **GIVEN** an incoming request to a path under `/api/`
- **WHEN** the request is processed
- **THEN** a server span is created, named `METHOD /route` with the matched route pattern; when no specific pattern matched, the name is `METHOD` followed by the path with UUID, cuid and numeric segments replaced by `/*`

#### Scenario: Query strings are dropped from span names

- **GIVEN** a request with a query string
- **WHEN** its span name is built
- **THEN** the query string is removed from the name

#### Scenario: Health check exclusion

- **GIVEN** an incoming request to `/api/health` or a path below it
- **WHEN** the request is instrumented
- **THEN** no span is created for that request

#### Scenario: Only the API is traced

- **GIVEN** a request outside `/api/` (a page, the static shell; a static file; any other path) or a browser telemetry post to `/api/telemetry`
- **WHEN** the request is instrumented
- **THEN** no span and no request metric is recorded for it

#### Scenario: Status code of the answer

- **GIVEN** a traced request answered with any status (200, a 404 from an unknown route, a 500)
- **WHEN** its span and request metric are recorded
- **THEN** `http.response.status_code` is the status the client received

#### Scenario: Database query tracing

- **GIVEN** a SQL statement run through the pgx pool
- **WHEN** the query is traced by `otelpgx`
- **THEN** a span is created for the statement under the context it was run with, named `OPERATION QueryName` from the sqlc `-- name:` comment (such as `SELECT GetAccountByID`), or the bare operation for any other statement; the `db.operation.name` on metrics stays the bare operation

#### Scenario: Runtime metrics

- **GIVEN** telemetry is set up
- **WHEN** the Go runtime runs
- **THEN** the Go runtime instrumentation exports runtime metrics (goroutines, memory and garbage collection) through the metric pipeline

#### Scenario: Graceful shutdown

- **GIVEN** the process receives a termination signal
- **WHEN** the server shuts down
- **THEN** the returned shutdown function flushes and stops the trace, metric and log exporters before the process exits

#### Scenario: Calls to third-party APIs

- **GIVEN** a request that calls Turnstile or Google
- **WHEN** the call is made
- **THEN** it is a CLIENT span named `METHOD host` under the request's span, no trace context is sent to the third party, and the recorded URL carries no query

---

### Requirement: Browser Telemetry

When telemetry is on, the server SHALL announce `/api/telemetry` to the SPA in the page head, and the SPA SHALL send one span per page view with the page's `/api/` calls under it (their trace context continues on the server) to `/api/telemetry/traces`, and the web vitals to `/api/telemetry/logs`, as OTLP/HTTP protobuf. The server SHALL forward the accepted data to the collector on the protocol of its own exports, and SHALL treat the data as untrusted: it rebuilds every record from validated fields only, under its own resource (service `<service>-web`) and scope, and refuses an export with any invalid record whole.

#### Scenario: Telemetry off

- **GIVEN** telemetry is not configured
- **WHEN** a page is served
- **THEN** the head does not announce the endpoint, the SPA neither loads the telemetry code nor sends anything, and the endpoints accept and drop what they get

#### Scenario: One trace per page view

- **GIVEN** telemetry is on and a signed-in user opens a page
- **WHEN** the page calls the API
- **THEN** each call is a CLIENT span under a `page <route>` span (the route pattern of the target path, such as `page /dashboard/charges/$apartmentId`, named when the navigation starts) and the server spans of the calls belong to the same trace; navigating to another path starts a new trace, and other URLs (files, third parties) are not traced

#### Scenario: Validation

- **GIVEN** an export to `/api/telemetry/traces` or `/api/telemetry/logs`
- **WHEN** a record has a bad trace or span id, a span kind other than internal or client, a time more than an hour from now or a span longer than an hour, a name other than `page <route>` or an HTTP method, a fetch span to a URL outside `/api/` or with an unknown method or status, or is a log record other than a known web vital with a valid name, rating, value and id
- **THEN** the export is refused with 400 and nothing of it is forwarded

#### Scenario: Only allowed fields are forwarded

- **GIVEN** a valid export carrying other attributes, events, a resource or a body
- **WHEN** it is forwarded
- **THEN** spans keep only the method, the URL path and the status (page spans the route), a fetch span is renamed `METHOD /api/path` with UUID, cuid and numeric segments replaced by `/*`, like a server span, web vitals only their name, rating, value, delta, id and navigation type, and the resource is the server's

#### Scenario: Limits

- **GIVEN** posts to the browser telemetry endpoints
- **WHEN** one address sends more than 60 a minute, a body is over 256 KiB or an export has more than 512 records
- **THEN** the request is refused (429, 413 or 400) and nothing is forwarded

---

### Requirement: Resource Attribution

Telemetry signals SHALL be tagged with resource attributes that identify the service and, optionally, its Kubernetes context.

#### Scenario: Required attributes

- **GIVEN** any exported span, metric, or log record
- **WHEN** it arrives at the collector
- **THEN** it carries `service.name` (defaulting to `atu-ekartoteka`, overridable via `OTEL_SERVICE_NAME`) and `service.version` (the version stamped into the binary from `package.json` at build time)

#### Scenario: Kubernetes attributes

- **GIVEN** `K8S_NAMESPACE` and `K8S_POD_NAME` environment variables are set
- **WHEN** telemetry is set up
- **THEN** the resource also includes `k8s.namespace.name` and `k8s.pod.name`

---

### Requirement: Authentication Metrics

Authentication events SHALL be counted and exposed as OTLP metrics under the `ekartoteka.auth` meter.

#### Scenario: Login counter

- **GIVEN** a login attempt completes (success or failure)
- **WHEN** the login is recorded
- **THEN** the `ekartoteka.auth.login` counter is incremented with attributes:
  - `provider`: `credentials` | `google`
  - `result`: `success` | `failure`
  - `reason` (only on failure): one of `invalid_credentials`, `user_not_found`, `no_password`, `invalid_turnstile`, `missing_turnstile`, `google_email_unverified`, `google_error`

#### Scenario: Registration counter

- **GIVEN** a new user account is created
- **WHEN** the registration is recorded
- **THEN** the `ekartoteka.auth.registration` counter is incremented with `provider` and `result`

#### Scenario: Password reset counter

- **GIVEN** a password reset is requested or completed
- **WHEN** the result is recorded
- **THEN** the `ekartoteka.auth.password_reset` counter is incremented with `result`

#### Scenario: Email verification counter

- **GIVEN** an email verification attempt is processed
- **WHEN** the result is recorded
- **THEN** the `ekartoteka.auth.email_verification` counter is incremented with `result`

#### Scenario: Invite counter

- **GIVEN** an administrator invites the owners of unassigned apartments and the accounts are created
- **WHEN** the batch is recorded once
- **THEN** the `ekartoteka.auth.invite` counter is incremented by the number of accounts for each `result` above zero:
  - `success`: the account was created and its activation email delivered
  - `email_failed`: the account was created but the activation email was not delivered
  - `skipped`: an account for the e-mail address already existed
  - `failure`: the account could not be created
- **AND** the activation emails themselves are counted by `ekartoteka.email.sent` with type `account_activation`, and no attribute carries an e-mail address or an identifier

#### Scenario: Account status counter

- **GIVEN** an administrator changes the status of an account and the update is saved
- **WHEN** the change is recorded
- **THEN** the `ekartoteka.auth.account_status` counter is incremented with `status`: `pending`, `approved` or `rejected`
- **AND** a refused or failed update is not counted

#### Scenario: Assignment counter

- **GIVEN** an administrator assigns unassigned apartments to existing accounts
- **WHEN** the batch is recorded once
- **THEN** the `ekartoteka.auth.assignment` counter is incremented by the number of apartments for each `result` above zero: `success`, `skipped` (no account for the e-mail, or already assigned) or `failure`

#### Scenario: Invites on the dashboard

- **GIVEN** the Grafana dashboard in `grafana/dashboards/ekartoteka.json`
- **WHEN** its Authentication row is shown
- **THEN** it has panels with the invites by `result`, account status changes by `status` and apartment assignments by `result` over time

---

### Requirement: Email Metrics

Every email send attempt SHALL be counted (see also: `email-notifications/spec.md`).

#### Scenario: Email sent counter

- **GIVEN** an email send attempt finishes
- **WHEN** the metric is exported
- **THEN** the `ekartoteka.email.sent` counter is incremented with:
  - `type`: one of `verification`, `password_reset`, `account_approved`, `account_activation`, `admin_notification`, `vote_confirmation`, `voting_notification`, `other`
  - `result`: `success` | `failure` | `skipped`

---

### Requirement: Import Metrics

Import runs SHALL be counted, timed and summarised as OTLP metrics under the `ekartoteka.import` meter. The runs are `data` (text file import), `database_validation`, `settlement_preview` and `settlement` (settlement PDF import).

#### Scenario: Run counter and duration

- **GIVEN** an import run finishes
- **WHEN** the run is measured
- **THEN** the `ekartoteka.import.run` counter is incremented with:
  - `type`: `data` | `database_validation` | `settlement_preview` | `settlement`
  - `result`: `success` when the run is complete, `partial` when it stopped short but some of it succeeded, `failure` otherwise
- **AND** the `ekartoteka.import.duration` histogram records the run's duration in seconds with the same attributes, using explicit bucket boundaries from 0.1 s to 300 s

#### Scenario: Failed run

- **GIVEN** an import run returns an error
- **WHEN** the run is measured
- **THEN** it is counted with `result` `failure` and the error is returned unchanged

#### Scenario: Records written

- **GIVEN** an import run writes records
- **WHEN** the run is measured
- **THEN** the `ekartoteka.import.records` counter is incremented by the number of records for each `entity` (`apartment`, `charge`, `notification`, `payment`, `utility_settlement`, `annual_settlement`) and `action` (`created`, `updated`, `skipped`, `deleted`, `unchanged`), and zero counts are not added
- **AND** an HOA whose transaction was rolled back, or that was stopped before any write, counts no records
- **AND** previews and database validation count no records

#### Scenario: Findings

- **GIVEN** an import run reports errors or warnings
- **WHEN** the run is measured
- **THEN** the `ekartoteka.import.findings` counter is incremented once per finding with `type`, `severity` (`error` | `warning`) and `kind` (the import error, import warning or settlement issue kind)
- **AND** an association error copied into the batch error list is counted only once

#### Scenario: Recording never changes the import

- **GIVEN** a metric cannot be recorded
- **WHEN** the run finishes
- **THEN** the failure is logged and the run returns its result as usual

#### Scenario: Imports on the dashboard

- **GIVEN** the Grafana dashboard in `grafana/dashboards`
- **WHEN** its Imports row is shown
- **THEN** it has panels for runs by type and result, duration p50 and p95 by type, records by entity and action, and findings by severity and kind, counted over the selected time range

---

### Requirement: Database Size Metrics

Row counts for core database tables SHALL be exposed as an observable gauge.

#### Scenario: Table row counts exported

- **GIVEN** telemetry is set up
- **WHEN** the metric reader collects from the `ekartoteka.db.size` gauge
- **THEN** it returns the cached row count for each of the following tables, each as a separate data point with a `table` attribute:
  `homeownersAssociation`, `apartment`, `charge`, `chargeNotification`, `payment`, `utilitySettlement`, `meterReading`, `annualCostSettlement`, `user`, `voting`, `votingBallot`, `votingConfirmation`

#### Scenario: Count refresh interval

- **GIVEN** the database metrics are registered
- **WHEN** 30 seconds elapse
- **THEN** fresh `COUNT(*)` queries are issued to the database for all tracked tables and the cache is updated

#### Scenario: Metric export interval

- **GIVEN** the metric pipeline is running
- **WHEN** metrics are pushed
- **THEN** they are sent to the OTLP endpoint every 60 seconds
- **AND** `OTEL_METRIC_EXPORT_INTERVAL` (milliseconds, a positive integer) overrides the interval, and the export timeout never exceeds it (at most 30 seconds); an invalid value falls back to 60 seconds

#### Scenario: Choosing the datasources

- **GIVEN** a Grafana stack with more than one Loki or Prometheus datasource
- **WHEN** the dashboard is opened
- **THEN** the Prometheus and Loki variables are listed in the dashboard controls menu, not in the main variable bar
- **AND** choosing another datasource there reloads the panels without reloading the page

#### Scenario: Counts on the dashboard

- **GIVEN** the Grafana dashboard in `grafana/dashboards`
- **WHEN** its overview is shown
- **THEN** it has a count panel for utility settlements, meter readings and annual cost settlements

---

### Requirement: Database replica metrics

Custom metrics SHALL be named `ekartoteka.<area>.<name>`, without a unit or `_total` suffix; names outside that prefix are reserved for OpenTelemetry semantic conventions. The database pools SHALL export `ekartoteka.db.reader_fallback` (reads that fell back from a replica to the writer) and `ekartoteka.db.replica_lag` (seconds), both labelled with `db.client.connection.pool.name`.

#### Scenario: Replica lag is exported

- **GIVEN** a read replica is configured
- **WHEN** the metric reader collects
- **THEN** `ekartoteka.db.replica_lag` has a data point for each reader pool, with the unit `s`

#### Scenario: A read falls back to the writer

- **GIVEN** a replica cannot be reached
- **WHEN** a display read is routed to the writer instead
- **THEN** `ekartoteka.db.reader_fallback` is incremented for that reader pool

---

### Requirement: Voting Metrics

Voting lifecycle events SHALL be counted and exposed as OTLP metrics under the `ekartoteka.voting` meter. Voting emails are counted by the email metrics (`ekartoteka.email.sent` with type `vote_confirmation` or `voting_notification`), not by a voting counter. Recording a metric SHALL NOT change the outcome of a voting action, and no attribute SHALL carry a voting, owner or apartment identifier.

#### Scenario: Status change counter

- **GIVEN** a voting is created as a draft or a status transition succeeds
- **WHEN** the use case records it
- **THEN** the `ekartoteka.voting.status_change` counter is incremented with `status`: `draft`, `active`, `closed` or `archived`
- **AND** a refused transition or a creation that failed is not counted
- **AND** deleting a draft is counted with `status` `deleted`

#### Scenario: Meeting ballot counter

- **GIVEN** an administrator enters or removes a ballot cast at a meeting
- **WHEN** the change is stored
- **THEN** the `ekartoteka.voting.meeting_ballot` counter is incremented with `action`: `added` or `removed`
- **AND** a refused or not found ballot is not counted

#### Scenario: Confirmation counter

- **GIVEN** an owner requests the emailed link of a vote or opens it
- **WHEN** the step ends with one of the outcomes below
- **THEN** the `ekartoteka.voting.confirmation` counter is incremented with `result`:
  - `requested` when the email was sent, `email_failed` when it was not, `rate_limited` when a link was requested within the rate limit window
  - `confirmed` when the ballots were stored
  - `rejected` with a `reason`: `invalid_link` (malformed, unknown or already used link, or stored answers that no longer fit), `foreign_link`, `expired`, `closed` (voting closed or no longer visible to the owner), or `already_voted`
- **AND** invalid input such as incomplete answers, and accounts without access to votings, are not counted

#### Scenario: Ballot counter

- **GIVEN** a confirmation stores ballots
- **WHEN** the ballots are stored
- **THEN** the `ekartoteka.voting.ballot` counter is incremented by the number of ballots, without attributes

#### Scenario: Votings per status gauge

- **GIVEN** the voting metrics are registered
- **WHEN** the metric reader collects `ekartoteka.voting.count`
- **THEN** it returns the number of votings for each `status` (`draft`, `active`, `closed`, `archived`), with 0 for a status without votings
- **AND** the counts are read with one grouped query every 30 seconds and the callback reports the cached values
- **AND** every replica reports the same counts, so the dashboard reads them with `max by (status)`, never `sum`

#### Scenario: Voting dashboard

- **GIVEN** the Grafana dashboard in `grafana/dashboards/ekartoteka.json`
- **WHEN** it is opened for a namespace
- **THEN** its Voting row shows the votings, ballots and pending confirmations counts, votings by status, status changes, ballots cast in the selected range, meeting ballots by action, confirmation outcomes by result and rejections by reason
- **AND** every panel filters on `k8s_namespace_name` and the event counts use `increase` over the selected range

---

### Requirement: Logs Carry No Direct Identifiers

The application SHALL NOT write e-mail addresses, names, passwords, tokens, IP addresses or free-text user input to its logs. It SHALL identify people only by the account ID.

#### Scenario: Successful login

- **GIVEN** a user who logs in with valid credentials
- **WHEN** the login is logged
- **THEN** the entry holds the account ID, role and status, and no e-mail address

#### Scenario: Login for an account that does not exist

- **GIVEN** a login attempt with an e-mail address that has no account
- **WHEN** the failure is logged
- **THEN** the entry says the account was not found and holds no part of what was typed

#### Scenario: Wrong password

- **GIVEN** a login attempt with a wrong password for an existing account
- **WHEN** the failure is logged
- **THEN** the entry holds the account ID and no e-mail address

#### Scenario: Sending an e-mail

- **GIVEN** any e-mail the application sends
- **WHEN** the send is logged
- **THEN** the entry holds the e-mail type and the result, and no recipient address

#### Scenario: Administrator actions

- **GIVEN** an admin approving a user, changing an apartment or importing data
- **WHEN** the action is logged
- **THEN** the entry holds the admin's account ID and the affected entity's ID, and no e-mail address

#### Scenario: Bulk account creation

- **GIVEN** an admin creating accounts for owners who have not registered
- **WHEN** the run and its failures are logged
- **THEN** the entries hold counts and internal apartment IDs, and no owner e-mail address or owner ID

#### Scenario: Bot check failures

- **GIVEN** a failed Turnstile verification or a missing Turnstile token
- **WHEN** it is logged
- **THEN** the entry holds the provider's error codes and never the token

### Requirement: Errors Are Logged Safely

The application SHALL log errors as an `error` field that the logger reduces to the error's message, with e-mail addresses in the message replaced, and SHALL NOT log the arguments of a failed query.

#### Scenario: Mail transport error

- **GIVEN** an SMTP error whose message contains a recipient address
- **WHEN** it is logged
- **THEN** the address is replaced by `[redacted-email]`

#### Scenario: Error field

- **GIVEN** a failure passed to the logger as an `error` or `err` field
- **WHEN** the line is written
- **THEN** the field is serialized to the error's message, and the raw error object is not written

### Requirement: Known Personal Fields Are Censored

The logger SHALL replace the fields `email`, `to`, `name`, `password` and `token` with `[redacted]` at the top level of a log call and one level below it, so a mistake cannot leak them. The same filter SHALL apply to the records exported over OTLP.

#### Scenario: Backstop

- **GIVEN** a log call that passes an `email` field
- **WHEN** it is emitted
- **THEN** the written value is `[redacted]`

#### Scenario: Exported logs

- **GIVEN** telemetry is set up
- **WHEN** the same log call is emitted
- **THEN** the exported record also carries `[redacted]`

### Requirement: Traces Omit Query Strings And Client Addresses

HTTP spans SHALL NOT carry a URL query string or a client IP address in any attribute, so single-use tokens in links never reach the observability backend.

#### Scenario: Token in the URL

- **GIVEN** a request to `/verify-email?token=abc123`
- **WHEN** its span is exported
- **THEN** no attribute of the span contains `abc123` and the URL attributes end at the path

#### Scenario: Client address

- **GIVEN** a request that arrived through a proxy with an `X-Forwarded-For` header
- **WHEN** its span is exported
- **THEN** no attribute of the span holds an IP address (`client.address`, `http.client_ip` and `net.peer.ip` are removed)

#### Scenario: Span name unchanged

- **GIVEN** the same request
- **WHEN** its span is exported
- **THEN** its name is still the method and the route or normalised path

### Requirement: Import Run Logs

The import pipelines SHALL log their progress at info level, and a blocked or rolled back HOA at warn or error level, with account IDs, HOA IDs, counts and error kinds only. Logs SHALL NOT contain file names, file contents, owner names or e-mail addresses.

#### Scenario: Rollback is logged

- **GIVEN** an HOA whose import fails
- **WHEN** its transaction is rolled back
- **THEN** an error line records the HOA ID and the error, and states that nothing was saved

#### Scenario: Settlement files are logged without names

- **GIVEN** a settlement import with saved and rejected files
- **WHEN** the run completes
- **THEN** the log holds the counts and the error kinds
- **AND** no line contains a file name

### Requirement: Held Back Charge Removal Is Logged

When an association's import is rolled back because its charge removal needs confirmation, the system SHALL log a warn line with the association ID and the number of charges, and SHALL count no records for that association.

#### Scenario: Held back removal

- **GIVEN** an import that would remove 55 charges of one association without confirmation
- **WHEN** the association is rolled back
- **THEN** a warn line "Charge removal needs confirmation, HOA rolled back" records the HOA ID and the removed count 55
- **AND** the `ekartoteka.import.records` counter is not incremented for that association
- **AND** the `ekartoteka.import.findings` counter counts one error of kind `charge-removal-unconfirmed`

## Environment variables

| Variable                      | Required | Default                         | Description                                                                                                                |
| ----------------------------- | -------- | ------------------------------- | -------------------------------------------------------------------------------------------------------------------------- |
| `OTEL_EXPORTER_ENDPOINT`      | No       | -                               | Base URL of the OTLP collector (e.g., `http://otel-collector:4318`, or `:4317` with gRPC); omitting disables all telemetry |
| `OTEL_EXPORTER_OTLP_PROTOCOL` | No       | `http/protobuf`                 | OTLP protocol: `grpc` or `http/protobuf`; the endpoint port must match                                                     |
| `OTEL_SERVICE_NAME`           | No       | `atu-ekartoteka`                | Value of the `service.name` resource attribute                                                                             |
| `OTEL_METRIC_EXPORT_INTERVAL` | No       | `60000`                         | Metric export interval in milliseconds                                                                                     |
| `K8S_NAMESPACE`               | No       | -                               | Kubernetes namespace; sets `k8s.namespace.name` on all signals                                                             |
| `K8S_POD_NAME`                | No       | -                               | Kubernetes pod name; sets `k8s.pod.name` on all signals                                                                    |
| `LOG_LEVEL`                   | No       | `info` (`debug` in development) | Minimum log level (`trace`, `debug`, `info`, `warn`, `error`, `fatal`)                                                     |
