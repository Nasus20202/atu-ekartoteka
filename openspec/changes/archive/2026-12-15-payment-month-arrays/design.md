# Design

## Context

`internal/payments/dto.go` builds the payment record in `MarshalJSON`, which writes twenty-four flat month keys (`januaryPayments` ... `decemberPayments`, `calculatedJanuaryCharges` ... `calculatedDecemberCharges`) and `calculatedClosingBalance` from the struct's `Months` arrays. The OpenAPI schema is generated from the struct tags, so it documents the flat keys only through a description. The SPA hand-writes the `Payment` type and the month key lists in `web/src/lib/shared/utils/payment-months.ts`, and reads each month by key in about ten components and helpers.

## Goals / Non-Goals

**Goals:** the payment record returns `monthPayments` and `monthCharges` as twelve-item arrays and `closingBalance`; the OpenAPI schema documents exactly that; the SPA reads arrays and takes its type from the schema.

**Non-goals:** changing the stored data, the import, the legacy file values (they stay internal, as `Legacy Payment Fields Never Presented` requires), or the derivation rules. The internal Go names (`Payments`, `CalculatedCharges`, `CalculatedClosingBalance`) stay, so the change is confined to the wire format.

## Decisions

1. **Struct tags replace `MarshalJSON`.** The `Dto` fields get `json:"monthPayments"`, `json:"monthCharges"` and `json:"closingBalance"` on the `Months` and decimal fields. `MarshalJSON`, `MonthKeys` and `CalculatedChargeKeys` are deleted, because nothing else uses them. The reflector then documents the arrays itself. If it does not render `[12]decimal.Decimal` as a twelve-item array, the schema is set in `internal/payments/httpapi` rather than by hand-editing `openapi.json`.

2. **The SPA type comes from the schema.** `Payment` in `web/src/lib/payments/types/payment.ts` becomes `components['schemas']['Payments']`, as the earlier vote types do. `PaymentDtoSource` and `PaymentPdfDto` keep their shape, with the amount keys now the two arrays and `closingBalance`.

3. **Month helpers work on arrays.** `getNonEmptyMonths` in `payment-months.ts` iterates `monthPayments` and `monthCharges` by index. `PAYMENT_MONTH_FIELD_KEYS` and `CALCULATED_CHARGE_FIELD_KEYS` are removed.

4. **PDF and list mapping converts arrays element by element.** `toPaymentPdfDto` maps each array to decimal strings, so the PDF document and the list keep receiving strings.

5. **Breaking change in the API.** The response changes shape for every payment endpoint. The OpenAPI document and `schema.d.ts` are regenerated in the same change, and the spec delta records the new contract.

## Risks / Trade-offs

- A consumer missed in the SPA would read `undefined` and show zeros. Mitigation: the `Payment` type comes from the schema, so the type check fails on any remaining flat-key read, and fixtures are updated in the same change.
- The reflector may document a `[12]decimal.Decimal` as an open array. Mitigation: verify the generated `openapi.json` and set the schema explicitly if needed (decision 1).

## Migration Plan

Single change, no data migration. The server and SPA are built and deployed together, so there is no period where both shapes are served.
