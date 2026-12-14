# API documentation

The OpenAPI document is generated from the routes and Go types the server
actually serves, so it cannot drift from the implementation by hand:

- `make openapi` rebuilds the binary and writes `web/openapi.json`, formatted
  with Prettier; the spec version is `dev`.
- `pnpm --dir web generate:api` regenerates the TypeScript types in
  `web/src/platform/api/schema.d.ts` from that spec (via
  `openapi-typescript`, then `prettier`).
- CI regenerates both and fails on any diff, and a Go test
  (`TestOpenAPISpecIsComplete`) walks the spec and fails on a missing
  summary, description, operationId, typed parameter, schema or error
  response.

The spec is OpenAPI 3.1, built by `github.com/swaggest/openapi-go` from the
route registry. Each operation's summary, description, error codes and
parameter structs are registered next to its route
(`Router.RegisterSchema` in each domain's `httpapi` package). Request and
response types become `components.schemas`; their field descriptions,
examples and required flags are struct tags (`description`, `example`,
`required`) on the Go types, so the document stays next to the code that
it describes. Amounts are decimal strings in złoty with a pattern,
timestamps are RFC3339 strings, and ids are cuid2 strings.

## Opening the docs

The documentation is served in every environment, but only to
administrators: an administrator opens `/swagger/` and the UI
renders the spec from `/swagger/doc.json`. Non-admin signed-in users get
403; anonymous visitors are redirected to the login page and back.

## Authentication and errors

Authentication is the session cookie (`ekartoteka_session`, or
`__Host-ekartoteka_session` on HTTPS). Unsafe requests from a foreign
browser origin are refused by the cross-origin check (403), which is the
CSRF defence; there is no token. After a successful mutation a client
reads from the writer for `READER_STICKY_WINDOW`, so lists reflect
writes immediately even while a read replica lags. The POSTs that only
read (`/api/auth/session`, `/api/auth/login`, `/api/auth/logout`, the two
browser telemetry endpoints, `/api/admin/import/validate`,
`/api/admin/import/settlements/preview` and the voting notification) are
registered as read-only and leave the client on the replica.

Every error answer uses one shape, `{"code", "message"}` (plus `fields`
on validation answers in the spec). The codes are:

| Code                       | Meaning                                                    |
| -------------------------- | ---------------------------------------------------------- |
| `invalid`                  | The request is refused by a business rule.                 |
| `validation`               | A field failed type or constraint validation (422).        |
| `invalid-credentials`      | Sign-in refused; never reveals which check failed.         |
| `unauthenticated`          | No session.                                                |
| `forbidden`                | Signed in but not allowed (or a cross-origin mutation).    |
| `password-change-required` | The account must change its password first.                |
| `not-found`                | Nothing exists at the address (or it is not the caller's). |
| `failed`                   | An unexpected server failure.                              |

The public auth forms (`/api/auth/register`, `/api/auth/password/forgot`,
`/api/auth/password/reset`, `/api/auth/email/verify`) answer 200 with a
result object for business outcomes so the answer never reveals whether
an account exists; malformed bodies still get 422.
