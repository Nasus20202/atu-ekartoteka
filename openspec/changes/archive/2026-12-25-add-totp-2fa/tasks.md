# Tasks: TOTP 2FA

## 1. Database & Configuration

- [x] 1.1 Create goose migration adding the `TotpStatus` enum (`DISABLED`, `PENDING`, `ENABLED`), `totpStatus` and `totpSecret` columns to `User`, and a new `RecoveryCode` table (`id`, `userId`, `codeHash`, `used`, `createdAt`, `updatedAt`); verify `make migrate` applies cleanly on a fresh database and `goose down` reverts it
- [x] 1.2 Add `TOTP_ENCRYPTION_KEY` to `.env.example` and `.env.docker.example` and to `internal/platform/config`; verify the server refuses to start without it when 2FA endpoints are registered
- [x] 1.3 Add `pquerna/otp` to `go.mod` (via `tools/go.mod` pattern if it is a CLI-only tool, otherwise the main module); verify `go build ./...` succeeds

## 2. TOTP Core (Server)

- [x] 2.1 Create `internal/auth/totp.go` with secret generation, provisioning URI construction, code validation (±1 step drift), and AES-256-GCM encrypt/decrypt of secrets using `TOTP_ENCRYPTION_KEY`; verify unit tests in `internal/auth/totp_test.go` cover round-trip encryption, valid/invalid/expired codes, and drift tolerance (testify: `require` for preconditions, `assert` for checks)
- [x] 2.2 Add recovery code generation (cryptographically random, formatted for human entry) and bcrypt hashing/verification helpers in `internal/auth/totp.go`; verify unit tests cover hash/verify round-trip and reject wrong codes

## 3. Store Layer (Server)

- [x] 3.1 Add sqlc queries in `internal/users/store/queries.sql` (or a new `internal/auth/store/` section) for: reading/writing `totpStatus` and `totpSecret` on `User`; inserting, listing, marking used, and deleting `RecoveryCode` rows; regenerate `queries.sql.go` with sqlc; verify `go build ./...` succeeds
- [x] 3.2 Add store tests in `internal/users/store/store_test.go` (or `internal/auth/store/store_test.go`) against `TEST_DATABASE_URL` covering TOTP field updates and recovery code CRUD; verify tests pass with `go test ./internal/users/store/... -run Totp -v` — covered by use case integration tests in `internal/auth/usecase/totp_test.go` (21 tests, real DB)

## 4. Use Cases (Server)

- [x] 4.1 Add `TotpCode` field to `LoginInput` and extend `Service.Login` in `internal/auth/usecase/login.go`: after password verification, when `totpStatus` is `ENABLED`, require a valid TOTP code or an unused recovery code; return a distinct "second factor required" result when no code is supplied; verify `login_test.go` covers: 2FA disabled (unchanged behavior), 2FA pending (unchanged behavior), 2FA enabled + no code (totp-required), valid code, invalid code, valid recovery code, used recovery code
- [x] 4.2 Add use cases in `internal/auth/usecase/` for: `SetupTotp` (generate pending secret + recovery codes), `ConfirmTotp` (validate code, promote secret, hash recovery codes), `DisableTotp` (validate code, clear all 2FA state), `RegenerateRecoveryCodes` (validate code, replace codes); verify `totp_test.go` in the usecase package covers each flow including invalid-code rejections
- [x] 4.3 Extend `SessionFieldsOf` / `Me` to include `totpStatus` so the account response carries the 2FA status; verify the existing session fields test is updated and passes

## 5. HTTP API (Server)

- [x] 5.1 Add handlers in `internal/auth/httpapi/` for `POST /api/account/totp/setup`, `/confirm`, `/disable`, `/recovery-codes` with request/response types, registered with `httpx.User` policy and `httpx.RateLimit` on confirm/disable; verify `handlers_test.go` covers each endpoint's success and error paths
- [x] 5.2 Modify the login handler to accept an optional `totpCode` field and to answer `401` with code `totp-required` when the use case reports a missing second factor; verify the handler test covers the new branch
- [x] 5.3 Register the new routes and OpenAPI schemas in `internal/auth/httpapi/httpapi.go`; add the `totp-required` error code constant; verify `make openapi` regenerates `web/openapi.json` without drift and `bin/ekartoteka routes` lists the new endpoints with `User` policy

## 6. SPA — Login Flow

- [x] 6.1 Update `web/src/platform/api/error-messages.ts` with the Polish message for `totp-required`; verify the mapping test passes
- [x] 6.2 Update the login form hook `web/src/components/auth/use-sign-in-form.ts` to include an optional `totpCode` field and to detect the `totp-required` response, switching the form into a "second factor" state; verify `web/src/components/auth/__tests__/use-sign-in-form.test.ts` covers the state transition
- [x] 6.3 Update `web/src/routes/_app/_auth/login.tsx` to render a TOTP code input (with view-transition animation per project conventions) when the second-factor state is active; verify the component test in `web/src/routes/_app/_auth/__tests__/` covers rendering and submission

## 7. SPA — Account Settings

- [x] 7.1 Add `qrcode.react` to `web/package.json`; verify `pnpm install` succeeds
- [x] 7.2 Create `web/src/components/account/two-factor-section.tsx` showing 2FA status with an enable flow (QR code from provisioning URI, manual secret, confirm code input, one-time recovery codes display) and a manage flow (regenerate codes, disable — each prompting for a current TOTP code); verify `web/src/components/account/__tests__/two-factor-section.test.tsx` covers both flows
- [x] 7.3 Create `web/src/components/account/use-two-factor.ts` hook with TanStack Mutations for setup/confirm/disable/regenerate; verify `web/src/components/account/__tests__/use-two-factor.test.ts` covers each mutation
- [x] 7.4 Integrate `TwoFactorSection` into the profile page (`web/src/components/account/profile-content.tsx`); verify the profile page test still passes and the new section renders

## 8. E2E & Documentation

- [x] 8.1 Add a Playwright E2E test in `e2e/` covering: enable 2FA from account settings (mock authenticator by computing a valid TOTP code from the displayed secret), log out, log in with password + TOTP code, log in with a recovery code; verify `pnpm --filter e2e test` passes
- [ ] 8.2 Update `docs/` (authentication or account page) and `README.md` docs table if a new page is added, documenting the 2FA user flow and the `TOTP_ENCRYPTION_KEY` variable; verify documented commands run as written
- [ ] 8.3 Run the full quality gates: `make lint`, `make test`, `CI=1 pnpm test`, `make openapi` (drift check), and the E2E suite; verify all pass with clean stderr/stdout (no new warnings)

## Workflow follow-up

- Archive the change after implementation is complete and reviewed (`openspec-archive-change`).
- Consider a follow-up change for admin-initiated 2FA reset (for users who lose both authenticator and recovery codes).
