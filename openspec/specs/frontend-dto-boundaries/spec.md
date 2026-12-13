# Capability: Frontend DTO Boundaries

## Purpose

Defines the DTO mapping rules for data that crosses from the Go server into the React SPA: every JSON response that the frontend consumes is built from named DTO types, and the browser never receives a database-shaped record.

## Requirements

### Requirement: Charges and Payments API DTO Mapping

The system SHALL map charge and payment data to named DTO types in the server before it is encoded, so that the SPA receives only the DTO shape.

#### Scenario: Payment rows use a DTO

- **WHEN** the payments API prepares yearly payment rows for the browser
- **THEN** each row is mapped to the payments DTO (`internal/payments/dto.go`) instead of being encoded from a store record

#### Scenario: Charge views use DTOs

- **WHEN** the charges API prepares grouped charge data for the browser
- **THEN** each charge item is mapped to a named charge DTO before it is encoded

#### Scenario: Browser PDF documents take DTO props

- **WHEN** a PDF download button receives payment or charge data from a page or component
- **THEN** its props use the SPA's DTO types, and any conversion into the shape the PDF document needs happens inside the PDF download flow rather than at the call site

---

### Requirement: DTOs Preserve Existing Charges and Payments Behaviour

The system SHALL preserve existing charges, payments, and PDF rendering behaviour while the DTO mappers produce the browser shape.

#### Scenario: Money is sent as a decimal string

- **WHEN** a payment or charge DTO carries an amount
- **THEN** the amount is a `shopspring/decimal` value, which encodes as a decimal string, so the browser never parses a floating-point number

#### Scenario: Charge values remain display-compatible

- **WHEN** a charge DTO is produced for the browser
- **THEN** all amounts and dates needed by the charge views and the PDF download buttons are present in the same format the views already display

---

### Requirement: User and Apartment API Responses Use DTO Contracts

The system SHALL map user and apartment data to named DTO types before that data is returned from the JSON API to the SPA.

#### Scenario: Admin users route returns DTO-mapped users

- **WHEN** the admin users API returns a paginated list of users
- **THEN** each user is encoded from the user DTO (`internal/users/dto.go`)
- **AND** nested apartment assignments are encoded from the apartment summary DTO instead of raw apartment rows

#### Scenario: Profile update returns a DTO-mapped user

- **WHEN** the profile endpoint returns the updated user after a successful profile change
- **THEN** the response carries the user DTO rather than the stored record

#### Scenario: Apartment detail returns a DTO-mapped apartment

- **WHEN** the admin apartment detail API returns apartment data
- **THEN** the top-level apartment fields are encoded from the apartment detail DTO (`internal/apartments/dto.go`)
- **AND** nested charges and payments use their own DTOs

#### Scenario: Apartment list returns DTO-mapped apartments

- **WHEN** an apartment list API returns rows for selection or management views
- **THEN** each apartment is encoded from the apartment summary DTO before it is returned

#### Scenario: Contract is published

- **GIVEN** a DTO returned by a route
- **WHEN** `make openapi` runs
- **THEN** the DTO is a named schema in `web/openapi.json`, from which the SPA's types are generated
