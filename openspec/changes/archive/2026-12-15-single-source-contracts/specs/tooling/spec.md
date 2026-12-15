# Spec Delta

## ADDED Requirements

### Requirement: Server Messages Need A Polish Translation

Every English error message that a server package declares as a `...Message` constant SHALL have a Polish text in `web/src/platform/api/exact-messages.ts`. A Go test SHALL fail when a constant has no entry, so that a changed or new message cannot fall back to English in the SPA unnoticed. Server error messages SHALL be English.

#### Scenario: New message without a translation

- **GIVEN** a new `...Message` constant in a server package with no entry in `exact-messages.ts`
- **WHEN** the Go tests run
- **THEN** the test fails and names the message

#### Scenario: Changed message text

- **GIVEN** the text of a `...Message` constant is changed
- **WHEN** the Go tests run without the matching key being updated in `exact-messages.ts`
- **THEN** the test fails and names the message

### Requirement: Vote Answers And Error Codes Come From The OpenAPI Document

The SPA SHALL take the vote answer values and the error code values from the generated OpenAPI types, so that a change on the server reaches the client types through `make openapi` and `pnpm --filter web generate:api`, and CI fails when the generated files are out of date.

#### Scenario: New error code

- **GIVEN** a new stable error code added on the server
- **WHEN** the OpenAPI document and the SPA types are regenerated
- **THEN** the SPA's error-code type includes it, and the type check fails until its Polish fallback text is added
