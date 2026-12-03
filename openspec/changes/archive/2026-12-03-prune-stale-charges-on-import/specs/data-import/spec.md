# Spec Delta

## Purpose

A charge deleted in the legacy program disappears from the application on the next normal import, without a clean import that would also remove everything else.

## ADDED Requirements

### Requirement: Stale Charge Pruning

During a normal (non-clean) import the system SHALL delete the charges of an apartment and billing period that are no longer present in the charge file. Only apartment and period pairs that have at least one valid row in the file SHALL be pruned; charges of other periods and other apartments SHALL be kept. Pruning SHALL run after the file's charges are created and updated, only when that step produced no error, and SHALL NOT run when the file has no valid charge rows. The number of deleted charges SHALL be stored in the charge statistics as `deleted`.

#### Scenario: Charge removed from a period still in the file

- **GIVEN** the database holds lines 1, 2 and 3 for an apartment and period `2026-10`
- **AND** the new `nal_czynsz.txt` has lines 1 and 2 for that apartment and period
- **WHEN** a normal import runs
- **THEN** line 3 is deleted and lines 1 and 2 are kept
- **AND** the charge statistics report `deleted = 1`

#### Scenario: Other periods are untouched

- **GIVEN** the database holds charges for `2025-12` and `2026-10` of an apartment
- **AND** the file contains only rows for `2026-10`
- **WHEN** a normal import runs
- **THEN** the `2025-12` charges are kept

#### Scenario: Other apartments are untouched

- **GIVEN** the database holds charges for apartments A and B in `2026-10`
- **AND** the file contains rows for apartment A only
- **WHEN** a normal import runs
- **THEN** the charges of apartment B are kept

#### Scenario: Unchanged file deletes nothing

- **GIVEN** the database already holds every charge in the file and nothing else for those pairs
- **WHEN** the same file is imported again
- **THEN** no charge is deleted and `deleted = 0`

#### Scenario: Empty charge file deletes nothing

- **GIVEN** a charge file without valid rows, or whose rows all belong to skipped apartments
- **WHEN** a normal import runs
- **THEN** no charge is deleted

#### Scenario: Failed write is not followed by deletions

- **GIVEN** creating or updating charges added an error to the import result
- **WHEN** the import continues
- **THEN** no charge is pruned

#### Scenario: Last line of a pair is not detected

- **GIVEN** the database holds one line for an apartment and period and the file has no row for that pair
- **WHEN** a normal import runs
- **THEN** the charge is kept, and only a clean import removes it

### Requirement: Removed Charge Warnings

The system SHALL add a `charges-removed` warning to the per-HOA import result for every charge deleted by pruning. The warning SHALL carry the apartment's external ID, the period and the line number, and its message SHALL name the charge description and amount. The warnings SHALL NOT abort the import. When one association loses more than 50 charges in one import, the warning group SHALL begin with a notice asking the admin to check that the charge file is complete.

#### Scenario: Each removed charge is reported

- **GIVEN** an import that prunes two charges of one apartment
- **WHEN** the import completes
- **THEN** the result holds two `charges-removed` warnings with the period and line number of each
- **AND** the import succeeds

#### Scenario: No warning when nothing is removed

- **GIVEN** an import that prunes no charge
- **WHEN** the import completes
- **THEN** the result holds no `charges-removed` warning

#### Scenario: Large removal is flagged

- **GIVEN** an import that prunes 51 charges of one association
- **WHEN** the admin views the import result card
- **THEN** the `Usunięte naliczenia` group shows the total and a notice to check that the file is complete

#### Scenario: Deleted count on the result card

- **GIVEN** an import whose charge statistics report `deleted` above zero
- **WHEN** the admin views the import result card
- **THEN** the charge section shows the number as `Usuniętych`

## MODIFIED Requirements

### Requirement: Clean Import Mode

The system SHALL support a clean import mode that deletes existing charges, notifications, and payments for a HOA before inserting new data. A normal import SHALL NOT delete anything before processing, and SHALL delete only the stale charges and notifications described in the pruning requirements.

#### Scenario: Clean import clears existing data

- **GIVEN** an admin who sets `cleanImport: true`
- **WHEN** import runs for a HOA
- **THEN** all existing charges, charge notifications, and payments for apartments in that HOA are deleted before new data is inserted

#### Scenario: Standard (non-clean) import keeps data outside the file

- **GIVEN** an admin who does not set `cleanImport`
- **WHEN** import runs
- **THEN** no deletion occurs before processing
- **AND** existing records are upserted, and only charges and notifications of the pairs in the file that the file no longer contains are removed afterwards

### Requirement: Import Statistics

The system SHALL return statistics for each HOA import showing totals and counts of created, updated, skipped and deleted records.

#### Scenario: Stats per entity type

- **GIVEN** a completed import
- **WHEN** the response is returned
- **THEN** it includes per-HOA statistics for apartments, charges, notifications, and payments (total, created, updated, skipped, deleted)

### Requirement: Import Warning Grouping

Each import warning SHALL carry a kind from a fixed set: `line-total`, `charges-mismatch`, `opening-balance-file`, `opening-balance-calculated`, `charges-removed` or `skipped-records`. The import result card SHALL group the warnings by kind under a heading that shows the kind's title and the number of warnings, with a one-sentence description. Groups SHALL appear in the order charges-mismatch, opening-balance-file, opening-balance-calculated, line-total, charges-removed, skipped-records. Groups without warnings SHALL NOT be shown.

#### Scenario: Warnings grouped by kind

- **GIVEN** an import whose result has a `line-total` warning and a `skipped-records` warning, in that order
- **WHEN** the admin views the import result card
- **THEN** the card shows a heading with the title and count for each kind, the `line-total` group above the `skipped-records` group

#### Scenario: Empty groups hidden

- **GIVEN** an import whose warnings all have the kind `charges-mismatch`
- **WHEN** the admin views the import result card
- **THEN** only the charges-mismatch group is shown

#### Scenario: Order kept within a group

- **GIVEN** two `line-total` warnings for apartments A and B, produced in that order
- **WHEN** the admin views the import result card
- **THEN** the two warnings are listed under the line-total heading in the order A, then B

#### Scenario: Removed charges sit between line totals and skipped records

- **GIVEN** an import whose result has a `skipped-records`, a `charges-removed` and a `line-total` warning
- **WHEN** the admin views the import result card
- **THEN** the groups appear in the order line-total, charges-removed, skipped-records
