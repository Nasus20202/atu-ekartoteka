# Design: TOTP 2FA

## Context

The authentication system uses a slice layout under `internal/auth/` with `httpapi` (handlers), `usecase` (business logic), and `store` (SQL via sqlc). The session is an HS256 JWT carrying only the account ID; roles, status, and `mustChangePassword` are read from the database on every check. Login is handled by `Service.Login` in `internal/auth/usecase/login.go`, which currently verifies email + password (+ Turnstile) and returns an `Identity`.

The `User` table (see `migrations/20261213000000_baseline.sql`) has no 2FA-related columns. Account self-service lives under `/api/account/` with the SPA profile page at `web/src/components/account/`.

See proposal.md for motivation and `specs/authentication/spec.md` (delta) for the required behavior.

## Goals / Non-Goals

**Goals:**

- Add optional TOTP 2FA for credentials-based accounts, following the existing slice architecture and security conventions.
- Store TOTP secrets encrypted at rest; store recovery codes only as bcrypt hashes.
- Integrate with the existing login flow so a second factor is required only when enabled.

**Non-Goals:**

- 2FA for Google OAuth accounts (Google handles its own).
- Admin-enforced 2FA policy.
- SMS or email-based second factors.

## Decisions

### 1. TOTP library: `pquerna/otp` (Go)

The de-facto standard Go library for TOTP/HOTP. It provides secret generation, provisioning URI construction (for QR codes), and code validation with clock-drift tolerance. Alternative considered: implementing RFC 6238 from scratch — rejected as error-prone for a security-sensitive feature.

### 2. Secret encryption at rest

TOTP secrets are encrypted before storage using AES-256-GCM with a key derived from a new environment variable `TOTP_ENCRYPTION_KEY` (documented in `.env.example`). The key is a 32-byte base64 value. The existing `internal/platform/` infrastructure pattern is followed — a small `internal/auth/totp.go` file handles encrypt/decrypt. Alternative considered: storing secrets plaintext — rejected; secrets must not be readable from a database dump.

### 3. Database schema changes

New migration (goose, in `migrations/`):

- New enum type: `CREATE TYPE public."TotpStatus" AS ENUM('DISABLED', 'PENDING', 'ENABLED')` — follows the existing pattern of `AccountStatus`, `AuthMethod`, `UserRole`, `VotingStatus`.
- `User` table: add `totpStatus` (`TotpStatus`, not null, default `'DISABLED'`) and `totpSecret` (text, nullable — encrypted secret, set in both `PENDING` and `ENABLED` states, cleared on disable).
- New `RecoveryCode` table: `id` (text PK), `userId` (text FK), `codeHash` (text — bcrypt hash), `used` (boolean), `createdAt`, `updatedAt`.

The enum replaces a boolean flag + separate pending-secret column. It makes invalid states unrepresentable at the database level (e.g., "enabled but no secret") and is consistent with how the project models every other state machine. State transitions:

| From       | To         | Trigger                                                                                         |
| ---------- | ---------- | ----------------------------------------------------------------------------------------------- |
| `DISABLED` | `PENDING`  | `POST /api/account/totp/setup` — secret generated and stored                                    |
| `PENDING`  | `ENABLED`  | `POST /api/account/totp/confirm` — valid code submitted                                         |
| `PENDING`  | `DISABLED` | Setup abandoned or re-started (secret overwritten)                                              |
| `ENABLED`  | `DISABLED` | `POST /api/account/totp/disable` — valid code submitted; secret cleared, recovery codes deleted |

Recovery codes are bcrypt-hashed (cost matching the existing password hashing) because they are bearer credentials.

### 4. Login flow modification

`Service.Login` gains an optional `TotpCode` field in `LoginInput`. After password verification succeeds:

- If `totpStatus` is `DISABLED` or `PENDING` → proceed as today (a pending enrollment does not affect login).
- If `totpStatus` is `ENABLED` and no code is provided → return a distinct result indicating "second factor required" (the handler answers 401 with code `totp-required`; the SPA then shows the TOTP input).
- If a code is provided → validate against the decrypted secret (accepting ±1 time step for clock drift). If valid → proceed. If invalid → check whether it matches an unused recovery code (constant-time comparison against bcrypt hashes); if so, mark it used and proceed. Otherwise → refuse with the same generic `invalid-credentials` answer.

