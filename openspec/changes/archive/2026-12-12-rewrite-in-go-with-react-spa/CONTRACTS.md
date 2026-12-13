# Contracts between the parts

Fixed interfaces that let the Go server, the SPA and the E2E harness be built
in parallel. Change one only together with every side that uses it, and say so
in your report. Removed when the change is archived.

## Build and run

| Thing          | Value                                                                                                                                                                                   |
| -------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Go module      | `github.com/nasus20202/atu-ekartoteka`                                                                                                                                                  |
| Binary         | `bin/ekartoteka` (`make build`)                                                                                                                                                         |
| Commands       | `ekartoteka serve`, `ekartoteka migrate` (`migrate status`), `ekartoteka routes`                                                                                                        |
| Test tool      | `bin/e2etool` (`cmd/e2etool`, not in the production image): what the E2E suite used to import from the server code (email preview, cron probe, settlement samples, confirmation tokens) |
| Listen address | every interface, `PORT` (default `3000`). `HOSTNAME` is not read: shells and container runtimes set it to the machine name                                                              |
| SPA files      | directory `WEB_DIR` (default `web/dist`), built by `pnpm --filter web build`                                                                                                            |
| Migrations     | goose SQL files in `migrations/`, embedded in the binary (design Decision 5); history in `goose_db_version`                                                                             |
| Generated code | `make generate` (sqlc, API types)                                                                                                                                                       |
| Go tests       | `TEST_DATABASE_URL` (default `postgresql://postgres:postgres@localhost:55432/postgres`), a database per test package                                                                    |

Every environment variable of `.env.example` keeps its name and meaning,
except those listed under "Deliberate changes" in `defects-fixed.md`:
the older names `NEXTAUTH_SECRET` and `NEXTAUTH_URL` and the variable
`AUTH_TRUST_HOST` are no longer read.

## Shell

`web/index.html` contains the region

```html
<!--app-head:start-->
<title>ATU Ekartoteka</title>
<!--app-head:end-->
```

and `<div id="root"></div>`. The server replaces the region, markers included,
with the head of the requested route: `<title>`, `description`,
`application-name`, `robots`, and for public pages `canonical`, Open Graph and
Twitter tags, with the values the Next.js build rendered (compare with
`curl http://localhost:3900/login`).

Route metadata has one source: `internal/platform/webshell/routes.json`,
embedded by Go and imported by the SPA as `@routes`:

```json
[
  {
    "pattern": "/login",
    "title": "Logowanie",
    "public": { "description": "..." }
  },
  {
    "pattern": "/admin/apartments/:hoaId",
    "title": "Mieszkania wspólnoty",
    "guard": "admin"
  },
  { "pattern": "/dashboard", "guard": "user" }
]
```

- `pattern` uses React Router syntax. A path that matches no pattern is the
  404 page: the shell is served with status 404 and the not-found title.
- `title` is formatted as `<title> | ATU Ekartoteka`; no `title` means the app
  name alone.
- `guard`: `public` (default), `root`, `user`, `admin`, `approvedTenant`. The
  server applies it to the page request (redirects, design Decision 7); the SPA
  applies it on client navigation. `redirect` names a fixed target.
- The guards in the file are a first draft. The old app answers some checks
  with a real `307` and others only after the shell has streamed (a client
  redirect with status 200). Before relying on an entry, compare it with the
  reference (`curl -i` with a signed-in cookie against port 3900) and correct
  the file; the E2E specs assert some of these statuses.
- The server applies every guard to the page request and answers with one
  `307`, so a caller never loads a shell that navigates away:
  `root` -> `/login`, `/admin/apartments` (admin role) or `/dashboard`;
  `admin` -> `/dashboard` unless the caller is an approved admin;
  `approvedTenant` -> `/dashboard` unless the account is approved; `user` needs
  only a session. `redirect` is the target for a caller the guard lets in
  (`/admin` -> `/admin/apartments` for an approved admin, `/dashboard` for
  anyone else). `defaultApartment: true` sends the caller to
  `<pattern>/<first apartment id>` once the guard has passed, or serves the
  page when they have no apartment. The old app answered only the admin pages
  and `/dashboard/settlements` this way and redirected the rest in the
  browser; `/admin` took two redirects for a non-admin (see
  `defects-fixed.md`).
