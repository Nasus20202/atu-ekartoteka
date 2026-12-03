# Tasks

## 1. Pruning in the Charge Importer

- [x] 1.1 Add `IMPORT_PRUNE_PAIR_BATCH_SIZE` (200) and `CHARGE_PRUNE_WARNING_THRESHOLD` (50) to `src/lib/import/rules/constants.ts`, and the `charges-removed` member to `ImportWarningKind`
- [x] 1.2 In `src/lib/import/importers/charges.ts` add a `warnings` parameter and a pruning step after create and update: build the apartment and period pairs with their file line numbers from `validEntries`, find stale rows with batched `findMany` + `notIn`, delete them by id, set `stats.deleted`, push one `charges-removed` warning per row. Skip it when create or update added an error. Keep the file under 200 lines by moving pruning into `src/lib/import/importers/charge-pruning.ts`
- [x] 1.3 Pass `result.warnings` from `importHoaInTransaction` in `src/lib/import/pipeline/import-hoa-transaction.ts`
- [x] 1.4 Test the importer in `src/lib/import/importers/__tests__/charges.test.ts` and `charge-pruning.test.ts`: removed line deleted, kept lines untouched, other period and other apartment never queried, unchanged file deletes nothing, empty and fully skipped file deletes nothing, create error skips pruning, batching beyond 200 pairs, synthetic duplicate line numbers kept, one warning per removed row with period, line and amount. Verify with `CI=1 pnpm vitest --run src/lib/import/importers`

## 2. Handler Integration

- [x] 2.1 Test through `processBatchImport` in `src/lib/import/__tests__/import-handler-pruning.test.ts`: stale charge removed and reported in the result, unchanged file removes nothing, clean import still deletes everything and reports no pruning. Verify with `CI=1 pnpm vitest --run src/lib/import/__tests__`

## 3. Result Card and Warning Group

- [x] 3.1 Register `charges-removed` in `WARNING_GROUPS` (after `line-total`, before `skipped-records`) with the Polish title, description and a summary giving total and apartment count, plus the large-removal notice above `CHARGE_PRUNE_WARNING_THRESHOLD`; test in `src/components/import/__tests__/warning-groups.test.ts` including group order, summary and the threshold edge (50 vs 51)
- [x] 3.2 Show `Usuniętych` in the charge section of `src/components/import/import-result-card.tsx` when `charges.deleted > 0`, wrapped like the other result content; test in `src/components/import/__tests__/import-results-removed-charges.test.tsx` that the count and the warning group render, and are absent when nothing was removed

## 4. Import Logs

- [x] 4.1 Text-file pipeline (`import:handler`): log the files received per kind with the `cleanImport` and `skipValidation` options, the parsed row counts, a warning when validation blocks the HOA (error kinds and counts), the removed charge count (warning above `CHARGE_PRUNE_WARNING_THRESHOLD`) and the HOA's duration and warning count on completion; log a warning for a HOA without files and a batch summary. Only IDs, counts and kinds, never names, e-mail addresses or file contents. Verify the log calls in `src/lib/import/__tests__/import-handler-logging.test.ts`
- [x] 4.2 Settlement pipeline (`settlements:import`, `settlements:clean-import`): log the run start with its options and file count, an info line per saved file (document type, created, updated, unchanged), a warning for a rejected file (error kinds and count, no file name), and the clean import outcome (removed utility and annual counts, or the abort); verify in `src/lib/settlements/use-cases/__tests__/import-settlements-logging.test.ts`

## 5. Visual Baselines

- [x] 5.1 Add a visual test `import summary with removed charges` to `e2e/visual/admin-import.spec.ts` with a fixed response whose charge statistics have `deleted > 0` and several `charges-removed` warnings, and assert there is no horizontal overflow; generate the desktop and mobile baselines with `pnpm test:e2e:visual:update` on Linux and open each image to check the layout
- [x] 5.2 Confirm the existing `admin-import` and `admin-settlement-import` baselines are unchanged (the `Usuniętych` cell is hidden at zero) by running `pnpm test:e2e:visual` for those specs
- [x] 5.3 Test that the `Usuniętych` count sits in an animated wrapper like the rest of the result content (the view-change rule), in `src/components/import/__tests__/import-results-removed-charges.test.tsx`

## 6. Specs and Docs

- [x] 6.1 Update `docs/importing-data.md`: the clean import section (a normal import now removes charges of the apartments and periods in the file, and a clean import is still needed when a charge's whole period is missing from the file), the warnings table (`Usunięte naliczenia`), and replace the troubleshooting row "Old charges are still there after import"
- [x] 6.2 Merge the delta into `openspec/specs/data-import/spec.md` when archiving; keep the spec index line in `openspec/config.yaml` accurate

## 7. Verification

- [x] 7.1 Run `pnpm install` if `node_modules` is missing, then `pnpm lint`, `pnpm exec tsc --noEmit`, `pnpm exec prettier --check .` and `CI=1 pnpm test`; read the stdout and stderr blocks and fix every warning
- [x] 7.2 If a database is available, run one real import twice against it (second file without one line) and confirm the charge is gone and reported; otherwise say it was not run

## Workflow follow-up

- Archive the change with the OpenSpec archive skill after the user approves the result.
