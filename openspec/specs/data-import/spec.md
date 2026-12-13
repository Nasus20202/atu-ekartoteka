# Capability: Data Import

## Purpose

Allows admins to import apartment, charge, payment, and charge notification data from legacy HOA system files (`.txt` / `.wmb` format), supporting batch processing across multiple HOAs in a single operation.

## Requirements

### Requirement: Batch File Import

The system SHALL allow admins to upload a collection of legacy files and process them as a batch, grouping files by HOA. A `.wmb` file SHALL be recognised as described in the WMB Files Per Data Type requirement.

#### Scenario: Successful batch import

- **GIVEN** an authenticated admin
- **WHEN** they upload a set of files covering one or more HOAs
- **THEN** files are grouped by HOA identifier, each HOA is processed independently, and a summary of created/updated/errored records is returned for each HOA

#### Scenario: Suffixed TXT file names

- **GIVEN** an HOA folder containing `wplaty_2026.txt` and `nal_czynsztest.txt`
- **WHEN** the admin imports the folder
- **THEN** the files are imported as payments and charges respectively

#### Scenario: Several files of the same kind are merged

- **GIVEN** an HOA folder containing `wplaty1.txt` with payments for 2025 and `wplaty2.txt` with payments for 2026
- **WHEN** the admin imports the folder
- **THEN** payments from both files are validated and imported together

#### Scenario: Record repeated across files

- **GIVEN** an HOA folder where `wplaty1.txt` and `wplaty2.txt` both contain the 2025 payment row of owner `W001`, apartment `A1`
- **WHEN** the admin imports the folder, with or without skipping validation
- **THEN** the HOA import stops before any data is written and reports `Zduplikowane rekordy w plikach wplaty1.txt i wplaty2.txt (1): W001#A1|2025`

#### Scenario: Multipart and JSON (base64) upload formats

- **GIVEN** an admin uploading files
- **WHEN** files are submitted as `multipart/form-data`
- **THEN** files are read directly from form data
- **WHEN** files are submitted as `application/json` with base64 gzip-compressed content
- **THEN** files are decompressed and processed identically to the multipart path

#### Scenario: Admin-only access

- **GIVEN** a non-admin user
- **WHEN** they attempt to call the import endpoint
- **THEN** the request is rejected with 401

#### Scenario: No files provided

- **GIVEN** an admin submitting an import request
- **WHEN** the request contains no files
- **THEN** the request is rejected with an appropriate error

### Requirement: Apartment Import

The system SHALL parse apartment records from a LOK-format file and upsert them into the database.

#### Scenario: Create new apartment

- **GIVEN** an apartment in the import file that does not exist in the database
- **WHEN** import runs
- **THEN** the apartment is created with all fields (owner, address, building, number, postal code, city, share numerator/denominator, external IDs)

#### Scenario: Update existing apartment

- **GIVEN** an apartment already in the database (matched by `externalOwnerId` + `externalApartmentId`)
- **WHEN** import runs with updated data
- **THEN** the apartment's fields are updated to match the file

#### Scenario: Mark inactive apartments

- **GIVEN** apartments previously imported for a HOA that are absent from the current file
- **WHEN** import runs
- **THEN** those apartments are marked as `isActive: false`

#### Scenario: Respect existing owner assignment

- **GIVEN** an apartment already assigned to a tenant user
- **WHEN** import runs
- **THEN** the `userId` assignment is preserved (not overwritten by import)

---

### Requirement: Charge Import

The system SHALL parse charge records from a NAL-CZYNSZ format file and upsert them per apartment and billing period. When duplicate rows with the same `apartmentId + period + externalLineNo` are encountered, the system SHALL assign a synthetic line number instead of overwriting.

#### Scenario: Import new charges

- **GIVEN** charge entries in the import file for an apartment and period
- **WHEN** import runs
- **THEN** charge records are created with description, quantity, unit, unit price, total amount, and billing period

#### Scenario: Upsert on re-import

- **GIVEN** charges already existing for an apartment and billing period
- **WHEN** the same file is imported again (non-clean mode)
- **THEN** existing records are updated rather than duplicated (matched by `apartmentId` + `period` + `externalLineNo`)

#### Scenario: Duplicate rows within a single file get synthetic line numbers

- **GIVEN** a `nal_czynsz.txt` with two rows sharing the same `apartmentId`, `period`, and `externalLineNo`
- **WHEN** the charge parser processes the second occurrence
- **THEN** the second row is stored with `externalLineNo = originalLineNo + 1000000` to make it unique
- **AND** the parser logs an info-level message documenting the synthetic line number for auditability (server log, not user-visible warning)

#### Scenario: No duplicates - no modification

- **GIVEN** a `nal_czynsz.txt` with all unique `apartmentId + period + externalLineNo` combinations
- **WHEN** the charge parser processes the file
- **THEN** all rows are stored with their original line numbers unchanged

---

### Requirement: Stale Charge Pruning

During a normal (non-clean) import the system SHALL delete the charges of an apartment and billing period that are no longer present in the charge file. Only apartment and period pairs that have at least one valid row in the file SHALL be pruned; charges of other periods and other apartments SHALL be kept. Pruning SHALL run after the file's charges are created and updated, inside the HOA's transaction, and SHALL NOT run when the file has no valid charge rows. The number of deleted charges SHALL be stored in the charge statistics as `deleted`.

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

#### Scenario: Failed write rolls back the HOA without pruning

- **GIVEN** creating or updating charges fails with a database error
- **WHEN** the import runs
- **THEN** no charge is pruned
- **AND** nothing is committed for that HOA

#### Scenario: Last line of a pair is not detected

- **GIVEN** the database holds one line for an apartment and period and the file has no row for that pair
- **WHEN** a normal import runs
- **THEN** the charge is kept, and only a clean import removes it

### Requirement: Removed Charge Warnings

The system SHALL add a `charges-removed` warning to the per-HOA import result for every charge deleted by pruning. The warning SHALL carry the apartment's external ID, the period and the line number, and its message SHALL name the charge description and amount. The warnings SHALL NOT abort the import.

#### Scenario: Each removed charge is reported

- **GIVEN** an import that prunes two charges of one apartment
- **WHEN** the import completes
- **THEN** the result holds two `charges-removed` warnings with the period and line number of each
- **AND** the import succeeds

#### Scenario: No warning when nothing is removed

- **GIVEN** an import that prunes no charge
- **WHEN** the import completes
- **THEN** the result holds no `charges-removed` warning

#### Scenario: Group summary

- **GIVEN** an import that prunes charges of two apartments
- **WHEN** the admin views the import result card
- **THEN** the `Usunięte naliczenia` group shows the total and the number of apartments

#### Scenario: Deleted count on the result card

- **GIVEN** an import whose charge statistics report `deleted` above zero
- **WHEN** the admin views the import result card
- **THEN** the charge section shows the number as `Usuniętych`

### Requirement: Large Charge Removal Confirmation