- Forced password change (`mustChangePassword` in the session): a page read
  outside `/change-password`, `/login`, `/privacy` is redirected to
  `/change-password` (the query string is dropped). API calls are never
  redirected: `/api/health/**`, `/api/config/**`, `/api/tracking`,
  `/api/setup/check`, `/api/auth/**`, `/api/account/me`,
  `/api/account/profile` and `/api/privacy` keep working; every other call,
  and a mutation on a page path, is refused with `403`
  `{ "error": "Wymagana zmiana hasła", "code": "password-change-required" }`.
  The list is `allowedAPI` in `internal/platform/webshell/proxy.go`; an
  endpoint the change-password, login or privacy page needs must be added
  there.
- An unknown `/api/**` path answers `404` `{ "error": "Nie znaleziono" }`,
  never the shell. A known API path with another method answers `405` with an
  `Allow` header.
- Every response carries the security headers and the CSP, static files and
  redirects included.
- The SPA sets `document.title` from the same entry on every navigation.

## Session

The owner allows the session format, the cookie and the secrets handling to
change: everyone signs in once after the cutover. Nothing of Auth.js is
emulated. Paths stay under `/api/auth/` (the edge rate limit matches
`POST /api/auth/`, and the Google redirect URI is registered).

| Request                             | Answer                                                                                                                                                                                                                                             |
| ----------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET /api/auth/session`             | 200 `{ "user": { "id", "mustChangePassword" }, "expires" }` or `null`. No database read. Re-issues the cookie when the token is older than 24 h                                                                                                    |
| `POST /api/auth/session`            | Same body, after re-reading `mustChangePassword` from the database; clears the cookie and answers `null` when the account is gone (`useSession().update()`)                                                                                        |
| `POST /api/auth/login`              | JSON `{ "email", "password", "turnstileToken"? }` -> 200 with the session body and the cookie, or 401 `{ "error": "Nieprawidłowy email lub hasło", "code": "invalid-credentials" }` for every refusal (unknown account, wrong password, Turnstile) |
| `POST /api/auth/logout`             | 204, expires the cookie                                                                                                                                                                                                                            |
| `GET /api/auth/google?callbackUrl=` | 302 to Google (state, PKCE, nonce in a sealed short-lived cookie); 404 when Google is not configured                                                                                                                                               |
| `GET /api/auth/callback/google`     | 302 to the safe callback path (`weburl.SafeCallbackPath`, default `/dashboard`) with the session cookie, or to `/login?error=AccessDenied`                                                                                                         |
| `POST /register`                    | On success also sets the session cookie: the new account is signed in by the registration itself. `data` is `{ "requiresVerification" }`; the auto-login grant token no longer exists                                                              |

The cookie and the token are our own:

| Thing   | Value                                                                                                                                                                                                                                                                                                                                |
| ------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Cookie  | `ekartoteka_session`, or `__Host-ekartoteka_session` when the origin of `AUTH_URL` is HTTPS. `HttpOnly`, `SameSite=Lax`, `Path=/`, `Secure` on HTTPS, no `Domain`, `Max-Age` 30 days. One cookie, never chunked. `authjs.*` cookies are ignored.                                                                                     |
| Token   | `v1.` + base64url(nonce, ciphertext, tag): AES-256-GCM over the JSON `{ "sub", "mustChangePassword", "iat", "exp" }`. The key is HKDF-SHA256 of `AUTH_SECRET` with the info `ekartoteka session v1` and the purpose. Never a role or a status.                                                                                       |
| Refused | Anything else: another version, key or purpose, a changed byte, a missing, extra or wrongly typed field, an empty `sub`, an expired token, a lifetime over 30 days, `iat` more than a minute ahead.                                                                                                                                  |
| Secret  | `AUTH_SECRET` only; the `NEXTAUTH_*` aliases are gone. With `NODE_ENV=production` the server does not start when the secret is shorter than 32 bytes or `AUTH_URL` is unset. Elsewhere an unset secret is replaced by a random one for the process (sessions end at a restart) and an unset `AUTH_URL` by `http://localhost:<PORT>`. |
| Origin  | `AUTH_URL` alone decides the public origin and whether cookies are `Secure`. Request headers (`Host`, `X-Forwarded-*`) are never consulted; `AUTH_TRUST_HOST` is not read.                                                                                                                                                           |

