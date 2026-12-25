# Proposal: Add Optional TOTP 2FA

## Why

User accounts currently rely solely on a password (or Google OAuth) for authentication. Adding optional Time-based One-Time Password (TOTP) two-factor authentication gives users an additional layer of security for their accounts, protecting sensitive HOA and payment data against compromised credentials.

## What Changes

- Users can enable TOTP 2FA from their account settings by scanning a QR code with an authenticator app (e.g., Google Authenticator, Authy, 1Password).
- When 2FA is enabled, login requires both the password and a 6-digit TOTP code.
- Users can disable 2FA from their account settings (requires confirming with a valid TOTP code).
- Recovery codes are generated when 2FA is enabled, allowing account access if the authenticator device is lost.
- Google OAuth sign-in is unaffected; 2FA applies only to credentials-based login.

## Non-goals

- SMS-based 2FA (outside scope; TOTP only).
- Admin-enforced 2FA for all users (each user opts in individually).
- WebAuthn/FIDO2 hardware keys (future consideration, not in this change).
- 2FA for Google OAuth accounts (Google handles its own 2FA).

## Capabilities

### New Capabilities

None — this extends the existing authentication capability.

### Modified Capabilities

- `authentication`: Add requirements for optional TOTP 2FA enrollment, login with a second factor, recovery codes, and 2FA management in account settings.

## Impact

- **Database**: New `TotpStatus` enum (`DISABLED`, `PENDING`, `ENABLED`), new fields on the `User` table (`totpStatus`, `totpSecret`), and a new `RecoveryCode` table for hashed recovery codes.
- **API**: New endpoints under `/api/account/` for 2FA setup, verification, and management; modified `/api/auth/login` to accept an optional TOTP code.
- **SPA**: New UI in account settings for 2FA enrollment (QR code display, code entry) and management; updated login form to prompt for a TOTP code when required.
- **Dependencies**: A TOTP library (e.g., `pquerna/otp` for Go, `otplib` or similar for QR code generation in the SPA).
- **Security**: TOTP secrets must be encrypted at rest; recovery codes must be hashed (bcrypt) before storage.
