# Proposal

## Why

The payment record sends its twelve monthly charges and twelve monthly payments as flat keys (`calculatedJanuaryCharges` ... `calculatedDecemberCharges`, `januaryPayments` ... `decemberPayments`) and its derived closing balance as `calculatedClosingBalance`. The import file, the stored data and the plan format all describe a month as one position of a twelve-value list, so the flat keys force every consumer to map names to months, and the `calculated` prefix exposes how the value was derived instead of what it is.

## What Changes

- **BREAKING** The payment record returns `monthPayments` and `monthCharges` as arrays of twelve decimal strings, January first, replacing the flat `januaryPayments` ... `decemberPayments` and `calculatedJanuaryCharges` ... `calculatedDecemberCharges` keys.
- **BREAKING** The derived closing balance is returned as `closingBalance`, replacing `calculatedClosingBalance`.
- The OpenAPI schema describes these fields with the same shape as the import file's monthly lists: twelve decimal values, January first.
- The legacy values from the import file (`monthlyPayments`, `monthlyCharges`, and the file's closing balance) stay internal and are never returned, as the existing requirement already states.
- The SPA reads the arrays. Its payment table, summary tiles, charts, dashboard cards and PDF documents use the same values as before.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `charges-and-payments`: a new requirement fixes the payment record's monthly figures to twelve-item arrays and its derived closing balance to `closingBalance`, and states that the legacy file values are never returned.

## Impact

- `internal/payments/dto.go` and `internal/payments/payment.go` (`MonthKeys`, `CalculatedChargeKeys`, `MarshalJSON`): the record is marshalled with the arrays and `closingBalance`.
- `internal/app/router.go` and the payment endpoints under `/api/payments/*` and the dashboard: their responses change shape.
- `web/openapi.json` and `web/src/platform/api/schema.d.ts` (regenerated).
- SPA consumers of the flat keys: `web/src/lib/payments/`, `web/src/components/payments/`, `web/src/components/dashboard/`, `web/src/components/pdf/`, `web/src/pages/dashboard/`, and their fixtures and tests.
- Go tests that assert the flat keys: `internal/payments/`, `internal/app/routes_matrix_test.go`, `internal/dashboard/httpapi/handlers_test.go`.
- No database migration and no change to stored data or to the import.
