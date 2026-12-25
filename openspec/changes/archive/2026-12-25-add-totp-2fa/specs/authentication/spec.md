# Spec Delta: Authentication

## MODIFIED Requirements

### Requirement: Credentials Login

The system SHALL allow existing users to log in with an email address and
password. Account status and email verification SHALL NOT block login; they
control which tenant data the session may read and are surfaced as UI hints.
When TOTP 2FA is enabled on the account, the system SHALL additionally require
a valid 6-digit TOTP code before creating the session.

#### Scenario: Successful login

- **GIVEN** an existing account with a password
- **WHEN** they submit valid email and password credentials
- **THEN** a JWT session is created and the user is redirected to the dashboard

#### Scenario: Invalid credentials

- **GIVEN** a user exists in the system
- **WHEN** they submit an incorrect password or non-existent email
- **THEN** the system returns an authentication error without disclosing which field was wrong and performs the same bcrypt work in both cases

#### Scenario: Unapproved account

- **GIVEN** a signed-in user whose status is `PENDING` or `REJECTED`
- **WHEN** they open a tenant data page
- **THEN** the page hides tenant data and shows the account status instead of refusing the session

#### Scenario: Unverified email

- **GIVEN** a signed-in user whose email is not verified
- **WHEN** they open the dashboard
- **THEN** a dismissible verification banner is shown and the session remains valid

#### Scenario: Turnstile validation

- **GIVEN** Cloudflare Turnstile is enabled via environment variable
- **WHEN** a login attempt is made without a valid Turnstile token and without a registration autologin grant
- **THEN** the login is rejected before any credential check

#### Scenario: Login with 2FA enabled — code required

- **GIVEN** an account with TOTP 2FA enabled
- **WHEN** the user submits valid email and password but no TOTP code
- **THEN** the system responds indicating a second factor is required, without creating a session

#### Scenario: Login with 2FA enabled — valid code

- **GIVEN** an account with TOTP 2FA enabled
- **WHEN** the user submits valid email, password, and a correct current TOTP code
- **THEN** a JWT session is created and the user is redirected to the dashboard

#### Scenario: Login with 2FA enabled — invalid code

- **GIVEN** an account with TOTP 2FA enabled
- **WHEN** the user submits valid email and password but an incorrect or expired TOTP code
- **THEN** the system returns an authentication error without creating a session and without revealing whether the password or the code was wrong

#### Scenario: Login with 2FA enabled — recovery code

- **GIVEN** an account with TOTP 2FA enabled and unused recovery codes
- **WHEN** the user submits valid email, password, and a valid unused recovery code instead of a TOTP code
- **THEN** a JWT session is created, the recovery code is marked as used, and the user is redirected to the dashboard

#### Scenario: Login with 2FA enabled — used recovery code

- **GIVEN** an account with TOTP 2FA enabled
- **WHEN** the user submits a recovery code that has already been used
- **THEN** the system returns an authentication error without creating a session

---

## ADDED Requirements

### Requirement: TOTP 2FA Enrollment

The system SHALL allow a signed-in user to enable TOTP-based two-factor
authentication on their own account. Enrollment SHALL require the user to
verify possession of the authenticator by submitting a valid code generated
from the displayed secret before 2FA becomes active.

#### Scenario: Start 2FA enrollment

- **GIVEN** a signed-in user who has not enabled 2FA
- **WHEN** they request to set up two-factor authentication
- **THEN** the system generates a new TOTP secret, returns it along with a QR code provisioning URI and a set of single-use recovery codes, and does not yet enable 2FA on the account

#### Scenario: Confirm 2FA enrollment with valid code

- **GIVEN** a signed-in user with a pending 2FA enrollment (secret generated, not yet confirmed)
- **WHEN** they submit a valid current TOTP code for that secret
- **THEN** 2FA is enabled on the account, the pending secret becomes the active secret, and subsequent credential logins require a second factor

#### Scenario: Confirm 2FA enrollment with invalid code

- **GIVEN** a signed-in user with a pending 2FA enrollment
- **WHEN** they submit an incorrect TOTP code
- **THEN** 2FA is not enabled and the pending enrollment remains for another attempt

#### Scenario: Recovery codes shown once

- **GIVEN** a user completing 2FA enrollment
- **WHEN** enrollment is confirmed
- **THEN** the recovery codes are displayed exactly once; the system stores only their hashes and cannot show them again

---

### Requirement: TOTP 2FA Management

The system SHALL allow a signed-in user with 2FA enabled to disable it or
regenerate recovery codes, each requiring confirmation with a valid current
TOTP code.

#### Scenario: Disable 2FA with valid code

- **GIVEN** a signed-in user with 2FA enabled
- **WHEN** they submit a valid current TOTP code to disable 2FA
- **THEN** 2FA is disabled, the TOTP secret and all recovery codes are removed, and subsequent logins require only email and password

#### Scenario: Disable 2FA with invalid code

- **GIVEN** a signed-in user with 2FA enabled
- **WHEN** they submit an incorrect TOTP code to disable 2FA
- **THEN** 2FA remains enabled and the request is rejected

#### Scenario: Regenerate recovery codes

- **GIVEN** a signed-in user with 2FA enabled
- **WHEN** they submit a valid current TOTP code to regenerate recovery codes
- **THEN** all previous recovery codes are invalidated, a new set is generated and displayed once, and only the new hashes are stored

#### Scenario: 2FA status visible in account

- **GIVEN** a signed-in user
- **WHEN** they read their account details
- **THEN** the response indicates whether 2FA is enabled, without exposing the TOTP secret or recovery codes

---

### Requirement: TOTP Secret Protection

The system SHALL store TOTP secrets encrypted at rest and SHALL store recovery
codes only as bcrypt hashes. The system SHALL NOT return the TOTP secret or
recovery codes in any API response after enrollment is confirmed.

#### Scenario: Secret not exposed after enrollment

- **GIVEN** a user with 2FA enabled
- **WHEN** any API endpoint returns account data
- **THEN** the TOTP secret and recovery codes are never included in the response

#### Scenario: Recovery codes hashed at rest

- **GIVEN** a user with 2FA enabled and recovery codes generated
- **WHEN** the recovery codes are stored
- **THEN** only bcrypt hashes of the codes are persisted; the plaintext codes exist only in the single enrollment response