```go
type Config struct{ Secret, PublicURL string }
type Identity struct {
	UserID             string
	MustChangePassword bool
}
type Session struct {
	Identity
	IssuedAt, Expires time.Time
}

const CookieName, SecureCookieName // the two cookie names
const MaxAge = 30 * 24 * time.Hour
const RefreshAfter = 24 * time.Hour
var ErrNoSecret, ErrInvalidToken error

func New(cfg Config) (*Manager, error)
func (m *Manager) Origin() string     // "https://ekartoteka.example.com"
func (m *Manager) CookieName() string // the cookie name of this deployment
func (m *Manager) Read(r *http.Request) (Session, bool)
func (m *Manager) SignIn(w http.ResponseWriter, id Identity) (Session, error)
func (m *Manager) Refresh(w http.ResponseWriter, s Session, id Identity) (Session, error)
func (m *Manager) SignOut(w http.ResponseWriter)
func (m *Manager) Seal(purpose string, v any, ttl time.Duration) (string, error)
func (m *Manager) Open(purpose, token string, v any) error
```

- `Read` touches neither the database nor the response. `internal/app` adapts
  it to `httpx.Authenticator` and creates the one `*session.Manager`
  (`newSessions`), which the auth domain receives as a dependency.
- `Refresh` is the sliding lifetime: it writes a new cookie only when the
  identity differs from the token or the token is older than 24 hours;
  otherwise it returns the session unchanged and writes nothing.
- `Seal` and `Open` carry a short-lived value in a cookie the caller sets
  itself (the Google sign-in flow: state, PKCE verifier, nonce, callback
  path). Each purpose has its own key, so a value opens only for the purpose
  it was sealed for and never as a session. `Open` takes a pointer, refuses
  unknown fields and leaves the target untouched on `ErrInvalidToken`.
- The endpoints live in `internal/auth/httpapi`. The k6 sign-in request is
  `POST /api/auth/login`; the Google redirect URI stays
  `<AUTH_URL>/api/auth/callback/google`.

Cross-site requests: `httpx.CrossOrigin` refuses every unsafe method that a
browser marks as cross-origin (`http.CrossOriginProtection`) with 403
`{ "error": "Brak uprawnień", "code": "forbidden" }` and a warning in the
`cross-origin` log. The origin of `AUTH_URL` is trusted, so a proxy that
rewrites `Host` does not matter. Requests without `Sec-Fetch-Site` and
`Origin` (scripts, other servers) pass. There is no CSRF token and no
`/api/auth/csrf`.

`web/src/platform/session` exports `SessionProvider`, `useSession`
(`{ data, status, update }`), `signIn(credentials)`, `signInWithGoogle(callbackUrl)`
and `signOut()`. One session read per page load, one after sign-in, sign-out or
`update()`; other tabs are told through a `BroadcastChannel`.

## API conventions

- JSON in, JSON out, UTF-8. Dates `YYYY-MM-DDTHH:mm:ss.sssZ`, money as decimal
  strings, exactly as the old DTOs.
- Errors: `{ "error": "<Polish message>", "code": "<code>" }` with the status
  of design Decision 6. Existing `/api/**` routes keep their exact bodies (some
  have no `code`).
- `GET /api/account/me` -> `{ "id", "email", "name", "role", "status",
"emailVerified", "mustChangePassword", "authMethod" }` (`authMethod` is
  `CREDENTIALS` for an account without one), 401 when anonymous or when the
  account no longer exists. The navbar, the page guards and the profile form
  share this one read.
- Mutations that replace Server Actions send the header
  `X-Ekartoteka-Action: <actionName>` (the old function name, for example
  `renameHoaAction`). The server ignores it; the E2E harness uses it to wait
  for a mutation.
