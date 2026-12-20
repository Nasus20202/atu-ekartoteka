# Capability: Email Notifications

## Purpose

Provides transactional email delivery for all user-facing events: account lifecycle, authentication flows, and admin alerts. Messages are sent over SMTP with go-mail (`github.com/wneessen/go-mail`) and rendered from HTML (`html/template`) and plain-text (`text/template`) templates embedded in the binary.

---

## Requirements

### Requirement: SMTP Transport

The system SHALL send email via the SMTP server named by `SMTP_HOST`, using `SMTP_PORT`, `SMTP_SECURE`, `SMTP_USER` and `SMTP_PASS`. When `SMTP_HOST` is empty the system SHALL skip sending without raising an error.

#### Scenario: SMTP configured

- **GIVEN** the `SMTP_HOST` environment variable is set
- **WHEN** any email is dispatched
- **THEN** the SMTP client connects with implicit TLS when `SMTP_SECURE` is not `false`, and with opportunistic STARTTLS when it is `false`

#### Scenario: Port default

- **GIVEN** `SMTP_PORT` is not set
- **WHEN** the SMTP client is configured
- **THEN** it connects to port 465

#### Scenario: Authentication

- **GIVEN** `SMTP_USER` or `SMTP_PASS` is set
- **WHEN** the SMTP client connects
- **THEN** it authenticates opportunistically, preferring PLAIN and then LOGIN

#### Scenario: Certificate verification

- **GIVEN** `APP_ENV` is `production`
- **WHEN** the SMTP client opens a TLS connection
- **THEN** the server certificate is verified; in any other environment it is not

#### Scenario: SMTP not configured

- **GIVEN** `SMTP_HOST` is absent or empty
- **WHEN** any send method is called
- **THEN** the email is silently skipped; the metric is recorded with result `skipped`; no error is returned; the calling flow continues normally

#### Scenario: Skipped text logged in development

- **GIVEN** SMTP is not configured and `APP_ENV` is `development`
- **WHEN** a message is skipped
- **THEN** its plain-text body is written to the log with the message type

#### Scenario: Send failure

- **GIVEN** SMTP is configured but the server rejects the message
- **WHEN** the message is sent
- **THEN** the error is logged at `error` level with the message type and the underlying error, but no recipient address or subject; the metric is recorded with result `failure`; the result is `{ ok: false, reason: send-failed }`

#### Scenario: Message ID

- **WHEN** an email is sent
- **THEN** it has a unique `Message-ID` in the form `<id@domain>`, with the domain of the sender address

### Requirement: Email Templates

Every email type SHALL have an HTML template and a plain-text template in `internal/platform/email/templates/`, both embedded in the binary. Each type SHALL render its variables into a shared layout, one layout for HTML and one for plain text.

#### Scenario: HTML rendering

- **GIVEN** an email type and its variables
- **WHEN** its message is built
- **THEN** the HTML is rendered by `html/template` inside the shared HTML layout, and the variables are escaped

#### Scenario: Plain-text rendering

- **GIVEN** an email type and its variables
- **WHEN** its message is built
- **THEN** the plain-text part is rendered by `text/template` from its own template inside the shared text layout, and values are inserted as text

#### Scenario: Templates embedded at build time

- **GIVEN** the application is built
- **WHEN** an email is built at runtime
- **THEN** the templates are parsed once when the package is loaded from the embedded files, and no template file is read from disk

#### Scenario: Text variant stays equivalent

- **GIVEN** a template pair
- **WHEN** it is rendered with the same variables
- **THEN** the plain-text variant contains every link and value that the HTML variant contains

### Requirement: Email Visual Style

Every HTML email SHALL share one layout that uses the application's colours and typography, ends with a link to the privacy policy. The styles live once in `internal/platform/email/templates/email.css` and are inlined into every element at render time (go-premailer); only the dark-mode media query stays in a `<style>` block.

#### Scenario: Shared layout

- **GIVEN** any of the HTML templates
- **WHEN** it is rendered
- **THEN** it uses a table-based layout with the application name in a header, a white card on a light grey page, the primary colour `#2563eb`, the font stack starting with Geist, and all styles inline

#### Scenario: One call to action style

- **GIVEN** a template with an action link
- **WHEN** it is rendered
- **THEN** the action is a primary-coloured button regardless of email type, and the raw URL is shown below it as a fallback

#### Scenario: Narrow screens

- **GIVEN** a viewport of phone width
- **WHEN** an email is displayed
- **THEN** the card is at most 600 px wide and fills the width of narrower screens without horizontal scrolling

#### Scenario: Privacy policy link in every email

- **GIVEN** any email
- **WHEN** it is rendered
- **THEN** the footer contains a `Polityka prywatności` link to the application's absolute `/privacy` URL
- **AND** the plain-text part shows that URL once

