# Proposal

## Why

A charge (naliczenie) that was entered wrongly in the legacy program (BazaN)
and then deleted there stays in ekartoteka forever. A normal import only
creates and updates charges, matched by `apartmentId + period +
externalLineNo`; nothing removes a row that is no longer in `nal_czynsz.txt`.
The only way to drop it today is a clean import, which deletes every charge,
notice and payment of the association, including years the new file does not
contain. Tenants keep seeing, and owing, a charge that no longer exists.

Charge notifications already behave correctly: a normal import deletes the
ones missing from the file. Charges are the odd one out.

## What Changes

- A normal (non-clean) import deletes the charges of an apartment and period
  that are no longer in the file. Only apartment and period pairs that appear in
  `nal_czynsz.txt` are pruned; every other period and apartment is untouched.
- Each removed charge is reported as a warning (new kind `charges-removed`)
  naming the apartment, period, line, description and amount.
- The deleted count is stored in the charge statistics (`stats.deleted`) and
  shown on the import result card.
- When one association loses an unusually large number of charges in a single
  import, the warning group says so and asks the admin to check that the export
  is complete.
- Pruning never runs when the file has no usable charge rows, and never in
  the same import as a failed charge write.
- `docs/importing-data.md` describes the new behaviour and its limit.

## Non-goals

- Pruning by period alone, across apartments the file does not list. The file
  is not guaranteed to be a complete export, so a missing apartment is not
  treated as a deletion.
- Removing the last remaining charge of an apartment and period when that
  pair is absent from the file. Use a clean import for that case.
- Pruning payments. They are matched per apartment and year and updated in
  place, so a wrong payment is corrected by re-importing it.
- A screen for deleting charges by hand. Charges mirror BazaN, so a manual
  delete would be undone by the next import while the charge still exists there.
- Any change to clean import.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `data-import`: charge import prunes stale charges, new `charges-removed`
  warning, statistics include deleted charges, clean-import scenario wording.

## Impact

- `src/lib/import/importers/charges.ts` and its callers in
  `src/lib/import/pipeline/import-hoa-transaction.ts`
- `src/lib/import/types/import-warning.ts` (new kind),
  `src/lib/import/rules/constants.ts` (threshold, batch size)
- `src/components/import/warning-groups.ts` and
  `src/components/import/import-result-card.tsx`
- Tests next to each of the above, plus the handler tests
- `openspec/specs/data-import/spec.md`, `docs/importing-data.md`
- No schema change and no migration
