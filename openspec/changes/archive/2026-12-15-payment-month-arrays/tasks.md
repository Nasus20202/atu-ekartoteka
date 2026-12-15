# Tasks

## 1. Server payment record

- [x] 1.1 Give `internal/payments/dto.go` `json:"monthPayments"`, `json:"monthCharges"` and `json:"closingBalance"` tags on the `Months` and decimal fields, and delete `MarshalJSON`
- [x] 1.2 Delete `MonthKeys` and `CalculatedChargeKeys` from `internal/payments/payment.go` and update the `_ struct{}` description of `Dto`
- [x] 1.3 Check the generated schema with `make openapi`: `monthPayments` and `monthCharges` are twelve-item arrays of decimal strings; set the schema explicitly in `internal/payments/httpapi` only if the reflector does not produce it
- [x] 1.4 Update the Go tests that assert the flat keys: `internal/payments/payments_test.go`, `internal/app/routes_matrix_test.go`, `internal/dashboard/httpapi/handlers_test.go`, and any test that reads `calculatedClosingBalance`
- [x] 1.5 Add a Go test that a payment record marshals to the arrays and `closingBalance`, and that no legacy file value appears in the output

## 2. SPA types and helpers

- [x] 2.1 Make `Payment` in `web/src/lib/payments/types/payment.ts` the schema's `Payments` type and drop the hand-written month key lists
- [x] 2.2 Rewrite `getNonEmptyMonths` in `web/src/lib/shared/utils/payment-months.ts` to read `monthPayments` and `monthCharges` by index
- [x] 2.3 Update `web/src/lib/payments/dto/payment-dto.ts` so `toPaymentPdfDto` maps each array to decimal strings and `closingBalance` is an amount key

## 3. SPA consumers

- [x] 3.1 Update `payment-table.tsx`, `payment-year-row.tsx` and `admin-payments-list.tsx` to read the arrays and `closingBalance`
- [x] 3.2 Update `apartments-section.tsx` and `dashboard/dashboard-data.ts` for the dashboard balances and chart
- [x] 3.3 Update `payment-summary.ts` and `payment-pdf-document.tsx` for the summary tiles and the PDF
- [x] 3.4 Update `web/src/__tests__/fixtures/payments.ts` and the SPA tests that use the flat keys

## 4. Generated files and checks

- [x] 4.1 Regenerate `web/openapi.json` and `web/src/platform/api/schema.d.ts` with `make openapi` and `pnpm --filter web generate:api`
- [x] 4.2 Run `make lint`, `make test`, `pnpm lint`, `pnpm tsc`, `CI=1 pnpm test`, and the tenant payment E2E specs
- [x] 4.3 Run `make deadcode` to confirm the removed key lists leave no unused code

## 5. Specs and docs

- [x] 5.1 Check `docs/` for any description of the payment fields and update it
- [x] 5.2 `openspec validate payment-month-arrays --strict`