#### Scenario: Account activation reaches people who never registered

- **GIVEN** an account activation email sent to an owner whose account an admin created
- **WHEN** it is rendered
- **THEN** it contains the privacy policy link, so the owner is informed where their data is described

### Requirement: Verification Email

The system SHALL send an email containing a verification link when a new user registers, and SHALL send a fresh one when the signed-in user asks for it.

#### Scenario: Verification email dispatched

- **GIVEN** a new tenant registers via credentials
- **WHEN** the registration use case creates the account
- **THEN** a `verification` email is sent to the user's address with subject "Potwierdź swój adres email" and a link of the form `{APP_URL}/verify-email?token={token}`, and the link is valid for 24 hours

#### Scenario: Unsent verification removed

- **GIVEN** the verification email cannot be sent
- **WHEN** the send fails
- **THEN** the stored verification code is deleted so the user can request another one without waiting for the resend limit

#### Scenario: Resend verification

- **GIVEN** a signed-in user
- **WHEN** they call `POST /api/account/verification`
- **THEN** a fresh token is generated and a new verification email is dispatched

### Requirement: Password Reset Email

The system SHALL send a password reset link when requested for an account that has a password.

#### Scenario: Reset email dispatched

- **GIVEN** a user submits a forgot-password request for an existing email with a password
- **WHEN** the request is processed
- **THEN** a `password_reset` email is sent with subject "Resetowanie hasła" and a link of the form `{APP_URL}/reset-password?token={token}`, and the token is valid for one hour

#### Scenario: Reset email sent after the response

- **GIVEN** a forgot-password request for an existing account
- **WHEN** the request is accepted
- **THEN** the response is returned without waiting for SMTP, and the email is sent by a background task that carries the request context

#### Scenario: No email for unknown or Google accounts

- **GIVEN** a forgot-password request for an unknown address or an account that signs in only with Google
- **WHEN** the request is processed
- **THEN** no email is sent and the response is the same as for a registered address

### Requirement: Account Approved Email

The system SHALL notify a tenant when an admin approves their account.

#### Scenario: Approval notification

- **GIVEN** an admin sets a tenant's status to `APPROVED`
- **WHEN** the status update is persisted
- **THEN** an `account_approved` email is sent to the tenant with subject "Twoje konto zostało zatwierdzone" and a link to `/login`

#### Scenario: Notification failure does not break approval

- **GIVEN** the email service fails to deliver the approval notification
- **WHEN** the failure is returned
- **THEN** the error is logged but not returned to the caller; the admin's response confirms the approval regardless

### Requirement: Email Send Outcome

Every email send method SHALL return a result value and SHALL NOT panic or return an error to its caller. The result SHALL be `{ ok: true, delivery: sent | skipped }` or `{ ok: false, reason: send-failed }`. `skipped` means SMTP is not configured and nothing was sent, which is not an error. Callers SHALL branch on `ok` and log the `reason`.

#### Scenario: SMTP failure is a failed result

- **GIVEN** the SMTP server rejects a message
- **WHEN** the caller sends the email
- **THEN** the service logs the failure, records a `failure` metric and returns `{ ok: false, reason: send-failed }`

#### Scenario: SMTP is not configured

- **GIVEN** `SMTP_HOST` is not set
- **WHEN** the caller sends the email
- **THEN** nothing is sent, a `skipped` metric is recorded and the result is `{ ok: true, delivery: skipped }`

#### Scenario: Message cannot be built

- **GIVEN** rendering the message fails
- **WHEN** the caller sends the email
- **THEN** the result is `{ ok: false, reason: send-failed }`, a `failure` metric is recorded and nothing is sent

### Requirement: Account Activation Email

The system SHALL send the login email and a temporary password to users whose accounts are created by an admin via bulk creation.

#### Scenario: Activation email dispatched

- **GIVEN** an admin bulk-creates accounts for unassigned apartments
- **WHEN** each account is created
- **THEN** an `account_activation` email is sent with subject "Twoje konto zostało utworzone – ustaw nowe hasło", containing the recipient's email address, the temporary password and a link to `/login`

#### Scenario: Emails sent in chunks

- **GIVEN** the accounts created by one bulk request
- **WHEN** the activation emails are sent
- **THEN** they are sent five at a time, and each chunk is awaited before the next one starts

#### Scenario: Failed activation email does not undo the account

- **GIVEN** an activation email that is not delivered
- **WHEN** its result is not ok
- **THEN** the failure is logged and counted in the bulk result's `emailFailed`, and the account is kept

### Requirement: Admin New-User Notification

The system SHALL notify all admins by email when a new user self-registers or signs in via Google for the first time.