- `web/src/platform/api`:
  - `fetchJson<T>(url)`, `jsonPoster(fallbackError)`: as today.
  - `useApi<T>(path)`: SWR read with `suspense: true` and `SWR_OPTIONS`.
  - `callAction<T>(name, method, path, body?)`: resolves to
    `ActionResult<T>` (`{ ok: true, data }` or `{ ok: false, error, code }`),
    never rejects for an HTTP error status.

## Go platform packages

| Package                             | Provides                                                                                                                       |
| ----------------------------------- | ------------------------------------------------------------------------------------------------------------------------------ |
| `internal/platform/config`          | typed environment                                                                                                              |
| `internal/platform/logging`         | `logging.New(module) *zap.Logger` (zapcore, pino-shaped JSON), redaction                                                       |
| `internal/platform/clock`           | `clock.Now(ctx)`; fixed by `x-e2e-fixed-now` when allowed                                                                      |
| `internal/platform/database`        | `database.DB` with `Reader()`, `Writer()`, `InTx(ctx, fn)`                                                                     |
| `internal/platform/database/dbtest` | migrated throwaway database for store tests                                                                                    |
| `internal/platform/httpx`           | `Router` with `Public`, `User`, `Admin` policies; `httpx.Session(ctx)`; JSON helpers; `httpx.WriteResult` for use case results |
| `internal/platform/session`         | `Manager`: session cookie (`Read`, `SignIn`, `Refresh`, `SignOut`) and sealed short-lived values (`Seal`, `Open`)              |

| `internal/platform/webshell` | shell, head rendering, page guards, static files |
| `internal/shared` | `usecase.Result[T]`, decimal, period and date helpers, Polish collation helpers |
| `internal/app` | wires every domain's `httpapi.Register` into the router |

A domain exposes `httpapi.Register(r *httpx.Router, deps Deps)` and is wired
in `internal/app`.

## E2E

- `E2E_SLOT` (default 0) shifts every port by `10 * slot` and suffixes the
  database names with `_s<slot>` (slot 0: no suffix). `e2e/config/endpoints.ts`
  is the single place that derives them.
- `playwright.config.ts` starts `bin/ekartoteka serve` three times (functional,
  visual, integrations) plus the mocks; `global-setup` runs
  `bin/ekartoteka migrate` for both databases.
- `PLAYWRIGHT_SKIP_WEBSERVER` and the `PLAYWRIGHT_*_BASE_URL` variables keep
  working.

## Seams between the foundation packages

The foundation packages are built at the same time in separate worktrees, so
none imports another. Each owns the interface it needs; `internal/app` adapts
them when they are merged.

| Owner package                 | Seam it defines                                                                                                                                                                                                                   | Implemented by                                                |
| ----------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------- |
| `internal/platform/httpx`     | `Authenticator { Authenticate(*http.Request) (Identity, bool) }`, `Identity{UserID string; MustChangePassword bool}`; `AdminChecker { HasAdminAccess(ctx, userID) (bool, error) }`; `Router.Use(func(http.Handler) http.Handler)` | `platform/session`, `auth/store`, `platform/telemetry`        |
| `internal/platform/database`  | `Open(ctx, cfg, ...Option)`, `WithQueryTracer(pgx.QueryTracer)`                                                                                                                                                                   | `platform/telemetry`                                          |
| `internal/platform/logging`   | `logging.AddCore(zapcore.Core)` (fan-out tee, set before the first log)                                                                                                                                                           | `platform/telemetry`                                          |
| `internal/platform/webshell`  | `PageAccess` interface for the guards (role, status, default apartment)                                                                                                                                                           | domain stores                                                 |
| `internal/platform/session`   | `Manager` (`Read`, `SignIn`, `Refresh`, `SignOut`, `Seal`, `Open`); no import of other platform packages                                                                                                                          | adapted to `httpx.Authenticator` in `internal/app/session.go` |
| `internal/platform/telemetry` | `Setup(ctx, Config) (shutdown, error)`, `HTTPMiddleware`, `QueryTracer()`, metric recorders                                                                                                                                       | -                                                             |
| `internal/platform/email`     | `Service.Send(ctx, Message) Result`, message builders, `Recorder` interface for metrics                                                                                                                                           | `platform/telemetry`                                          |
| `internal/settlements/parse`  | `PageReader` (`ReadPages([]byte) ([]Page, error)`)                                                                                                                                                                                | -                                                             |

