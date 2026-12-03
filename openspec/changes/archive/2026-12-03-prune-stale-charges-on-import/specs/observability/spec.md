# Spec Delta

## Purpose

An operator can follow a text-file import and a settlement import from the logs alone: what was received, what was blocked, what was written and removed.

## ADDED Requirements

### Requirement: Import Run Logs

Both import pipelines SHALL log their progress at info level, and a blocked or rejected unit at warn level, with account IDs, counts and kinds only. The text-file import (`import:handler`) SHALL log, per HOA, the start with the number of files of each kind and the `cleanImport` and `skipValidation` options, the parsed row counts, a validation block with the error kinds and counts, the number of removed charges, and the completion with the warning count and duration. The settlement import (`settlements:import`, `settlements:clean-import`) SHALL log the start with the file count and options, each saved file with its document type and created, updated and unchanged counts, each rejected file with the error kinds and count, and the clean import outcome. Logs SHALL NOT contain file names, file contents, owner names or e-mail addresses.

#### Scenario: Text-file import is traceable

- **GIVEN** an import of one HOA that parses, validates and writes
- **WHEN** it completes
- **THEN** the log holds a start line with the file counts and options, a line with the parsed row counts, and a completion line with the statistics, warning count and duration

#### Scenario: Blocked HOA is logged

- **GIVEN** a HOA whose files fail validation
- **WHEN** the import stops before the transaction
- **THEN** a warn line records the HOA ID and the error kinds with their counts

#### Scenario: Removed charges are logged

- **GIVEN** an import that prunes charges
- **WHEN** the transaction finishes
- **THEN** an info line records the HOA ID and the removed count
- **AND** the line is at warn level when the count exceeds 50

#### Scenario: Settlement files are logged without names

- **GIVEN** a settlement import with one saved and one rejected file
- **WHEN** the run completes
- **THEN** the log holds an info line with the saved file's document type and counts and a warn line with the rejected file's error kinds
- **AND** no line contains a file name
