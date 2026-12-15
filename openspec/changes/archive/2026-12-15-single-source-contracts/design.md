# Design

## Context

Five places keep one fact in two places. The server is the source of truth for each, but the SPA or a second server path repeats the rule, so the copies can drift without the build failing:

1. **Verdict.** `internal/voting/results.go` defines `QuestionVerdict`, but only its tests call it. The results DTO carries `passed` and `canStillPass`, and `web/src/lib/voting/rules/results.ts` derives the verdict. The `decided` input (`voting.status !== ACTIVE`) exists only in the SPA.
2. **Shares add up.** `SharesAddUp` exists on the server and is duplicated in `results.ts`.
3. **Vote choice.** `Answers` is already a named OpenAPI component whose values are an inline enum (`FOR`, `AGAINST`, `ABSTAIN`), and `schema.d.ts` types it. The SPA still declares `VoteChoice` by hand.
4. **Errors.** The `Error` schema already lists the stable codes, and `schema.d.ts` types them as a union. `error-codes.ts` declares the same union again. Server messages are Go constants in about 96 declarations across packages; `error-messages.ts` maps their English text to Polish. Nothing checks the two lists against each other.
5. **Robots and admin reads.** `robots.txt` is a string constant. `routes.json` already names each guard. The webshell middleware reads the account on every signed-in request, API calls included, and the httpx admin guard reads it again for each admin call, so an admin API request makes two identical queries and an admin page makes two as well.

## Goals / Non-Goals

**Goals:** the server decides the verdict and the shares warning and the SPA only displays them; the SPA types for vote answers and error codes come from the OpenAPI document; a server message without a Polish translation fails the Go tests; `robots.txt` is derived from `routes.json`; one request reads the account once.

**Non-goals:** no change to the verdict rule, to who sees results, or to the `/api/` disallow. No new capability folder. No change to the pattern-based translations in `error-messages.ts`, which format numbers into messages, and no change to percentage formatting.

## Decisions

### 1. The server returns the verdict and the shares flag

`ToQuestionResults` takes the voting's `decided` state (status is not `ACTIVE`) and returns, per question, `Verdict` (`PASSED`, `REJECTED` or `OPEN`) from the existing `QuestionVerdict`, typed with an enum so OpenAPI and `schema.d.ts` carry the three values. `passed` and `canStillPass` stay in the DTO because the SPA still shows the counts they explain, and the DTO gains no new rule. The voting-level result carries `sharesAddUp` from the existing `SharesAddUp`.

The SPA's `questionVerdict`, `sharesAddUp` and the `QuestionVerdict` constant are deleted; the badge and the summary use the verdict from the DTO.

_Alternative considered:_ keep the client rule and add a test that compares it with the server. Rejected: a test on two copies still leaves two rules to change, and the spec says the server decides.

### 2. Vote choice type from the schema

The SPA declares `VoteAnswers` and `VoteChoice` from the generated `Answers` type (`components['schemas']['Answers']`), so the union comes from the schema. The runtime constant object stays, typed `satisfies Record<VoteChoiceValue, ...>` so a missing value fails the type check.

_Why not a named `Choice` component:_ the reflector inlines named string types, and `Answers` is already the component that carries the enum. Adding a new named component would change the generated document for one type; deriving from `Answers` needs no server change.

### 3. Error codes from the schema; messages checked by a Go test

`error-codes.ts` takes `ErrorCode` from the `Error` schema. `ERROR_CODE_MESSAGES: Record<ErrorCode, string>` already fails the type check when a code has no Polish text.

For messages, a Go test in `internal/archtest` parses every non-test Go file, collects the values of string constants whose names end in `Message`, and requires each value to be a key in `EXACT_MESSAGES` in `exact-messages.ts`. A changed or new message therefore fails `make test` until its translation is updated. Two settlement messages that are Polish today move to English with Polish translations, as `code-style` already requires.

_Alternative considered:_ generate `error-messages.ts` from the Go constants. Rejected: the generated file would need its own drift check and would still need hand-written Polish text. The test fails the build in the same situation without a second generated artifact. The check covers constants named `...Message`; a literal passed straight to an error writer is not caught, so the PR turns the literal ones into constants.

### 4. Robots from routes.json

`routes.go` already parses `routes.json` into `Routes`. The robots body is built from it when the shell is created: `/api/` first, then the first path segment of each route whose guard is not `public`, in file order, each once. The route `/` (guard `root`) has no segment and is skipped. Today's output is unchanged, so the existing tests pin it. The `/api/` line stays a constant because `routes.json` does not describe the API.

_Note:_ routes without a `guard` default to `public` (`parseRoutes`). `/change-password`, `/reset-password` and `/verify-email` are therefore not disallowed, as before. Changing that is a policy decision for the spec, not part of this change.

### 5. One account read per request

Both the webshell middleware (`mustChangePassword`) and the admin checks read the same account row (`FindSessionFields`). The first read of a signed-in request is stored in the request context, and later reads in the same request reuse it. The memo lives for one request only, so the database is still read on every request, which is what the `Admin Rights` requirement needs. The memo sits in `internal/platform/httpx`, next to `Session(ctx)`, and the auth service and the app's page access both call it.

Result: an admin page navigation makes one account read (it made two), and an admin API call makes one (it made two).

_Why it is not a spec change:_ access decisions are the same; only the number of reads inside one request changes.

## Risks / Trade-offs

- The verdict moves to the server: an API consumer that only read `passed` and `canStillPass` keeps working, because the fields stay. The new fields are additive.
- The message test can be satisfied by adding a translation that merely repeats English. Review must check the Polish text; the test checks presence only.
- The request memo must never outlive its request. It is stored only in the request context, and a test checks that two requests see two reads.

## Migration

None for data. The API change is additive, and the SPA and server ship together in one image, so there is no skew window.