A package that needs a logger takes a `*zap.Logger` (or `zap.NewNop()`),
not `platform/logging`, unless it is the platform core. Request-scoped logs
go through `logging.FromContext(ctx, logger)` so OTEL export keeps trace
linkage.

## Endpoints that replace Server Actions

The JSON body is the action's input object, unchanged. Actions that took
positional arguments take the object shown. The response body on success is
the `data` of the old result; failures follow design Decision 6. The four
public auth mutations answer 200 with the whole result object
(`{ "ok": true, "data": ... }` or `{ "ok": false, "error", "code" }`).

| Old action                      | Request                                     | Policy | Body when it was positional     |
| ------------------------------- | ------------------------------------------- | ------ | ------------------------------- |
| `registerAction`                | `POST /register`                            | Public |                                 |
| `forgotPasswordAction`          | `POST /forgot-password`                     | Public |                                 |
| `resetPasswordAction`           | `POST /reset-password`                      | Public |                                 |
| `verifyEmailAction`             | `POST /verify-email`                        | Public | `{ "token" }`                   |
| `updateProfileAction`           | `PATCH /api/account/profile`                | User   |                                 |
| `resendVerificationAction`      | `POST /api/account/verification`            | User   | none                            |
| `renameHoaAction`               | `PATCH /api/admin/hoa`                      | Admin  | `{ "id", "name" }`              |
| `setApartmentActiveAction`      | `PATCH /api/admin/apartments`               | Admin  | `{ "apartmentId", "isActive" }` |
| `updateSettingsAction`          | `PATCH /api/admin/settings`                 | Admin  |                                 |
| `createUserAction`              | `POST /api/admin/users`                     | Admin  |                                 |
| `updateUserStatusAction`        | `PATCH /api/admin/users`                    | Admin  |                                 |
| `bulkCreateAccountsAction`      | `POST /api/admin/users/bulk-create`         | Admin  |                                 |
| `bulkAssignAccountsAction`      | `POST /api/admin/users/bulk-assign`         | Admin  |                                 |
| `createVotingAction`            | `POST /api/admin/votings`                   | Admin  |                                 |
| `updateVotingAction`            | `PUT /api/admin/votings`                    | Admin  |                                 |
| `changeVotingStatusAction`      | `PATCH /api/admin/votings`                  | Admin  |                                 |
| `deleteVotingAction`            | `DELETE /api/admin/votings`                 | Admin  |                                 |
| `notifyVotersAction`            | `POST /api/admin/votings/notifications`     | Admin  |                                 |
| `addMeetingBallotAction`        | `POST /api/admin/votings/meeting-ballots`   | Admin  |                                 |
| `removeMeetingBallotAction`     | `DELETE /api/admin/votings/meeting-ballots` | Admin  |                                 |
| `requestVoteConfirmationAction` | `POST /api/votings/confirmation-requests`   | User   |                                 |
| `confirmVoteAction`             | `POST /api/votings/confirmations`           | User   |                                 |

The denial for an admin action keeps the old wording: anonymous callers get
`Brak uprawnień` (401, `code: unauthenticated`), not the generic sign-in
message; see `src/lib/framework/auth/require-action.ts`.

## Read endpoints

One `GET` per former Suspense section or shared loader, returning the DTO that
section received, so each section keeps loading on its own. Naming:
`/api/dashboard/<section>` for the tenant area, `/api/admin/<resource>` for the
admin area, `/api/votings/...` for tenant voting, `/api/privacy` for the public
policy. The slice that ports a page adds its endpoints and lists them in its
report; `ekartoteka routes` is the inventory.

| Request                     | Answer                                                                                                                                                                                                                                               |
| --------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET /api/votings/awaiting` | `{ "count" }`: open votings in which one of the caller's active apartments has no ballot (the navbar badge). 403 `{ "error": "Brak uprawnień", "code": "forbidden" }` for an account that is not approved; the browser asks only for an approved one |
