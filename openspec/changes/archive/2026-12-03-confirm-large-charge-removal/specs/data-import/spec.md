# Spec Delta

## Purpose

An import that would delete an unusually large number of charges of one association stops until the admin confirms it, so a truncated charge file cannot silently remove data.

## ADDED Requirements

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

## MODIFIED Requirements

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
