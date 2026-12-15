# Proposal

## Why

Several facts that the server and the SPA must agree on are maintained twice, and a drift shows up only in the UI or in production, never in the build:

- The question verdict (`Przyjęta`, `Nieprzyjęta`, `W toku`) is decided by the server's `QuestionVerdict`, but the results page recomputes it in TypeScript. The Go copy is only called by tests, so the verdict a user sees is the client's, not the server's.
- The "shares add up" warning is decided by the server's `SharesAddUp` and again in TypeScript.
- The `robots.txt` disallow list repeats the guarded sections of `routes.json` by hand.
- The SPA's error-code union and its Polish message table are hand-written. A changed server message silently falls back to English.
- Every admin page navigation reads the same account row twice: once for the forced password change and once for the admin check.

## What Changes

- The server returns the verdict of each question in the admin results, and the SPA shows that verdict instead of recomputing it. **BREAKING** for the results page contract: the results DTO gains a `verdict` field, and the TypeScript results rule is removed.
- The server returns whether the udziały of the HOA add up (`sharesAddUp`), and the SPA shows the warning from that flag.
- The vote choice is a named schema component in the OpenAPI document, so the SPA's `VoteChoice` type is generated from it.
- The `robots.txt` disallow list is derived from the guarded sections in `routes.json`; `/api/` stays fixed.
- The SPA's error-code union is generated from the server's error-code list, and the build fails when a server error message has no Polish translation.
- Two server messages that are Polish (settlement import) move to English with Polish translations, as the code-style rules already require.
- The admin page navigation reads the account once per request and reuses it for the forced-password-change and the admin checks.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `voting`: the question verdict and the udziały warning are decided by the server and returned in the admin results; the SPA shows them.
- `public-seo`: the disallowed private sections of `robots.txt` are derived from the guarded routes in `routes.json`.
- `tooling`: the OpenAPI document and the generated SPA types cover the vote choice and the error codes, and a build check fails when a server error message has no translation.

## Impact

- `internal/voting` (results DTO, `ToQuestionResults`, its caller in `usecase/admin_detail.go`), OpenAPI document `web/openapi.json` and `web/src/platform/api/schema.d.ts`.
- `web/src/lib/voting/rules/results.ts`, `web/src/components/votings/voting-results.tsx`, the voting results tests and E2E.
- `internal/platform/webshell` (`routes.go`, `static.go`, `middleware.go`, `pages.go`) for robots and the shared account read.
- `internal/platform/httpx` (error codes), `internal/settlements` (two messages), `internal/archtest` (message coverage check), `web/src/platform/api/error-codes.ts`, `error-messages.ts` and the new `exact-messages.ts`.

## Non-goals

- No change to who can see results, to the verdict rule itself, or to any API field except the additions above.
- No change to the `/api/` disallow in `robots.txt`, to the pattern-based message translations, or to percentage formatting, which stays in the SPA for display.
- No new capability folders.