The login response shape does not change on success. The "second factor required" signal uses a new stable error code `totp-required` so the SPA can distinguish it from bad credentials without revealing account existence.

### 5. New API endpoints (all under `/api/account/`, policy `User`)

| Method | Path                               | Purpose                                                                                                                                                                            |
| ------ | ---------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `POST` | `/api/account/totp/setup`          | Generates a new secret, sets `totpStatus` to `PENDING`; returns `{ secret, provisioningUri, recoveryCodes }`. Recovery codes are shown here and again on confirm — once each.      |
| `POST` | `/api/account/totp/confirm`        | Body `{ code }`. Validates the code against the pending secret; on success sets `totpStatus` to `ENABLED`, stores recovery code hashes. Returns the recovery codes one final time. |
| `POST` | `/api/account/totp/disable`        | Body `{ code }`. Validates a current TOTP code; on success sets `totpStatus` to `DISABLED`, clears `totpSecret`, and deletes all recovery codes.                                   |
| `POST` | `/api/account/totp/recovery-codes` | Body `{ code }`. Validates a current TOTP code; invalidates all existing recovery codes, generates and returns a new set.                                                          |

`GET /api/account/me` (existing) gains a `totpStatus` field (`DISABLED` / `PENDING` / `ENABLED`) in its response.

Rate limiting follows the existing pattern: `httpx.RateLimit` on the confirm/disable endpoints to slow online brute-force of 6-digit codes.

### 6. SPA changes

- **Login page** (`web/src/routes/_app/_auth/login.tsx`): when the login attempt returns `totp-required`, the form swaps (with the standard view-transition animation) to a TOTP code input. Submitting retries login with the code included.
- **Account settings** (`web/src/components/account/`): a new `TwoFactorSection` component on the profile page showing 2FA status. When disabled: an "Enable 2FA" button that starts enrollment — shows the QR code (rendered from the provisioning URI with a QR library such as `qrcode.react`), a manual-entry secret, a code input to confirm, and finally the one-time recovery codes display. When enabled: buttons to regenerate recovery codes or disable 2FA, each prompting for a current TOTP code.
- New hook `use-two-factor.ts` co-located with the component, using TanStack Query/Mutation per project conventions.

### 7. QR code rendering

The SPA renders the QR code client-side from the `provisioningUri` returned by the setup endpoint, using `qrcode.react`. The secret never transits beyond the setup/confirm responses. Alternative considered: server-side QR generation — rejected; it would add an image-generation dependency to the Go binary for no benefit.

## Risks / Trade-offs

- [Online brute-force of 6-digit TOTP codes] → Rate limiting on login (already present: 600/min per email) and on confirm/disable endpoints; bcrypt work on every guess is not applicable to TOTP, so rate limiting is the primary defense. ±1 step drift window slightly increases the valid code space; accepted as standard practice.
- [Lost authenticator device] → Recovery codes mitigate; users without both are locked out and need an admin to reset 2FA (admin reset is out of scope for this change; flagged as a follow-up).
- [Encryption key management] → `TOTP_ENCRYPTION_KEY` must be stable across deployments; losing it makes all TOTP secrets unreadable (users would need to re-enroll). Documented in `.env.example` and `docs/`.
- [Clock drift] → ±1 time step (30s) tolerance on validation; standard for TOTP.

## Migration Plan

1. Add the goose migration (new enum type, new columns + `RecoveryCode` table). Non-destructive; existing users have `totpStatus = 'DISABLED'` and are unaffected.
2. Deploy the server with the new endpoints and login changes. The SPA and API are versioned together (OpenAPI drift check in CI), so they ship atomically.
3. Rollback: revert the migration (drop columns, table, and enum type) and redeploy the previous binary. No data migration is needed since 2FA data is additive.

## Open Questions

None — the approach is fully specified above.
