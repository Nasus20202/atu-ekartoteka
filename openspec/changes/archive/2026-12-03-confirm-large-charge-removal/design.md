# Design

## Context

`importHoaInTransaction` prunes inside the association's transaction and
`processBatchImport` turns any throw into a `transaction` error after the
rollback. Pruning already knows the exact number of deleted rows
(`result.charges.deleted`) before the transaction commits.

## Decisions

### Guard inside the transaction

After `importCharges`, the transaction builds a `ChargeRemoval`
(`removed` = `charges.deleted`, `kept` = the file's valid lines, `total -
skipped`) and asks `needsChargeRemovalConfirmation(removal, confirmed)`, where
`confirmed` is `options.confirmedChargeRemovals[hoaId]`. If it says yes, the
transaction throws `ChargeRemovalUnconfirmedError(removal)`. The throw rolls
back the whole association, including the deletions, so the numbers are exact
and nothing is written. No second query or dry run is needed.

### The rule

A removal needs confirmation when `removed >= CHARGE_REMOVAL_MIN_COUNT` (10)
and `removed / (removed + kept) > CHARGE_REMOVAL_MAX_SHARE` (20%), and `removed`
is above the confirmed number. The share is taken over the apartments and
periods the file covers, because pruning touches nothing else, so a file with a
single month that drops the whole month is a 100% removal even in a HOA with
years of history. A fixed count was wrong in both directions: 51 removals can be
all of a small HOA's charges or a rounding error in a large one. The minimum
count keeps a few removals in a tiny HOA from asking. `kept` counts the file's
lines, new ones included, so a file that adds many charges while dropping a few
asks less often; this is accepted to avoid a second query.

The rule is a pure function in `rules/charge-removal.ts`; the error class sits
with the pipeline. The removal log line is at warn level when the rule would
have asked, so a confirmed removal stays visible.

### Reporting

`processBatchImport` catches the error before the generic handler, logs a warn
line with the HOA ID and count, and sets on the result:

- an error `{ kind: 'charge-removal-unconfirmed', message }` (so `success` is
  false and the finding is counted by kind),
- `pendingChargeRemoval: { removed, kept }`.

The batch's file errors only take errors of results that parsed no apartments;
a held back result is excluded explicitly, so the question appears once.

The kind is in `UNSTORED_ERROR_KINDS` so the metrics count no records for the
rolled back association.

### Confirming

`confirmedChargeRemovals` is `Record<string, number>`, association ID to the
number the admin saw. The route accepts only an object of positive integers and
drops anything else. A removal larger than the confirmed number is blocked
again, so a changed file cannot slip through a stale confirmation. The
confirmation is sent only with the request that the button starts; a normal
import always sends none.

### UI

`ImportResultCard` shows `ChargeRemovalAlert` first when
`pendingChargeRemoval` is set: a destructive alert titled "Import wstrzymany:
wspólnota nie została zmieniona", "N z M naliczeń (P%)", the reason, and the
button "Zaimportuj ponownie z usunięciem N naliczeń". The question appears
once: `ImportResults` leaves held back results out of the "Wspólnoty z błędami"
box, and the card lists no validation errors for them (the error stays in the
result for the downloaded error file and the metrics). The alert uses the shared
`Alert` animation; the button disables while the import runs. `useImport` gets
`handleConfirmChargeRemoval(hoaId, count)`, which repeats the import with the
files, `cleanImport` and `skipValidation` already chosen and the single
confirmation. The other associations are imported again unchanged, which is
idempotent. Held back cards are listed first, and with two or more of them one
button confirms all (the same request with every removal in the map); no
selection or per-card state is kept.

### Visual baselines

One new visual test of the blocked card (desktop and mobile) with a fixed
response. Baselines are taken from the CI run, as the local Chromium build
differs.

## Risks

- A removal in a large HOA that is a small share (for example 100 of 10 000)
  goes through with warnings only; that is intended.
- The 10 and 20% limits are constants; tune them in `rules/constants.ts`.
- Re-importing the other associations repeats their work; accepted for
  simplicity and safe because the import is idempotent.
