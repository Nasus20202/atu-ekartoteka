# Tasks

## 1. Verdict and shares flag from the server (voting)

- [x] 1.1 Add `Verdict` (enum `PASSED`, `REJECTED`, `OPEN`) to `QuestionResultDto` and fill it with `QuestionVerdict` in `ToQuestionResults`, passing the voting's `decided` state
- [x] 1.2 Add `sharesAddUp` to the admin detail DTO, from `SharesAddUp`
- [x] 1.3 Update `internal/voting/usecase/admin_detail.go` to pass the decided state and the shares flag
- [x] 1.4 Go tests: verdict per question for ACTIVE and closed votings, and the shares flag
- [x] 1.5 Regenerate `web/openapi.json` and `schema.d.ts`
- [x] 1.6 Delete `questionVerdict`, `sharesAddUp` and the `QuestionVerdict` constant from `web/src/lib/voting/rules/results.ts`; read the verdict and the flag from the DTO in `voting-results.tsx` and the badge
- [x] 1.7 Update the SPA tests for the results and the badge; delete the client rule tests

## 2. Vote choice type from the schema (voting)

- [x] 2.1 Type `VoteAnswers` and `VoteChoice` from `components['schemas']['Answers']` in `web/src/lib/voting/types/voting.ts`; keep the runtime object with `satisfies`

## 3. Error codes and messages (tooling, httpx, settlements)

- [x] 3.1 Type `ErrorCode` from `components['schemas']['Error']` in `web/src/platform/api/error-codes.ts`
- [x] 3.2 Add an `internal/archtest` test: collect the values of `...Message` string constants in non-test Go files and require each to be a key in `EXACT_MESSAGES`
- [x] 3.3 Move the two Polish settlement messages (`saveFailedMessage`, `cleanAbortedMessage`) to English and add their Polish translations; convert literal messages passed to the error writers into constants
- [x] 3.4 Add translations for every constant the test reports as missing

## 4. Robots from routes.json (public-seo)

- [x] 4.1 Build the robots body from the parsed `Routes` in `internal/platform/webshell` (first segment of each non-public route, after `/api/`), in file order and without duplicates
- [x] 4.2 Tests: today's exact body; a new guarded route adds its section; the `/` route adds nothing

## 5. One account read per request (httpx, auth, webshell)

- [x] 5.1 Add a request-scoped memo for the session fields in `internal/platform/httpx`
- [x] 5.2 Use it in the webshell middleware (`mustChangePassword`), the page access, the admin page guard and the httpx admin guard
- [x] 5.3 Tests: two checks in one request read the database once; two requests read it twice; a demoted admin is still refused on the next request

## 6. Other

- [x] 6.1 Run `pnpm lint`, `make lint`, `make test`, `pnpm test`, `pnpm tsc`, and the E2E voting and robots flows

## 7. Documentation and specs

- [x] 7.1 Update `docs/` pages that describe the results, the error codes or robots, if any
- [x] 7.2 `openspec validate single-source-contracts --strict`