When pruning would delete at least 10 charges of one association in one import and more than 20% of the charges stored for the apartments and periods in the file (the deleted charges plus the file's own lines), the system SHALL roll back that association's transaction, save nothing for it and report how many charges would have been removed and how many the file keeps. The association's result SHALL carry an error of kind `charge-removal-unconfirmed` and `pendingChargeRemoval` set to `{ removed, kept }`. The import request MAY carry `confirmedChargeRemovals`, a map of association ID to the number of removals the admin has seen; a removal SHALL go ahead when its count does not exceed the confirmed number for the association. Other associations of the same batch SHALL import as usual. A removal of fewer than 10 charges, or of 20% or less of the charges in scope, SHALL NOT need confirmation. A held back association SHALL NOT be listed among the batch's file errors. The route SHALL ignore a `confirmedChargeRemovals` that is not an object of positive integers.

#### Scenario: Large removal is held back

- **GIVEN** the database holds 60 charges of an apartment and period and the file has 5 of them
- **WHEN** a normal import runs without a confirmation
- **THEN** no charge is deleted or changed for that association
- **AND** its result has `pendingChargeRemoval = { removed: 55, kept: 5 }` and an error of kind `charge-removal-unconfirmed`
- **AND** the batch is not successful

#### Scenario: Confirmed removal goes ahead

- **GIVEN** the same data and `confirmedChargeRemovals` of `{ "<association>": 55 }`
- **WHEN** the import runs
- **THEN** the 55 charges are deleted and reported as warnings
- **AND** the import succeeds

#### Scenario: Stale confirmation is not enough

- **GIVEN** a confirmation for 55 removals and a file that now removes 70
- **WHEN** the import runs
- **THEN** the association is held back again with `removed` 70 in `pendingChargeRemoval`

#### Scenario: Small removal needs no confirmation

- **GIVEN** an import that removes 9 charges, all the charges in scope, or one that removes 100 of 10 000
- **WHEN** the import runs
- **THEN** the charges are deleted and reported as warnings

#### Scenario: Removal at the limits

- **GIVEN** an import that removes exactly 10 charges of 50 in scope (20%)
- **WHEN** the import runs
- **THEN** the charges are deleted and reported as warnings
- **AND** removing 11 of 50 (22%) is held back, as is removing 10 of 49

#### Scenario: Other associations are unaffected

- **GIVEN** a batch of two associations, one with a large removal
- **WHEN** the import runs
- **THEN** the other association is imported and the held back one is not

#### Scenario: Invalid confirmation is ignored

- **GIVEN** a request whose `confirmedChargeRemovals` is a string, an array or holds a negative or fractional number
- **WHEN** the route reads it
- **THEN** no confirmation applies

### Requirement: Charge Removal Alert

When an association's result has `pendingChargeRemoval`, the import result card SHALL show a destructive alert at the top of that association's card stating how many charges would go, out of how many, with the percentage, and that the association was not changed, and a button that imports again with that removal confirmed. The result SHALL NOT repeat this error in the top error boxes or in the card's validation errors, and the card SHALL NOT show import counts. The button SHALL be disabled while an import runs. Held back associations SHALL be listed before the others, and when two or more are held back the result SHALL offer one button that imports again with all their removals confirmed.

#### Scenario: Alert and button

- **GIVEN** an import result with `pendingChargeRemoval = { removed: 55, kept: 4 }` for an association
- **WHEN** the admin views the result card
- **THEN** the card shows the alert with `55 z 59 naliczeń (93%)` and the button `Zaimportuj ponownie z usunięciem 55 naliczeń`
- **AND** no `Wspólnoty z błędami` or `Błędy plików` box is shown for it

#### Scenario: Several held back associations

- **GIVEN** a result in which three associations are held back
- **WHEN** the admin views the result
- **THEN** their cards come first and a button `Zaimportuj ponownie ze wszystkimi usunięciami (3)` is shown
- **AND** pressing it imports again with `confirmedChargeRemovals` for all three

#### Scenario: Confirming repeats the import

- **GIVEN** the alert is shown
- **WHEN** the admin presses the button
- **THEN** the import runs again with the same files and options and `confirmedChargeRemovals` for that association

### Requirement: Payment Import

The system SHALL parse payment records from a WPLATY format file and upsert them per apartment and year.

#### Scenario: Import new payments

- **GIVEN** payment entries in the import file
- **WHEN** import runs
- **THEN** payment records are created with opening/closing balances and monthly payment and charge columns for all 12 months

#### Scenario: Upsert on re-import

- **GIVEN** a payment record already existing for an apartment and year
- **WHEN** the same file is imported again
- **THEN** the record is updated rather than duplicated

#### Scenario: Parse charges from payment files

- **GIVEN** a payment file that also contains charge data
- **WHEN** import runs
- **THEN** monthly charge columns are populated alongside monthly payment columns

---

### Requirement: Charge Notification Import

The system SHALL parse charge notification entries from a POW-CZYNSZ format file and upsert them per apartment.

#### Scenario: Import notifications

- **GIVEN** notification entries in the import file
- **WHEN** import runs
- **THEN** `ChargeNotification` records are created with description, quantity, unit, unit price, and total amount

---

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

### Requirement: Transactional Consistency

The system SHALL process all database operations for a single HOA within a single database transaction. A failed write (create, update or delete) SHALL NOT be caught and skipped by the importers; it SHALL abort the transaction so the HOA is imported completely or not at all.

#### Scenario: Rollback on failure

- **GIVEN** an import that encounters a critical error mid-processing for a HOA
- **WHEN** the transaction fails
- **THEN** no partial data for that HOA is committed and the error is included in the import result

#### Scenario: Failed write is not skipped

- **GIVEN** creating or updating one apartment, charge, notification or payment fails with a database error
- **WHEN** the import runs
- **THEN** the remaining rows of that HOA are not written and the transaction is rolled back
- **AND** the result holds a `transaction` error for that HOA

#### Scenario: Parallel HOA processing

- **GIVEN** files for multiple HOAs in a single import request
- **WHEN** import runs
- **THEN** all HOAs are processed in parallel, and failures in one HOA do not affect others

---

### Requirement: Import Statistics

The system SHALL return statistics for each HOA import showing totals and counts of created, updated, skipped and deleted records.

#### Scenario: Stats per entity type

- **GIVEN** a completed import
- **WHEN** the response is returned
- **THEN** it includes per-HOA statistics for apartments, charges, notifications, and payments (total, created, updated, skipped, deleted)

### Requirement: WMB Files Per Data Type

The system SHALL track each `.wmb` file by its associated data type and store the data-as-of date per type on the HOA record. A `.wmb` file SHALL be routed to a data type by the same name prefix as the `.txt` files (`lok` for apartments, `nal_czynsz` and `nalicz` for charges, `pow_czynsz` for notifications), ignoring letter case, so suffixed names such as `lok2026.wmb` are accepted.

#### Scenario: WMB files routed by filename

- **GIVEN** an import containing `lokal_ost_wys.wmb`, `nalicz_ost_wys.wmb`, and `pow_czynsz_ost_wys.wmb`
- **WHEN** files are grouped by HOA
- **THEN** each file is associated with its data type (apartments, charges, notifications respectively)

#### Scenario: Suffixed WMB files routed by prefix

- **GIVEN** an HOA folder containing `lok2026.wmb` and `nal_czynsz_2026.wmb`
- **WHEN** files are grouped by HOA
- **THEN** `lok2026.wmb` is associated with apartments and `nal_czynsz_2026.wmb` with charges

#### Scenario: WMB file without a data type ignored

- **GIVEN** an HOA folder containing `wplaty.wmb`
- **WHEN** files are grouped by HOA
- **THEN** the file is accepted without an error and does not change any data date

#### Scenario: Data date stored per type on HOA

- **GIVEN** a WMB file containing a `YYYYMMDD` date on its first line
- **AND** the `.txt` files of the same data type are part of the import
- **WHEN** import completes for that HOA
- **THEN** the corresponding `DateTime` field (`apartmentsDataDate`, `chargesDataDate`, or `notificationsDataDate`) is updated on the HOA record

#### Scenario: WMB date ignored without its data type

- **GIVEN** an HOA folder containing `wplaty.txt` and `lokal_ost_wys.wmb`, but no `lok*.txt` file
- **WHEN** import completes for that HOA
- **THEN** `apartmentsDataDate` on the HOA record is not changed

#### Scenario: Newest WMB date wins

- **GIVEN** an HOA folder containing `lok2025.wmb` dated `20250101` and `lok2026.wmb` dated `20260301`, with `lok2025.txt` and `lok2026.txt`
- **WHEN** import completes for that HOA
- **THEN** `apartmentsDataDate` is set to 2026-03-01

#### Scenario: Missing or unparseable WMB date stored as null

- **GIVEN** a WMB file with missing or malformed date content
- **WHEN** import runs
- **THEN** the corresponding date field on the HOA remains `null` and the import does not fail

#### Scenario: Data dates shown in import result UI

- **GIVEN** a completed HOA import where WMB dates were parsed
- **WHEN** the admin views the import result card for that HOA
- **THEN** each entity type (apartments, charges, notifications) shows its data-as-of date

### Requirement: HOA Header and Footer Saved on Notification Import

The system SHALL parse the header and footer from `pow_czynsz.txt` and persist them to the HOA record during notification import, overwriting previous values.

#### Scenario: Header and footer saved on first import

- **GIVEN** a `pow_czynsz.txt` file with text before the first `#` separator (header) and between the first and second `#` separator (footer)
- **WHEN** notification import completes
- **THEN** the HOA record's `header` and `footer` fields are set to the parsed values

#### Scenario: Header and footer updated on reimport

- **GIVEN** a HOA with existing `header` and `footer` values
- **WHEN** a new `pow_czynsz.txt` is imported with different content
- **THEN** the HOA's `header` and `footer` are overwritten with the new values

#### Scenario: Empty header or footer stored as null

- **GIVEN** a `pow_czynsz.txt` with no text before the first `#` separator
- **WHEN** notification import completes
- **THEN** the HOA `header` field is set to `null`

---

### Requirement: Charge Notification Parser Precision

The system SHALL parse all numeric fields in `pow_czynsz.txt` using the correct decimal separator, preserving full float precision.

#### Scenario: Quantity parsed as float

- **GIVEN** a notification line with `quantity` value in Polish locale format (e.g. `45,89`)
- **WHEN** the file is parsed
- **THEN** the `quantity` field is stored as `45.89`, not `45`

#### Scenario: Unit price parsed as float

- **GIVEN** a notification line with `unitPrice` in Polish locale format (e.g. `1,2300`)
- **WHEN** the file is parsed
- **THEN** the `unitPrice` field is stored as `1.23`, not `1`

#### Scenario: Existing records corrected on reimport

- **GIVEN** a `ChargeNotification` record with truncated integer values from a previous import
- **WHEN** the same HOA's `pow_czynsz.txt` is reimported
- **THEN** `hasNotificationChanged` detects the difference and the record is updated with correct float values

---

### Requirement: Decimal Precision for Imported Money Values

The system SHALL store all monetary values from imported files (`nal_czynsz.txt`, `wplaty.txt`) as `Decimal(14, 4)` and SHALL persist the file-provided value verbatim without recomputation. Values with more than 4 decimal digits SHALL be stored rounded to 4 decimal digits (half away from zero), and change detection SHALL compare values at that stored precision.

#### Scenario: File totalAmount stored verbatim

- **GIVEN** a `nal_czynsz.txt` entry with `quantity = 1.42`, `unitPrice = 100.0725`, and file `totalAmount = 142.10`
- **WHEN** import runs
- **THEN** the `Charge.totalAmount` column stores `142.1000` and not the recomputed `142.10295`

#### Scenario: Sub-grosz precision preserved end-to-end

- **GIVEN** any monetary value in a source file with up to 4 decimal digits (for example `1,2345`)
- **WHEN** the value is parsed, persisted, and read back via the pgx store
- **THEN** the round-tripped value has the same 4-decimal-digit representation, with no float-induced drift

#### Scenario: Diff comparison uses Decimal equality

- **GIVEN** a previously imported `Charge` row and a re-imported file row with identical decimal values
- **WHEN** the importer compares them to decide between create, update, or skip
- **THEN** equality is determined via `decimal.Decimal.Equal()` and an unchanged row is correctly classified as `unchanged` rather than `updated`

#### Scenario: Rounding-only difference is not an update

- **GIVEN** a `nal_czynsz.txt` row with `quantity = -132,580542` previously imported and stored as `-132.5805`
- **WHEN** the same file is imported again
- **THEN** the charge is classified as unchanged, is not written, and is not counted in `updated`

#### Scenario: Real change below file precision but above stored precision

- **GIVEN** a stored charge with `quantity = 10.1234`
- **WHEN** a file row for the same charge has `quantity = 10,123600`
- **THEN** the charge is classified as updated and stored as `10.1236`

#### Scenario: Same rule for notifications and payments

- **GIVEN** a `pow_czynsz.txt` or `wplaty.txt` row whose decimal values differ from stored values only beyond 4 decimal digits
- **WHEN** the file is re-imported
- **THEN** the notification or payment is classified as unchanged and not counted in `updated`

#### Scenario: Re-importing identical files reports no updates

- **GIVEN** an HOA whose files were just imported
- **WHEN** exactly the same files are imported again (non-clean mode)
- **THEN** the created and updated counts for apartments, charges, notifications, and payments are all 0

---

### Requirement: Skipped Record Warnings

The system SHALL add a warning to the per-HOA import result for each owner+apartment whose charge, notification or payment rows were skipped because no imported apartment matches them. The warning SHALL name the owner and apartment, give the number of skipped rows of each kind, and state the reason: the ID is not an owner ID, or the owner is in neither `lok.txt` nor the database. Skipped-record warnings SHALL NOT abort the import.

#### Scenario: Non-owner records are reported

- **GIVEN** `lok.txt` lists an entry whose ID does not start with `W` (e.g. a lease `N00001`), and charge and payment files contain rows for it
- **WHEN** the import completes
- **THEN** the result contains one warning for that owner+apartment with the counts of skipped charges and payments
- **AND** the warning says the ID is not an owner ID
- **AND** the import succeeds

#### Scenario: Records of an unknown owner are reported

- **GIVEN** a `wplaty.txt` row for an owner who is not in `lok.txt` and has no apartment in the database (e.g. a former owner on a first import)
- **WHEN** the import completes
- **THEN** the result contains one warning for that owner+apartment saying the owner is in neither `lok.txt` nor the database

#### Scenario: No warning when nothing is skipped

- **GIVEN** every charge, notification and payment row matches an imported apartment
- **WHEN** the import completes
- **THEN** no skipped-record warning is added

---

### Requirement: Import Error Export

The system SHALL provide a mechanism to download validation errors and warnings after a failed import, both per-HOA and combined.

#### Scenario: Per-HOA error download

- **GIVEN** an import where one or more HOAs have validation errors
- **WHEN** the admin views the import result and clicks "Pobierz błędy" on a specific HOA card
- **THEN** a `.txt` file is downloaded containing all errors and warnings for that HOA, each on a separate line with apartment identifier, period, and error description
- **AND** each HOA section is labelled `=== Wspólnota: {id} ===` (Polish terminology)

#### Scenario: Combined error download

- **GIVEN** an import with errors across multiple HOAs
- **WHEN** the admin clicks "Pobierz wszystkie błędy"
- **THEN** a single `.txt` file is downloaded containing errors and warnings from all HOAs, grouped by HOA identifier
- **AND** the summary line uses Polish (e.g. `Łącznie: 2 wspólnoty, 3 błędy, 1 ostrzeżenie`)

#### Scenario: Download only when errors exist

- **GIVEN** a successful import with no errors or warnings
- **WHEN** the admin views the result
- **THEN** no download buttons for errors are rendered

---

### Requirement: On-Demand Database Validation

The system SHALL let an administrator run, from the import page, the import validation checks (line totals, payment balance identity, calculated versus imported monthly charges, year-to-year balance drift) against the data already stored in the database, without importing files and without modifying data. Validation SHALL process HOAs with the same bounded concurrency as the import.

#### Scenario: Validation of stored data

- **GIVEN** an admin on the import page
- **WHEN** they trigger database validation
- **THEN** the checks run for every HOA, and the result banner, the year balance table and a per-HOA result with warnings and errors are displayed in that order

#### Scenario: Clean database

- **GIVEN** stored data with no inconsistencies
- **WHEN** validation runs
- **THEN** the success banner, the year balance table and a message that no warnings or errors were found are shown

#### Scenario: Bounded concurrency

- **WHEN** validation runs for several HOAs
- **THEN** no more than the import's HOA concurrency limit are validated at the same time, and the results are returned in HOA order

#### Scenario: Full validation skipped

- **GIVEN** an admin who checks "Pomiń pełną walidację" on the import page
- **WHEN** they trigger database validation
- **THEN** only the year balances are loaded, the year balance table is shown with the mismatch markers, and the banner states that the full validation was skipped and the number of balance mismatches

#### Scenario: Data not modified

- **WHEN** validation runs
- **THEN** no record is created, changed or deleted

#### Scenario: Admin only

- **WHEN** a non-admin calls the validation endpoint
- **THEN** the request is rejected as unauthorized

### Requirement: Database Statistics

The import page SHALL show the database statistics as a summary with one row per data type, in the columns `Dane`, `Liczba`, `Zakres` and `Ostatnia zmiana`. Counts SHALL be formatted with Polish digit grouping. The rows are the HOAs, the apartments (with the number of active apartments under the count), the users, the charges, the notifications, the payments, the utility settlements, the meter readings and the annual cost settlements. The range SHALL run from the oldest to the newest period or date of the records: charge periods are shown as months (`MM.YYYY`), payments, utility settlements, meter readings and annual cost settlements as days (`DD.MM.YYYY`). The last change SHALL be the newest `updatedAt` shown as a date. A data type without such a field SHALL show a dash. The statistics SHALL be computed with database aggregates and counts. The summary SHALL be returned by `GET /api/admin/stats` without any query parameter.

The charge figures SHALL be read with one count and three indexed lookups: the first and the last charge period, each selecting only the period, and the newest `updatedAt`, selecting only that field. The charge table SHALL NOT be aggregated as a whole. The charge figures SHALL be the same as an aggregate would give, with null where there are no charges. At most ten database queries SHALL run at once, the size of the connection pool: the nine other summary queries run together and the four charge queries after them.

Below the summary, a section `Według wspólnot` SHALL show, closed by default, one row per association ordered by name, with its counts of apartments, charges, notifications, payments, utility settlements and annual cost settlements, the first day of its newest charge period, and its apartments, charges and notifications data dates, each labelled and shown as a dash when unknown, or as one line `Dane na dzień` when the three are the same. The column headers SHALL be short, with the full name of an abbreviated column available as its title. The data-as-of dates SHALL be shown as a muted block under the association name.

The per-association totals are not part of the summary request. They SHALL be requested with `GET /api/admin/stats?associations=true` the first time the section is opened. Closing the section and opening it again SHALL NOT send a new request. Only the exact value `true` includes them: any other value, or a missing parameter, returns the summary alone. While they load, the section SHALL show its own skeleton. If the first load fails, the section SHALL show the message `Nie udało się pobrać statystyk wspólnot`. If a later refresh fails, the rows already shown SHALL stay. In both cases, and while the associations load, the summary already shown SHALL stay on screen.

The per-association totals SHALL be computed with a fixed number of database queries, whatever the number of associations. The database groups the records per apartment, and the application combines the groups into one row per association, because SQL cannot group by a field of a related record in one query. Each apartment's counts are attributed to its association through the apartment list. The summary queries and the per-association queries SHALL run one group after the other, so they do not compete for the database connection pool.

Only one layout SHALL be rendered at a time, chosen by the viewport and animated when it changes. The summary SHALL be a table from `sm` (640 px) and a stacked card per data type below it. The association table SHALL be shown from `lg` (1024 px), where all its columns fit without horizontal scrolling inside the 4xl page, and a stacked card per association below it. No table SHALL scroll horizontally on any viewport, and the page body SHALL NOT scroll horizontally.

After an import the summary SHALL be read again. The per-association totals SHALL be read again only if they have been requested, so that an import does not load a section that the admin has not opened.

#### Scenario: Summary rows

- **GIVEN** stored charges for the periods January 2025 to December 2025
- **WHEN** the import page is shown
- **THEN** the charges row shows the count and the range `01.2025 – 12.2025`, and the apartments row shows the count with `aktywne: N` under it

#### Scenario: Data type without a period or change date

- **GIVEN** no notifications, or meter readings without a change date
- **WHEN** the import page is shown
- **THEN** the range and last change cells of those rows show a dash

#### Scenario: Summary request on load

- **GIVEN** an admin on the import page
- **WHEN** the page loads
- **THEN** one request, `GET /api/admin/stats` without a query parameter, is made, and no per-association request is made

#### Scenario: Association section closed by default

- **GIVEN** an admin on the import page
- **WHEN** the page loads
- **THEN** the `Według wspólnot` section is closed and its rows are not requested

#### Scenario: Association section opened

- **GIVEN** an admin on the import page with the section closed
- **WHEN** the admin opens the `Według wspólnot` section
- **THEN** a skeleton is shown, one request `GET /api/admin/stats?associations=true` is made, and the table fades in when the rows arrive

#### Scenario: Association section opened again

- **GIVEN** the associations were loaded and the section was then closed
- **WHEN** the admin opens the section again
- **THEN** the rows are shown without a new request

#### Scenario: Association request fails

- **GIVEN** an admin who opens the `Według wspólnot` section
- **WHEN** the associations request fails
- **THEN** the section shows the message `Nie udało się pobrać statystyk wspólnot` and the summary stays on screen

#### Scenario: Other parameter values

- **WHEN** `GET /api/admin/stats` is requested with `associations=1`, `associations=false` or any value other than `true`
- **THEN** the response contains the summary without the per-association totals

#### Scenario: Association data dates

- **GIVEN** an association whose charges data date is unknown
- **WHEN** its row is shown
- **THEN** the apartments and notifications data dates are labelled with their dates and the charges data date shows a dash

#### Scenario: Association data dates shared

- **GIVEN** an association whose apartments, charges and notifications data dates are all the same day, or all unknown
- **WHEN** its row is shown
- **THEN** a single line `Dane na dzień` shows that day, or a dash when all three are unknown

#### Scenario: Statistics failure

- **WHEN** the summary cannot be loaded
- **THEN** the card shows the message `Nie udało się pobrać statystyk` and no association section

#### Scenario: Refresh after an import without associations opened

- **GIVEN** an admin on the import page who has not opened the `Według wspólnot` section
- **WHEN** an import finishes
- **THEN** only the summary is read again

#### Scenario: Refresh after an import with associations opened

- **GIVEN** an admin who has opened the `Według wspólnot` section
- **WHEN** an import finishes
- **THEN** the summary and the per-association totals are read again, one request each

#### Scenario: Charge figures from indexed lookups

- **WHEN** the summary is computed
- **THEN** the charge count comes from one count and the charge range and newest change from three indexed lookups, and no more than ten queries run at once

#### Scenario: Fixed number of queries

- **WHEN** the per-association totals are computed for several associations
- **THEN** the number of database queries is the same as for one association, and the summary queries and the per-association queries run one group after the other

#### Scenario: Summary on a phone

- **GIVEN** a viewport narrower than 640 px
- **WHEN** the summary is shown
- **THEN** each data type is a stacked card with its count, range and last change, and no table is rendered

#### Scenario: Associations on a tablet or phone

- **GIVEN** a viewport narrower than 1024 px
- **WHEN** the per-association statistics are shown
- **THEN** each association is a stacked card with all its counts, its newest charge period and its data dates

#### Scenario: Associations on a wide screen

- **GIVEN** a viewport of 1024 px or wider
- **WHEN** the per-association statistics are shown
- **THEN** the table shows every column without horizontal scrolling and the data dates are shown under the association name

#### Scenario: Counts with Polish grouping

- **GIVEN** a data type with 12345 records
- **WHEN** the count is shown
- **THEN** it reads `12 345` with a non-breaking space, and a four-digit count has no separator (`1234`)

#### Scenario: Admin only

- **WHEN** a non-admin requests `GET /api/admin/stats`, with or without the associations parameter
- **THEN** the request is rejected as unauthorized or forbidden

### Requirement: Naliczenia Import Validation Severity

The system SHALL validate each entry in `nal_czynsz.txt` before committing to the database. The Wplaty closing-balance check SHALL abort the HOA import on failure. The line-total identity check (`totalAmount ~ quantity x unitPrice`) SHALL be reported as a warning only and SHALL NOT abort the import.

#### Scenario: Line total mismatch reported as warning, import continues

- **GIVEN** a `nal_czynsz.txt` entry where `totalAmount` does not equal `quantity x unitPrice` within +/-0.01
- **WHEN** import validation runs
- **THEN** a warning is recorded in the per-HOA result identifying the offending line and the difference
- **AND** the import continues using the file-provided `totalAmount` as the persisted value
- **AND** no error is recorded for that case

#### Scenario: Valid line totals produce no warning

- **GIVEN** all entries in `nal_czynsz.txt` have consistent totals
- **WHEN** import validation runs
- **THEN** no warnings are recorded for line totals and the import proceeds normally

#### Scenario: Cross-file charge sum mismatch reported as warning

- **GIVEN** the per-period sum of `nal_czynsz.totalAmount` for an owner and apartment differs from the same owner's `wplaty` monthly charge for that apartment by more than the cross-file tolerance
- **WHEN** import validation runs
- **THEN** a single warning is recorded for that owner, apartment and year listing each differing period with both values
- **AND** the import continues and the imported monthly charge is stored in the legacy column unchanged

#### Scenario: Owner change with former-owner row without charges passes

- **GIVEN** an apartment whose `wplaty.txt` contains a row for the former owner with zero monthly charges and a row for the current owner
- **AND** `nal_czynsz.txt` contains charges for that apartment only under the current owner, matching the current owner's monthly charges
- **WHEN** import validation runs
- **THEN** no cross-file warning is recorded for that apartment and the import proceeds

#### Scenario: Mid-year owner change with charges under both owners passes

- **GIVEN** an apartment where both the former and the current owner have non-zero monthly charges in `wplaty.txt` for the same year
- **AND** each owner's `nal_czynsz.txt` entries match that owner's monthly charges
- **WHEN** import validation runs
- **THEN** no cross-file warning is recorded for that apartment

#### Scenario: Charges of another owner do not count

- **GIVEN** a `wplaty` row with non-zero monthly charges for an owner and apartment
- **AND** `nal_czynsz.txt` contains charges for that apartment and period only under a different owner
- **WHEN** import validation runs
- **THEN** a cross-file warning is recorded for that owner's row and the import continues

#### Scenario: Mismatch caused by settlement lines is identified

- **GIVEN** a month where the `nal_czynsz.txt` sum exceeds or falls short of the `wplaty` charge by exactly the sum of that month's `Wyrównanie` lines
- **WHEN** import validation runs
- **THEN** the warning states that the difference equals the settlement lines

#### Scenario: Unexplained difference stated

- **GIVEN** a month where the `nal_czynsz.txt` sum differs from the `wplaty` charge and the difference is not equal to the sum of that month's `Wyrównanie` lines
- **WHEN** import validation runs
- **THEN** the warning states the unexplained difference in brackets after the two values

#### Scenario: Import result UI surfaces warnings

- **GIVEN** an import that produced one or more warnings
- **WHEN** the admin views the import result card
- **THEN** the card shows an `Ostrzeżenia` section listing each warning with its apartment and message
- **AND** period, line and line-total difference are shown for warnings that carry them

### Requirement: Payment Import Validation Severity

The system SHALL validate the closing balance of each entry in `wplaty.txt` before committing, and abort the HOA import if any entry fails the identity check.

#### Scenario: Closing balance identity check

- **GIVEN** a `wplaty.txt` entry where `closingBalance` does not equal `openingBalance + totalPayments - totalCharges` within +/-0.01
- **WHEN** import validation runs
- **THEN** an error is recorded for that HOA and the import is aborted without writing to the database

#### Scenario: Valid closing balance passes

- **GIVEN** all entries in `wplaty.txt` satisfy the balance identity
- **WHEN** import validation runs
- **THEN** no validation errors are recorded and the import proceeds normally

#### Scenario: Cross-year opening/closing balance mismatch warns

- **GIVEN** a payment entry for year N+1 where the database contains a complete payment record for year N (ending on 31 December) with a different stored closing balance
- **WHEN** the imported opening balance for year N+1 does not match the stored closing balance for year N within +/-0.01
- **THEN** a warning naming the apartment and both values is recorded for that HOA and the import continues

#### Scenario: Cross-year balance passes when year N does not exist

- **GIVEN** a payment entry for year N+1
- **WHEN** no payment record for year N exists in the database for that apartment
- **THEN** the cross-year validation is skipped for that apartment and the import proceeds normally

#### Scenario: Cross-year balance skipped when year N is partial

- **GIVEN** a payment entry for year N+1
- **AND** the stored payment record for year N ends before 31 December (imported from a mid-year export)
- **WHEN** the imported opening balance for year N+1 differs from that record's closing balance
- **THEN** the cross-year validation is skipped for that apartment and the import proceeds normally

#### Scenario: All cross-year mismatches are reported

- **GIVEN** several apartments whose year N+1 opening balance mismatches a complete stored year N
- **WHEN** import validation runs
- **THEN** one warning per mismatching apartment is recorded for that HOA and the import completes

### Requirement: Imported Payment Values Kept in Legacy Fields

The system SHALL store the monthly charges and the closing balance of each `wplaty.txt` entry unchanged in the legacy payment fields when it creates the payment record, and SHALL overwrite them on re-import when any of them differs from the stored value.

#### Scenario: Created with the file values

- **GIVEN** a `wplaty.txt` entry for an apartment and year without a stored payment record
- **WHEN** the file is imported
- **THEN** the record is created with the file's monthly charges and closing balance in the legacy fields

#### Scenario: Updated when a file value changes

- **GIVEN** a stored payment record whose only difference from the re-imported entry is one monthly charge
- **WHEN** the file is imported again
- **THEN** the record is updated and the legacy fields hold the new file values

#### Scenario: Unchanged values cause no update

- **GIVEN** a stored payment record equal to the re-imported entry
- **WHEN** the file is imported again
- **THEN** the record is not updated

#### Scenario: Calculated figures never written back

- **WHEN** monthly charges and closing balances are calculated from charge records for display
- **THEN** the legacy fields keep the values from the files

#### Scenario: Validated on the file values

- **GIVEN** a `wplaty.txt` entry whose closing balance breaks the identity check
- **WHEN** import validation runs
- **THEN** the same error as before is recorded and the HOA import is aborted

### Requirement: Derived Balance Drift Warning

The system SHALL, in addition to the existing payment import validation, compare the opening balance of year N+1 with the closing balance of year N derived from stored data (opening balance plus payments minus calculated charges) when the database contains a complete record for year N, meaning one whose period ends on 31 December. A mismatch SHALL be reported as one warning per apartment and SHALL NOT abort the import.

#### Scenario: Year-to-year balance drift reported as warning

- **GIVEN** a payment entry for year N+1 where the database contains a complete payment record for year N
- **WHEN** the imported opening balance for year N+1 differs from the derived closing balance of year N by more than +/-0.01
- **THEN** a warning naming the apartment and both values is recorded and the import continues

#### Scenario: Matching balances produce no warning

- **GIVEN** an imported opening balance for year N+1 equal to the derived closing balance of year N
- **WHEN** import validation runs
- **THEN** no balance warning is recorded

#### Scenario: Drift check skipped without a complete previous year

- **GIVEN** a payment entry for year N+1 for an apartment with no stored year N, or with a year N that ends before 31 December
- **WHEN** import validation runs
- **THEN** the drift check is skipped for that apartment

#### Scenario: All drifting apartments are reported

- **GIVEN** several apartments whose year N+1 opening balance differs from the derived closing balance of year N
- **WHEN** import validation runs
- **THEN** one warning per drifting apartment is recorded and the import completes

#### Scenario: Values from the files are still stored and validated

- **GIVEN** a `wplaty.txt` entry with monthly charges and a closing balance
- **WHEN** the file is imported
- **THEN** both values are stored unchanged, the closing-balance identity check still aborts on failure and the cross-year check against the stored closing balance reports a warning

### Requirement: Validation Result Banner

The system SHALL show a result banner at the top of the validation result. The banner SHALL be green only when there are no errors, no warnings and no closing balance mismatches. When there are warnings or mismatches but no errors, it SHALL state the number of warnings and mismatches and SHALL NOT say that validation passed. When any HOA has an error, it SHALL show a failure alert. The banner SHALL state its result in text, not only in colour.

#### Scenario: Passed without findings

- **GIVEN** stored data with no warnings, errors or mismatches
- **WHEN** validation runs
- **THEN** the success banner states that validation completed without errors or warnings

#### Scenario: Warnings present

- **GIVEN** stored data with warnings but no errors
- **WHEN** validation runs
- **THEN** a warning banner states the number of warnings and mismatches and does not state that validation passed

#### Scenario: Failed with errors

- **GIVEN** an HOA with at least one error
- **WHEN** validation runs
- **THEN** a failure alert is shown with the number of errors and the number of HOAs with errors

### Requirement: Year Status

The system SHALL give each HOA and year a status: `error` when the year has an error, `warning` when the year has at least one issue, and `ok` otherwise. An error or warning that names a year belongs to that year; one without a year applies to every year of the HOA. A closing balance mismatch counts against the year it closes and the year it opens.

#### Scenario: Year with a warning

- **GIVEN** a warning for the 2025 opening balance of an HOA
- **WHEN** validation runs
- **THEN** the 2025 status is `warning` and the 2024 status is not changed by it

#### Scenario: Year with no issues

- **GIVEN** an HOA year with no warnings, errors or mismatches
- **WHEN** validation runs
- **THEN** its status is `ok`

#### Scenario: Error for one year

- **GIVEN** a payment whose closing balance fails the balance identity for 2025
- **WHEN** validation runs
- **THEN** the 2025 status is `error` and the other years are not changed by it

#### Scenario: Skipped validation shows the balance status

- **GIVEN** the full validation was skipped
- **WHEN** validation runs
- **THEN** the banner states that the full validation was skipped, and shows the balances as consistent when there are no balance mismatches, or as a warning with the number of mismatches otherwise; it never states that validation passed

#### Scenario: HOA error without a year

- **GIVEN** an HOA with an error that names no year
- **WHEN** validation runs
- **THEN** every year of that HOA has status `error`

### Requirement: Validation Badges

The admin page SHALL show an OK badge next to an HOA name when none of its values is red, and next to a year name when no HOA has a red value in that year; otherwise the badge SHALL read as an error. Warnings SHALL NOT make a badge or a value red.

#### Scenario: Warning-only HOA

- **GIVEN** an HOA whose only findings are warnings
- **WHEN** validation runs
- **THEN** its badge reads OK and its values are not red

### Requirement: Year Balance Details

The admin page SHALL show the apartment records of an HOA year when a balance value is clicked, mismatched records first, with mismatches in red and new owner records in yellow. The panel SHALL stay open until closed and SHALL scroll when it has more records than fit. The opening cell of a year SHALL state the new owner balance when it is not zero.

#### Scenario: Balance values look clickable

- **WHEN** the admin points at a balance value
- **THEN** the value shows a pointer cursor and a background change

#### Scenario: Records of a year on click

- **GIVEN** an HOA year with apartment records
- **WHEN** an admin clicks one of its balance values
- **THEN** a panel lists those records with the mismatched records first

#### Scenario: New owner record highlighted

- **GIVEN** an HOA year with a record of a new owner that does not mismatch
- **WHEN** the admin opens the records of that year
- **THEN** that record's row is highlighted in yellow and is not shown in red

#### Scenario: Records scroll

- **GIVEN** an HOA year with more records than fit in the panel
- **WHEN** the panel is open
- **THEN** the records can be scrolled inside the panel and its header stays visible

#### Scenario: Panel closes

- **GIVEN** an open records panel
- **WHEN** the admin presses Escape or clicks outside the panel
- **THEN** the panel closes

#### Scenario: New owner in the opening cell

- **GIVEN** an HOA year whose opening total includes a record that does not exist in the previous year
- **WHEN** validation runs
- **THEN** the opening cell states the amount of that record as a new owner balance

### Requirement: Year Balance Overview Table

The system SHALL, for each HOA and each year stored for it, return the opening balance loaded from the files and the calculated closing balance, summed over the HOA's apartments, the closing balance being derived from charge records as in Derived Balance Drift Warning. The admin validation page SHALL show them as a grid with one row per HOA, named by its name rather than its identifier.

#### Scenario: Closing next to the following opening

- **GIVEN** stored payments for 2024 and 2025 for an HOA
- **WHEN** validation runs
- **THEN** each year shows its opening column followed by its closing column, and the 2024 closing sits next to the 2025 opening when the years are shown oldest first

#### Scenario: Cells of a year with an error

- **GIVEN** a year of an HOA with status `error`
- **WHEN** validation runs
- **THEN** that year's opening and closing cells are shown in red

#### Scenario: Oldest year first

- **GIVEN** stored payments for 2024 and 2025 for an HOA
- **WHEN** validation runs
- **THEN** the 2024 columns come before the 2025 columns

#### Scenario: Validation in progress

- **GIVEN** the admin starts a validation of the database
- **WHEN** the request is running
- **THEN** the validate button is disabled and shows a spinning indicator with the label `Walidowanie...` until the result or an error arrives

#### Scenario: Many years scroll sideways

- **GIVEN** stored payments for many years of an HOA, so the grid is wider than the screen
- **WHEN** the admin scrolls the grid sideways
- **THEN** the HOA name column stays visible on the left, and its right edge stays visible while the year columns scroll under it

#### Scenario: Opens on the newest year

- **GIVEN** stored payments for so many years that the grid is wider than the screen
- **WHEN** validation shows the grid
- **THEN** the grid is scrolled to its right edge, so the newest year is visible and the `Późniejszy rok` button is disabled

#### Scenario: Buttons scroll one year at a time

- **GIVEN** stored payments for so many years that the grid is wider than the screen
- **WHEN** the admin presses `Późniejszy rok` or `Wcześniejszy rok` above the grid
- **THEN** the grid scrolls so that the next or previous year starts right after the HOA name column, the button for a direction is disabled when the grid cannot scroll further that way

#### Scenario: Year near the edge

- **GIVEN** a year that starts within a couple of pixels of the grid's left or right scroll edge
- **WHEN** the admin presses the button that scrolls to it
- **THEN** the grid scrolls all the way to that edge, so pressing `Późniejszy rok` back to the newest year returns to the same position the grid opened on

#### Scenario: Years without payments

- **GIVEN** an HOA with no stored payments for a year
- **WHEN** validation runs
- **THEN** that year's cells for the HOA are empty

### Requirement: Year Balance Mismatch Marker

A calculated closing balance SHALL be marked as mismatching when the next stored year of the same HOA differs from it by more than +/-0.01, comparing only the apartments that have both years. The mismatching closing balance SHALL be shown in red with a text marker and the next year's opening balance, and the page SHALL explain in text what the red means. The last stored year of an HOA has no next year and SHALL NOT be marked.

#### Scenario: Owner change

- **GIVEN** a flat whose owner changed, so the import holds a separate record for the new owner with its own opening balance
- **WHEN** validation runs
- **THEN** the new owner's record is not compared with the previous owner's record, and the change of owner is not reported as an error

#### Scenario: Matching balance between years

- **GIVEN** the calculated closing balance of 2024 equals the loaded opening balance of 2025 within +/-0.01
- **WHEN** validation runs
- **THEN** the 2024 closing balance is not marked

#### Scenario: Mismatch with the next year is red

- **GIVEN** the calculated closing balance of 2024 differs from the loaded opening balance of 2025 by more than +/-0.01
- **WHEN** validation runs
- **THEN** the 2024 closing balance is shown in red with a text marker and the 2025 opening balance

#### Scenario: Last stored year is not marked

- **GIVEN** the latest stored year of an HOA
- **WHEN** validation runs
- **THEN** its closing balance is shown without a mismatch marker, even when it differs from any opening balance

#### Scenario: Table shown without findings

- **GIVEN** stored data with no warnings or errors
- **WHEN** validation runs
- **THEN** the table is still shown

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

### Requirement: Owner Validity Dates Import

The system SHALL read the start date and the end date of each apartment row in a `lok` file and store them on the apartment as `validFrom` and `validTo`. Both dates are optional. A blank or non-`YYYYMMDD` value SHALL be stored as null without failing the row. Dates SHALL be updated on reimport when they change.

#### Scenario: Start and end dates stored

- **GIVEN** a `lok` row with a start date `20250210` and an end date `20250209` for a former owner
- **WHEN** import runs
- **THEN** the apartment row stores `validFrom` as 2025-02-10 and `validTo` as 2025-02-09

#### Scenario: Current owner has no end date

- **GIVEN** a `lok` row with a start date and an empty end date
- **WHEN** import runs
- **THEN** the apartment row stores `validFrom` and `validTo` is null

#### Scenario: Reimport clears a stored end date

- **GIVEN** an apartment whose `validTo` is stored from an earlier import
- **WHEN** a later `lok` row for the same apartment has an empty end date
- **THEN** the apartment row no longer stores an end date, because the owner is current again

#### Scenario: Invalid date stored as null

- **GIVEN** a `lok` row whose start date is not an 8-digit date
- **WHEN** import runs
- **THEN** `validFrom` is null and the row is imported

#### Scenario: Extra hash in owner name

- **GIVEN** a `lok` row whose owner name contains an extra `#`, so the row has 15 fields
- **WHEN** import runs
- **THEN** the start date and end date are read from the fields that follow the shifted owner name, not from the fields of a 14-field row

### Requirement: Former Owner Deactivation

The system SHALL mark an apartment row as inactive when its `validTo` date is on or before the date of the import. A row whose `validTo` is null or later than the import date SHALL remain active. A former owner that is still listed in the file SHALL NOT be counted as the current owner.

#### Scenario: Owner change within one file

- **GIVEN** a `lok` file lists a former owner with `validTo` `20250209` and the new owner of the same apartment with `validFrom` `20250210` and no end date
- **WHEN** import runs on or after 2025-02-10
- **THEN** the former owner's row is set to `isActive: false`
- **AND** the new owner's row stays `isActive: true`

#### Scenario: End date in the future

- **GIVEN** a `lok` row with `validTo` later than the import date
- **WHEN** import runs
- **THEN** the row stays `isActive: true`

#### Scenario: Owner change not yet reflected in file

- **GIVEN** a row that was active and whose `validTo` is on or before the import date
- **WHEN** the import runs with the updated file
- **THEN** the row is set to `isActive: false` and counted as updated in the import statistics

### Requirement: TXT Files Recognised by Name Prefix

A `.txt` file SHALL be recognised by its name prefix (`lok`, `nal_czynsz`, `pow_czynsz`, `wplaty`), ignoring letter case, so suffixed names such as `wplaty_2026.txt` are accepted.

#### Scenario: Letter case ignored

- **GIVEN** an HOA folder containing `LOK.txt` and `Wplaty_2026.txt`
- **WHEN** the admin imports the folder
- **THEN** the files are imported as apartments and payments

#### Scenario: Each prefix maps to its data type

- **GIVEN** an HOA folder containing `lok.txt`, `nal_czynsz.txt`, `pow_czynsz.txt` and `wplaty.txt`
- **WHEN** the admin imports the folder
- **THEN** they are imported as apartments, charges, notifications and payments respectively

### Requirement: Files of One Kind Merged

Several files of one kind in one HOA folder SHALL be merged, and a record present in more than one of them SHALL stop the HOA import with an error naming both files, even when validation is skipped.

#### Scenario: Three files merged

- **GIVEN** an HOA folder containing `lok1.txt`, `lok2.txt` and `lok3.txt` with different apartments
- **WHEN** the admin imports the folder
- **THEN** the apartments from all three files are imported together

#### Scenario: Repeated record stops the import with validation skipped

- **GIVEN** two `nal_czynsz` files in one HOA folder that contain the same charge line
- **WHEN** the admin imports the folder with full validation skipped
- **THEN** the HOA import stops before any data is written and the error names both files

### Requirement: Legacy and Unmatched WMB Names

The legacy names `lokal_ost_wys.wmb`, `nalicz_ost_wys.wmb` and `pow_czynsz_ost_wys.wmb` SHALL route to the same types. A `.wmb` file that matches no data type (such as `wplaty.wmb`) SHALL be accepted and ignored.

#### Scenario: Legacy name routes to its type

- **GIVEN** an HOA folder containing `pow_czynsz_ost_wys.wmb` with a date and the notification `.txt` file
- **WHEN** import completes for that HOA
- **THEN** `notificationsDataDate` is updated from the file

#### Scenario: Unmatched WMB name is ignored

- **GIVEN** an HOA folder containing `wplaty.wmb` and `other.wmb`
- **WHEN** the admin imports the folder
- **THEN** both files are accepted without an error and no data date changes

### Requirement: WMB Date Stored Only With Its Data Type

A WMB date SHALL only be stored when the `.txt` files of its data type are part of the same HOA import. Without them, the stored date SHALL be kept unchanged, even when the WMB file is present.

#### Scenario: Stored date kept without its TXT files

- **GIVEN** an HOA whose `chargesDataDate` is 2025-12-31 and an import containing `nal_czynsz.wmb` dated `20260301` but no charges `.txt` file
- **WHEN** import completes for that HOA
- **THEN** `chargesDataDate` is still 2025-12-31

### Requirement: Newest WMB Date Stored

When several WMB files of one data type are present for an HOA, the newest valid date among them SHALL be stored.

#### Scenario: Invalid date does not win

- **GIVEN** `lok2025.wmb` dated `20250101`, `lok2026.wmb` with a malformed date, and the apartments `.txt` files
- **WHEN** import completes for that HOA
- **THEN** `apartmentsDataDate` is set to 2025-01-01, the newest valid date

### Requirement: Validation Results Layout

Results SHALL be reported per HOA in the same warning and error format and download options as an import result. A result banner and the year balance table SHALL be shown above those results.

#### Scenario: Download options match import results

- **GIVEN** completed database validation with warnings for an HOA
- **WHEN** the admin views that HOA's result
- **THEN** it offers the same download options as an import result

#### Scenario: Banner and table above the results

- **GIVEN** completed database validation
- **WHEN** the result renders
- **THEN** the result banner and then the year balance table appear above the per-HOA results

### Requirement: Skip Full Validation Option

The admin SHALL be able to skip the full validation with the checkbox "Pomiń pełną walidację"; when it is checked, only the year balances SHALL be loaded and checked, and no file checks, cross-year checks or drift checks run.

#### Scenario: Skipped checks do not run

- **GIVEN** the checkbox is checked and stored data with a year-to-year balance drift
- **WHEN** validation runs
- **THEN** no drift warning is reported and only the year balances are checked

### Requirement: Cross-File Charge Check Is a Warning

The cross-file charge check SHALL compare charges per owner, apartment and billing period against the monthly charges imported from `wplaty.txt`; because those imported columns are known to be unreliable and are no longer used for display, a mismatch SHALL be reported as a warning and SHALL NOT abort the import. Each such warning SHALL state that the field from the files is ignored by the application.

#### Scenario: Warning says the file field is ignored

- **GIVEN** a monthly charge from `wplaty.txt` that differs from the sum of the `nal_czynsz.txt` lines
- **WHEN** import validation runs
- **THEN** the warning states that the field from the files is ignored by the application and the import is not aborted

### Requirement: Cross-File Warnings Rolled Up Per Year

Mismatches SHALL be rolled up into one warning per owner, apartment and year that lists each differing month with both values, and states when a month's difference equals the sum of its `Wyrównanie` lines; otherwise it states the unexplained difference.

#### Scenario: One warning per owner, apartment and year

- **GIVEN** an owner and apartment whose charges differ in March and in May of one year
- **WHEN** import validation runs
- **THEN** a single warning lists March and May, each with both values

### Requirement: Cross-Year Balance Compared Against Complete Years

The system SHALL also compare the opening balance of year N+1 with the closing balance of year N stored from the files when the database contains a complete record for year N, meaning one whose period ends on 31 December.

#### Scenario: Year ending on 31 December is compared

- **GIVEN** a stored payment record for year N whose period ends on 31 December
- **WHEN** an entry for year N+1 is imported with a different opening balance
- **THEN** the two balances are compared

### Requirement: Cross-Year Balance Mismatch Is a Warning

A cross-year balance mismatch SHALL be reported as one warning per apartment that states the closing balance from the file is ignored by the application, and SHALL NOT abort the import, because the closing balances of closed years in the files omit settlement lines and are not used for display.

#### Scenario: Warning says the closing balance is ignored

- **GIVEN** a cross-year opening and closing balance mismatch for an apartment
- **WHEN** import validation runs
- **THEN** one warning for that apartment states that the closing balance from the file is ignored by the application and the import is not aborted

### Requirement: Legacy Payment Fields Keep Being Validated

The system SHALL keep validating the legacy payment values: the closing-balance identity check (which aborts the import), the cross-file charge check and the year-to-year check on the stored closing balance (both warnings) all run on the values from the files.

#### Scenario: Cross-file warning uses the file values

- **GIVEN** a `wplaty.txt` entry whose monthly charges differ from the `nal_czynsz.txt` sums
- **WHEN** import validation runs
- **THEN** the cross-file warning is produced from the values in the files and the import continues

### Requirement: Legacy Payment Fields Never Presented

The legacy payment values SHALL NOT be presented anywhere in the application and SHALL NOT be changed by any calculation.

#### Scenario: Legacy values not displayed

- **GIVEN** a payment whose legacy closing balance is 500.00 and whose derived closing balance is -200.00
- **WHEN** the tenant views the payment
- **THEN** -200.00 is shown and 500.00 appears nowhere

### Requirement: Blank End Date Means Current Owner

A blank end date SHALL mean the owner is still current, not that the end date is unknown. Every reimport SHALL replace the stored dates, so a later export without an end date clears a previously stored one. The WMB export always contains both date columns, so a missing column is not a supported file variant.

#### Scenario: Blank end date marks the current owner

- **GIVEN** a `lok` row with a start date and a blank end date
- **WHEN** import runs
- **THEN** `validTo` is null and the owner is treated as current