#### Scenario: All admins notified

- **GIVEN** at least one admin user exists in the database
- **WHEN** a new tenant account is created (credentials registration or first Google sign-in)
- **THEN** an `admin_notification` email with subject "Nowa rejestracja użytkownika - wymaga zatwierdzenia" is sent to every user with role `ADMIN`, concurrently; a failure for one admin is logged and does not stop the others

#### Scenario: No admins found

- **GIVEN** no admin users exist in the database
- **WHEN** the notification runs
- **THEN** a warning is logged and the registration or sign-in still succeeds

#### Scenario: Notification does not break the caller

- **GIVEN** any code path that triggers an admin notification
- **WHEN** the notification fails
- **THEN** the failure is logged and does not propagate to the caller

### Requirement: Vote Confirmation Email

The system SHALL email a voter a confirmation link before a ballot is counted. The message SHALL state how many minutes the link is valid, that it works once, and that it must be ignored if the voter did not request it, and SHALL be recorded with email type `vote_confirmation`.

#### Scenario: Link requested

- **WHEN** a tenant submits a ballot
- **THEN** one email with the confirmation link is sent to the account's address
- **AND** the metric is recorded as `vote_confirmation`

### Requirement: Voting Notification Email

The system SHALL email an eligible user a notification that a voting is open, with a link to it, when an admin sends it. The message SHALL be recorded with email type `voting_notification`.

#### Scenario: Admin notifies users

- **WHEN** an admin notifies two eligible users about an active voting
- **THEN** each of them receives one email linking to the voting

---

### Requirement: Email Metrics

Every email send attempt SHALL be recorded in the `ekartoteka.email.sent` counter with the attributes `type` and `result`.

#### Scenario: Successful send

- **GIVEN** an email is sent successfully
- **WHEN** the send completes
- **THEN** `ekartoteka.email.sent` is incremented with `type=<email type>` and `result=success`

#### Scenario: Failed send

- **GIVEN** the SMTP server rejects the message
- **WHEN** the send fails
- **THEN** the counter is incremented with `result=failure`

#### Scenario: Skipped send

- **GIVEN** SMTP is not configured
- **WHEN** a send is attempted
- **THEN** the counter is incremented with `result=skipped`

## Email types

| Type                  | Subject (Polish)                                    | Trigger                                       |
| --------------------- | --------------------------------------------------- | --------------------------------------------- |
| `verification`        | Potwierdź swój adres email                          | New credentials registration, resend request  |
| `password_reset`      | Resetowanie hasła                                   | Forgot-password request                       |
| `account_approved`    | Twoje konto zostało zatwierdzone                    | Admin approves a tenant                       |
| `account_activation`  | Twoje konto zostało utworzone – ustaw nowe hasło    | Admin bulk-creates an account                 |
| `admin_notification`  | Nowa rejestracja użytkownika - wymaga zatwierdzenia | New self-registration or first Google sign-in |
| `vote_confirmation`   | Potwierdź swój głos                                 | Tenant submits a ballot                       |
| `voting_notification` | Nowe głosowanie w Twojej wspólnocie                 | Admin notifies selected users about a voting  |

## Templates

Each email type is a pair of files in `internal/platform/email/templates/`: `<name>.html.tmpl` and `<name>.txt.tmpl`, plus the shared `layout.html.tmpl`, `layout.txt.tmpl` and the stylesheet `email.css`. The Go code that fills them is one file per message in `internal/platform/email/`.

| Email type            | Template name         |
| --------------------- | --------------------- |
| `verification`        | `verification`        |
| `password_reset`      | `password-reset`      |
| `account_approved`    | `account-approved`    |
| `account_activation`  | `account-activation`  |
| `admin_notification`  | `new-user-admin`      |
| `vote_confirmation`   | `vote-confirmation`   |
| `voting_notification` | `voting-notification` |

## Environment variables

| Variable          | Required | Default                 | Description                                         |
| ----------------- | -------- | ----------------------- | --------------------------------------------------- |
| `SMTP_HOST`       | No       | -                       | SMTP server hostname; omitting disables email       |
| `SMTP_PORT`       | No       | `465`                   | SMTP server port                                    |
| `SMTP_SECURE`     | No       | `true`                  | `"true"` for TLS (port 465), `"false"` for STARTTLS |
| `SMTP_USER`       | No       | -                       | SMTP authentication username                        |
| `SMTP_PASS`       | No       | -                       | SMTP authentication password                        |
| `EMAIL_FROM`      | No       | `noreply@example.com`   | Sender address                                      |
| `EMAIL_FROM_NAME` | No       | -                       | Sender display name                                 |
| `APP_URL`         | No       | `http://localhost:3000` | Base URL used to build links in emails              |
