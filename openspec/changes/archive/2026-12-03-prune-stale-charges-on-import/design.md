# Design

## Context

`importCharges` (`src/lib/import/importers/charges.ts`) reads existing charges
with one `findMany` over the cross product of the file's apartments, periods and
line numbers, then creates or updates. `importNotifications` already deletes
stale rows. `importHoaInTransaction` runs apartments, then charges, then
notifications, then payments and the balance-drift check, all in one
transaction per association, so the drift check already sees the charges as
they are after the import.

The parser makes line numbers unique per apartment and period by adding
`1_000_000 * n` to repeated ones, in file order. A stale row is therefore
identified by `(apartmentId, period, externalLineNo)` not being in the file.

## Decisions

### Scope: apartment and period pairs present in the file

For every `(apartmentId, period)` pair that has at least one valid row in the
file, charges of that pair whose `externalLineNo` is not among the file's
lines for the pair are stale. Nothing outside those pairs is read or deleted,
so history older than the file survives and a partial export cannot wipe
apartments it omits.

Known limit: if the only line of a pair was removed in BazaN, the pair is absent
from the file and the row stays. That needs a clean import, and the docs say so.

### Prisma only, no row filtering in JavaScript

The stale rows are found with one query per batch of pairs:

```ts
tx.charge.findMany({
  where: {
    OR: pairs.map(({ apartmentId, period, lines }) => ({
      apartmentId,
      period,
      externalLineNo: { notIn: lines },
    })),
  },
  select: { id, apartmentId, period, externalLineNo, description, totalAmount },
});
```

Pairs are built from the parsed file (not from database rows) and sent in
batches of `IMPORT_PRUNE_PAIR_BATCH_SIZE` (new constant, 200) so the `OR` stays
bounded. The rows are then deleted with `deleteMany({ where: { id: { in } } })`.
Reading before deleting is what lets the import name each removed charge; one
warning per removed row avoids grouping database rows in JavaScript.

### When pruning runs

- After the create and update steps, so rows just written are never candidates.
- Only if those steps added no error to `errors`. A failed write must not be
  followed by deletions based on a half-applied file.
- Not when `validEntries` is empty (the existing early return), so an empty or
  fully skipped file deletes nothing.
- Not in clean import mode: everything was already deleted, so the query would
  find nothing. No branch is needed.

### Reporting

- `stats.deleted` of the charge `EntityStats` holds the number of removed rows.
- New `ImportWarningKind` `charges-removed`, one warning per removed charge with
  `apartmentExternalId`, `period`, `lineNo` and a Polish message:
  `Usunięto naliczenie „<description>” (kwota <amount>): brak w nal_czynsz.txt`.
  The card already prefixes `Lokal ..., okres ..., linia ...` and the `.txt` export
  carries the apartment and period, so the message does not repeat them.
- `importCharges` gets a `warnings: ImportWarning[]` parameter; the transaction
  passes `result.warnings`. The import still succeeds.
- `WARNING_GROUPS['charges-removed']`: title `Usunięte naliczenia`, shown after
  `line-total` and before `skipped-records`. A summary line gives the total and
  the number of apartments; above `CHARGE_PRUNE_WARNING_THRESHOLD` (new
  constant, 50 removed charges in one association) it is prefixed with
  `Uwaga: usunięto wyjątkowo dużo naliczeń. Sprawdź, czy nal_czynsz.txt jest kompletny.`
- The charge section of the result card shows an extra `Usuniętych` count when
  it is above zero; `Pominiętych` stays.
- The count is a warning, not an error, so it never blocks the import. The
  protection against a truncated export is the pair scope plus this message.

### Interaction with validation

`validateBalanceDrift` and `validateCrossYearBalances` run after `importCharges`
inside the same transaction, so they use the pruned charges. The standalone
database validation reads the database and needs no change. The per-line
`line-total` and cross-file checks read the parsed files and are unaffected.

## Logs

Both pipelines log through `createLogger`, with account IDs, counts and kinds
only (`local/no-personal-data-in-logs`). Settlement file names and findings can
name owners, so, as the route already does, they are never logged.

- `import:handler` (text files): per HOA, an info line when it starts with the
  number of files of each kind and the two options, an info line with the parsed
  row counts, a warning when validation blocks the HOA (error kinds and
  counts), an info line with the removed charge count (a warning above
  `CHARGE_PRUNE_WARNING_THRESHOLD`), and the completion line extended with the
  warning count and duration. A HOA without files logs a warning.
- `settlements:import` and `settlements:clean-import`: an info line when a run
  starts (file count, options), one per saved file (document type and the
  created, updated and unchanged counts), a warning per rejected file (error
  kinds and count), and the clean import outcome (removed counts or the abort).
- The metrics need no change: `recordsOf` already counts `deleted` charges in
  `ekartoteka.import.records`, and the new warning kind is counted by
  `ekartoteka.import.findings`.

## Visual baselines

The new result content is covered by one extra visual test with a fixed import
response, desktop and mobile, next to the existing `import summary` test. The
`Usuniętych` cell and the warning group appear only when charges were removed,
so the existing baselines stay as they are; running them proves it. Baselines
are generated on Linux with `pnpm test:e2e:visual:update` and reviewed image by
image.

## API and data shapes

No API route changes. `HOAImportResult.charges.deleted` was already part of
`EntityStats`; the response now fills it for charges. `ImportWarning` gains no
field: `period`, `lineNo` and `apartmentExternalId` already exist. The only type
change is the new union member. No migration.

## Risks

- A truncated `nal_czynsz.txt` that still lists an apartment and period removes
  that pair's missing lines. Mitigated by the per-line warnings and the large
  deletion notice; the transaction is per association, and re-importing the full
  file restores the charges.
- Re-ordered duplicate rows could shift synthetic line numbers and cause a
  delete plus create of the same charge. The result is the same data; it only
  shows as a removal warning. Acceptable and rare.
