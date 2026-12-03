# Proposal

## Why

A normal import now deletes charges that are missing from `nal_czynsz.txt`. When
the file is truncated or exported from the wrong period, it still lists the
apartments and periods it covers, so the missing lines of those pairs are
deleted and the admin learns about it only from the result card, after the data
is gone. The "check that the file is complete" notice is one small line in the
warning group and is easy to miss.

## What Changes

- When pruning would delete at least 10 charges of one association and more
  than 20% of the charges stored for the apartments and periods in the file,
  that association's import is rolled back and nothing is saved for it. The
  result carries how many charges would have been removed and how many the file
  keeps.
- The result card shows a red alert at the top of that association's card that
  states the count and offers a button to import again with that removal
  confirmed. The other associations of the batch import as usual.
- The import request gets `confirmedChargeRemovals`, a map of association ID to
  the number of removals the admin saw. A removal is allowed when its count does
  not exceed the confirmed number.
- The result shows the question once: the alert on the card. The top error
  boxes and the card's validation errors do not repeat it.
- The notice "Uwaga: usunięto wyjątkowo dużo naliczeń" above the removed charge
  warnings is removed; the confirmation replaces it.
- The rollback is logged at warn level and counts no records in the metrics.
- `docs/importing-data.md` describes the confirmation.

## Non-goals

- A separate dry-run step before the import. The transaction already knows the
  exact count, so the import itself reports it.
- Confirmation for small removals (fewer than 10 charges, or 20% or less of the
  charges in scope); they keep the warnings.
- A confirmation for clean imports, which already ask twice.

## Impact

- Behaviour change: an import that used to succeed and delete a large part of
  the charges of one association now stops until confirmed. The fixed limit of
  50 charges is gone, so a big HOA can lose more than 50 charges without a
  question when it is a small share, and a small HOA is asked at 10.
- API: `POST /api/admin/import` accepts `confirmedChargeRemovals`; the result
  item gains `pendingChargeRemoval` (`{ removed, kept }`) and a new error kind
  `charge-removal-unconfirmed`.
- No database change.
