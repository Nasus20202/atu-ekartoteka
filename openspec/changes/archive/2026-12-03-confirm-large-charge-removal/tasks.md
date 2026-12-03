# Tasks

## 1. Rule and pipeline

- [x] 1.1 Add `CHARGE_REMOVAL_MIN_COUNT`, `CHARGE_REMOVAL_MAX_SHARE`, `chargeRemovalShare` and `needsChargeRemovalConfirmation` (share of the charges in scope, with a minimum count) in `src/lib/import/rules/charge-removal.ts`, the `ChargeRemoval` type, the `charge-removal-unconfirmed` error kind, `confirmedChargeRemovals` in `ImportOptions` and `pendingChargeRemoval` on the result types; tests next to the rule
- [x] 1.2 Throw `ChargeRemovalUnconfirmedError` from `importHoaInTransaction` after `importCharges`; catch it in `processBatchImport`, log a warn line, set the error and `pendingChargeRemoval`; add the kind to `UNSTORED_ERROR_KINDS`; tests for blocked, confirmed, insufficient confirmation, at the threshold and the share limits, the other HOAs unaffected and no file error for a held back HOA
- [x] 1.3 Parse and validate `confirmedChargeRemovals` in `src/app/api/admin/import/route.ts`; route tests

## 2. UI

- [x] 2.1 `ChargeRemovalAlert` component with the share, the card change and the single question (no top error boxes); error group entry; tests including the animated wrapper
- [x] 2.2 `handleConfirmChargeRemoval` in `use-import.ts` and the wiring through `ImportResults`; hook test
- [x] 2.3 Visual test of the blocked card, desktop and mobile, baselines from CI

## 3. End to end

- [x] 3.1 E2E: an import that would remove 51 charges is blocked and changes nothing, the button imports it and the charges are gone

## 4. Specs and docs

- [x] 4.1 `docs/importing-data.md`: the share rule, the confirmation, the troubleshooting row, the API option if documented
- [x] 4.2 Merge the deltas into `openspec/specs/` when archiving

## 5. Verification

- [x] 5.1 `pnpm lint`, `pnpm exec tsc --noEmit`, `pnpm exec prettier --check .`, `CI=1 pnpm test`, e2e for import
- [x] 5.2 Remove the removed-charge notice from `warning-groups.ts` and its tests
