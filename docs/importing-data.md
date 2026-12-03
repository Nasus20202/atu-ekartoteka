# Importing data

Apartments, owners, charges and payments come from the legacy accounting system
as text files. An administrator uploads them on **Import danych**
(`/admin/import`), and the app turns them into database records.

You can import the same export again. Records are matched, not duplicated, so a
corrected export replaces the earlier one.

## Before you start

- You need an administrator account.
- Export the data from the legacy system, one folder per association.
- Decide whether you are loading an association for the first time, refreshing
  it, or rebuilding its money data from scratch (see
  [Clean import](#clean-import)).

## Step by step

### 1. Lay out the files

Put each association in its own folder. **The folder name is the association's
ID.** Put all the folders in one parent folder:

```
export/
  KLO11/
    lok.txt
    nal_czynsz.txt
    pow_czynsz.txt
    wplaty.txt
    lokal_ost_wys.wmb
    nalicz_ost_wys.wmb
    pow_czynsz_ost_wys.wmb
  KLO12/
    lok.txt
    ...
```

Every file must sit inside an association folder. A file directly in the parent
folder is reported as an error. So is a file with a name the import does not
recognise, and one such file marks the whole run as failed, so keep other files
(notes, backups) out of the folders.

Files are recognised by the start of their name, ignoring case, so a suffix is
fine (`wplaty_2026.txt`, `nal_czynsz_test.txt`):

| Name starts with       | Extension | Contains                                                    |
| ---------------------- | --------- | ----------------------------------------------------------- |
| `lok`                  | `.txt`    | Apartments and their owners                                 |
| `nal_czynsz`           | `.txt`    | Monthly charge lines                                        |
| `pow_czynsz`           | `.txt`    | Current charge notice, plus the association's header/footer |
| `wplaty`               | `.txt`    | Payments and year balances                                  |
| `lok`                  | `.wmb`    | Date the apartment data was exported                        |
| `nal_czynsz`, `nalicz` | `.wmb`    | Date the charge data was exported                           |
| `pow_czynsz`           | `.wmb`    | Date the notice data was exported                           |

You do not need all of them. An association may be imported with only
`wplaty*.txt`, for example. If several files of one kind are present (say
`wplaty1.txt` for 2025 and `wplaty2.txt` for 2026) they are merged. The same
record in two of them is an error, see [What is validated](#what-is-validated).

The text files are ISO-8859-2 encoded. Fields are separated by `#`. Line
endings can be CRLF, LF or CR. Decimals use a comma (`45,89`) and dates in
`.txt` files are `dd/mm/yyyy`.

### 2. Open the import page and pick the folder

1. Go to `/admin/import`.
2. Under **Importuj dane**, click **Wybierz folder** and choose the parent
   folder (or a single association folder). The field shows the folder name and
   how many files it picked up.
3. Leave **Czysty import** and **Pomiń walidację** unticked unless you have a
   reason, see [Options](#options).
4. Click **Importuj**.

The browser gzips the files and sends them in a single request.

### 3. What happens next

For each association, in this order:

1. **Group and parse.** Files are sorted by association and kind. Unknown files
   and duplicate records across files are reported and stop that association.
2. **Validate.** The checks in [What is validated](#what-is-validated) run.
   Blocking errors stop the association before anything is written. Warnings
   are collected and do not stop it.
3. **Write.** Everything for the association is written in one database
   transaction (60 s limit), or nothing is. Associations run two at a time and
   fail independently: one bad association does not affect the others.

Within the transaction the order is: association record (and `.wmb` dates),
optional clean-up, apartments, charges, notices, payments.

### 4. Read the result

Each association gets a card with counts per kind (created, updated, skipped,
total; also deleted for charges when the import removed some), the `.wmb` dates
that were used, its errors and its warnings.

- **Errors** mean the association was not imported (or, for a transaction
  error, not changed). Fix the file and import again.
- **Warnings** mean the data was imported but something does not add up. Read
  them; many are known quirks of the legacy export (below).
- **Pobierz błędy** on a card, or **Pobierz wszystkie błędy** at the top,
  downloads the errors and warnings as a `.txt` file, one line per problem, so
  you can send it to whoever maintains the export.

Re-importing identical files reports 0 created and 0 updated. A value that
differs from the stored one only beyond four decimal places counts as
unchanged.

### 5. Give residents access

Import creates apartments and owner data, not user accounts. Then:

- On the users page, invite owners: this creates an account for each apartment
  email that has no account yet and sends a temporary password. The user must
  change it on first sign-in.
- Or assign apartments to existing accounts. Apartments whose email matches an
  existing user can be assigned in bulk.

An apartment already assigned to a user keeps that user when the import runs
again.

### 6. Re-check later

**Waliduj dane w bazie** runs the same balance checks on the data already in
the database and changes nothing. Use it after manual edits, or to look at
year balances without re-uploading files. The button shows a spinner while the
check runs. **Pomiń pełną walidację** limits it to the year-balance overview.

The overview lists years from the oldest to the newest, and each year shows its
opening balance before its closing balance, so a closing balance sits next to
the following year's opening balance. With many years the table scrolls
sideways: it opens on the newest year (scrolled to the right), and **Wcześniejszy rok** and
**Późniejszy rok** above it move one year at a time.

### 7. Order the association list

On the associations list (`/admin/apartments`), drag a card by the grip next to
its name to move it. For longer moves, **Zmień kolejność** replaces the cards
with a table: drag any row, or use the arrow buttons. With the keyboard, focus
a grip, press Space, move with the arrows and press Space again. **Gotowe**
returns to the cards. The order is saved in your browser only, so it
is not shared with other admins or other browsers. **Przywróć domyślną** deletes
it. The grips and the button are hidden while a search is active.

## Options

### Clean import

**Czysty import** deletes, for every association in the upload, its charges,
notices and payments before writing the new ones. Apartments, user accounts and
[settlements](#settlements-pdf) are kept. It asks for two confirmations, and it cannot be undone.

A normal import does not delete payments, but it does remove charges and
notices that are no longer in the file:

- **Charges.** For every apartment and period that appears in `nal_czynsz*.txt`,
  charge lines missing from the file are deleted, for example a wrong charge you
  removed in BazaN. Other periods and other apartments are never touched, so
  older years stay. Each removed line is listed as a warning (**Usunięte
  naliczenia**) and counted as **Usuniętych** on the card. If an association
  would lose a large part of those charges, the import of that association is
  held back, nothing is saved for it, and the card asks you to confirm (see
  below).
- **Notices.** Notices missing from `pow_czynsz*.txt` are deleted.
- **Payments.** Matched per apartment and year and updated, never deleted.

### Large removals need confirmation

A truncated or wrong-period `nal_czynsz.txt` still lists the apartments and
periods it covers, so it could delete a lot of valid charges. The import asks
when one association would lose **at least 10 charges and more than 20%** of the
charges of the apartments and periods in the file. It then rolls that
association back and shows a red alert on its card: **Import wstrzymany:
wspólnota nie została zmieniona**, with how many charges would go, out of how
many, and the percentage. Other associations in the same import are saved as
usual. The limits are constants in `src/lib/import/rules/constants.ts`.

1. Check the export, for example that it covers every period you expect.
2. If the removal is intended, press **Zaimportuj ponownie z usunięciem N
   naliczeń**. The import runs again with the same files and options, and
   allows exactly that many removals.
3. When several associations are held back, their cards come first and a
   single button confirms all of them at once.
4. If the file changed so that more than N charges would go, the import is held
   back again and shows the new number.

Smaller removals are not held back (fewer than 10 charges, or 20% or less); they
are listed as warnings.

A normal import cannot remove the last charge of an apartment and period when
that apartment and period no longer appear in the file at all. Use a clean
import when you need that, or when payments must disappear.

### Skip validation

**Pomiń walidację** skips the charge and payment checks, so even a file with a
broken balance is written. It also needs two confirmations. Duplicate records
across files still stop the import. Reserve it for data you know is wrong in
the source and need loaded anyway.

## What is validated

Blocking errors (the association is not imported):

| Problem                                      | Meaning                                                                         |
| -------------------------------------------- | ------------------------------------------------------------------------------- |
| Closing balance does not match a payment row | `closing balance` differs from `opening + payments - charges` by more than 0.01 |
| Duplicate records across files               | The same record appears in two files of one kind                                |
| Unknown file / wrong location                | A file name the import does not know, or a file outside an association folder   |
| Transaction error                            | A database error while writing; nothing was written for that association        |

Warnings (imported anyway):

| Problem                                    | Meaning                                                                                                   |
| ------------------------------------------ | --------------------------------------------------------------------------------------------------------- |
| Charge line total                          | `quantity x unit price` differs from the line's total by more than 0.01                                   |
| Charges do not match the payment file      | Per apartment and month, the sum of charge lines differs from `wplaty` by more than 0.05                  |
| Opening balance differs from previous year | The year's opening balance is not the previous year's closing balance (from the file or from the charges) |
| Charges removed                            | A charge of an apartment and period in `nal_czynsz` is no longer in the file, so it was deleted           |
| Skipped records                            | Rows for an owner/apartment that is not in `lok.txt` or the database, or not an owner (see below)         |

Two of these are expected on data from the legacy exporter:

- The exporter leaves settlement lines (`Wyrównanie zaliczek ...`) out of the
  monthly figures in `wplaty*.txt`. The app does not show those monthly figures
  or the file's closing balance. It sums the charge lines itself, and computes
  each year's closing balance as opening balance plus payments minus charges,
  up to the current month. The file's values are still imported and checked,
  which is why the warning appears.
- Opening balances from the file are trusted; closing balances are not.

## Behaviour to know about

- **Owners only.** In `lok.txt`, an ID starting with `W` is an owner. Other IDs
  (leases, for example `N00001`) are not apartments. Their charge, notice and
  payment rows are skipped and listed as warnings.
- **Apartments absent from `lok.txt` are deactivated.** If an association's
  `lok.txt` is in the import, apartments in the database that are not in it
  become inactive. They are not deleted. If `lok.txt` is not part of the
  import, apartments are left alone.
- **Owner periods.** An owner whose valid-to date has passed is imported as
  inactive.
- **`.wmb` dates** are stored per kind, only when the matching `.txt` files are
  in the same import, and the newest date wins. A `.wmb` for which there is no
  matching `.txt` (for example `wplaty.wmb`) is accepted and ignored. Only
  admins see these dates.
- **Header and footer.** `pow_czynsz.txt` sets the association's notice header
  and footer, replacing the old ones.
- **Duplicate charge lines in one file** (same apartment, month and line number)
  are kept, with a synthetic line number, so none is lost.
- **Money** is stored with four decimal places, as given in the file, without
  recalculation.
- **What residents see.** Residents see the current year plus the number of
  previous years an admin set on `/admin/settings` (default 2), and only months
  up to the current one. Admins see everything, including future months, so you can
  check an import before the month starts. Older data stays in the database.

## Settlements (PDF)

Utility settlements with meter readings, and annual cost settlements, come from
the legacy system as PDF printouts. Upload them in the **Rozliczenia (PDF)**
section of the same page, below the text file import.

### Order

1. Import `lok*.txt`, so every owner has an apartment record.
2. Import the charges of the periods the settlements cover. Settlements are
   compared with them; without them a record is imported as not verified.
3. Import the settlements. When you load several periods, start with the
   oldest so meter readings can be compared with the ones before.

### Steps

1. Under **Pliki PDF**, click **Wybierz pliki** and choose one or more files.
   Only the two report templates of the legacy system are read:
   `Rozliczenie zaliczek za media` and the annual
   `Rozliczenie kwoty proporcjonalnie`. The type is recognised from the content,
   so the file name and title do not matter.
2. Click **Sprawdź pliki**. Nothing is written. Each file shows its type, its
   errors and warnings, and the records it contains (**Pokaż rozliczenia**) with
   a status: new (`Nowe`), changed (`Zmienione`), unchanged (`Bez zmian`) or
   blocked (`Zablokowane`).
3. Tick the confirmations, if any are asked for:
   - the printed owner name differs from the stored one only by a trailing
     annotation such as `#5` or a single letter;
   - the record replaces a stored settlement of the same apartment and period.
4. Click **Importuj rozliczenia**. The server reads and checks the files again.
   A file is written completely or not at all; a file with an error or a missing
   confirmation is skipped and the others are still imported.

### Options

Switching an option on asks for confirmation twice. Changing one clears the
preview, so check the files again.

- **Czysty import rozliczeń** removes the stored settlements of the same kind
  (utility or annual), association and exact period as those in the files, then
  writes the files. Settlements of other periods are kept, but apartments that
  are missing from the files lose their settlements of the imported periods. It
  is all or nothing: while a file has an error or an unticked confirmation, the
  import cannot be started and the screen names the files that block it. Fix them
  or leave them out of the selection; settlements of the imported periods that
  were only in a file you leave out are still removed. The preview shows how many
  settlements would be removed, and replacing one needs no confirmation.
- **Pomiń walidację rozliczeń** turns the findings of the checks (sums, charges,
  stored settlements) into warnings, and the printed values are stored. These
  still block: an unreadable or unknown document, unrecognised content, an
  apartment that is not matched, a duplicate, a value that cannot be stored and a
  missing confirmation.

**Pobierz błędy i ostrzeżenia** downloads the findings with their file, page and
apartment. The file contains owner names, so handle it like the printouts.

Importing the same file again, or a reprint with a new issue date, writes
nothing. A confirmation applies only to the content you previewed; choosing
other files clears it. A settlement cannot be edited in the application, and
only a clean import removes settlements.

If the upload is too large for one request, send the files in smaller sets. The
server rejects a request body above 200 MB with `Przesłane pliki są zbyt duże`,
and a single file above 20 MB once decompressed.

### Matching

A utility record is matched by the apartment ID it prints, an annual record by
street, building and flat number. The owner name must equal the stored one,
ignoring letter case and repeated spaces, so a former owner's settlement stays
with the former owner. The mailing address on the printout is not used. There is
no approximate matching.

### Findings

Errors block the file (see [Options](#options) for an import without
validation):

| Problem                        | Meaning                                                                                       |
| ------------------------------ | --------------------------------------------------------------------------------------------- |
| Unreadable or unknown document | Not a PDF, or not one of the two templates                                                    |
| Unrecognised content           | A row inside a record, or a value outside any record, that the reader does not know           |
| Apartment not matched          | No apartment record, or more than one, has that apartment and owner                           |
| Contradiction in the file      | Readings, quantities or an owner total do not add up, or an entry is printed twice            |
| Charges differ                 | Quantities or a flat basis differ from the stored charges by more than 0.01                   |
| Duplicate or overlap           | Another selected file has the same record, or the period overlaps a selected or stored period |

Warnings are reported and the printed values are stored:

| Problem             | Meaning                                                                                        |
| ------------------- | ---------------------------------------------------------------------------------------------- |
| Rounding difference | An amount or coefficient differs from its calculation; for amounts, by more than 0.01 zł       |
| Not verified        | The charges needed for the comparison are missing                                              |
| Meters differ       | Billed consumption differs from the meters, or meters of one utility use different units       |
| Line without a code | A line cannot be assigned to a utility; quantity and charge comparisons of the record are left |
| Community totals    | The community figures of an annual item differ from the year's charges by more than 0.05 zł    |
| Meter history       | A reading differs from the stored one of the same day, or a serial number is in another flat   |
| Owner period        | The settlement period reaches outside the owner's validity dates                               |

For the comparison with charges, a charge belongs to a settlement line when it
has the same name. Yearly allocation lines (December, unit price 1) are left out
of utility settlements. In an annual settlement the flat basis is compared with
the charges; the December allocation of an item is not required, as the amount
may have been set off against an overpayment.

## File layouts

Fields are listed in order. Only the ones the import uses are named.

**`lok*.txt`** - one row per owner and apartment, at least 13 fields:

```
W00001#Jan Kowalski##KLO11-KLO11-00000-00001M#ul. Testowa#1#1A#00-001#Warszawa#jan@example.com#20200101#20991231#50.5#1000
```

Owner ID, owner name, (unused), apartment ID, street, building, number, postal
code, city, email, valid from (`yyyymmdd`), valid to (`yyyymmdd`), share
numerator, share denominator. An apartment is identified by owner ID plus
apartment ID. A name containing `#` is handled.

**`nal_czynsz*.txt`** - one row per charge line, 11 fields:

```
W00001#KLO11-KLO11-00000-00001M#01/01/2025#31/01/2025#202501#1#Zarządzanie#1#szt#73#73,00
```

Owner ID, apartment ID, date from, date to, period (`yyyymm`), line number,
description, quantity, unit, unit price, total.

**`pow_czynsz*.txt`** - header, footer, then lines. Two lines containing only
`#` separate the sections: text before the first is the header, text between
them is the footer, and rows after the second are charge lines:

```
Header line
#
Footer line
#
W00001#KLO11-KLO11-00000-00001M#1#Koszta zarządu#1#szt.#245#245,00
```

Line fields: owner ID, apartment ID, line number, description, quantity, unit,
unit price, total.

**`wplaty*.txt`** - one row per apartment and year, 34 fields: owner ID,
apartment ID, year, date from, date to, opening debt, opening surplus, two
fields the import ignores, then a charge and a payment amount for each of the 12
months, then the closing balance. The opening balance is surplus minus debt.

**`*.wmb`** - the first line is a `yyyymmdd` date. A missing or malformed date
is stored as empty and does not fail the import.

## Troubleshooting

| You see                                               | Do this                                                                                                                                                     |
| ----------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Nieprawidłowa struktura pliku`                       | A file is not inside an association folder. Pick the parent folder, not the files.                                                                          |
| `Nieznany plik: ...`                                  | Remove the file or rename it to a recognised name.                                                                                                          |
| `Zduplikowane rekordy w plikach ...`                  | The listed files contain the same record. Remove it from one.                                                                                               |
| `saldo zamknięcia ... ≠ ...` on a payment row         | The balance in the file does not add up. Fix the export, or skip validation if you must load it.                                                            |
| `Pominięto ... identyfikator nie oznacza właściciela` | Expected for non-owner IDs. Nothing to fix.                                                                                                                 |
| `Pominięto ... brak właściciela w lok.txt i w bazie`  | Rows for an owner who is in neither `lok.txt` nor the database. Include their `lok.txt` row, or ignore it for former owners.                                |
| `Błąd transakcji: ...`                                | A database error. Nothing was written for that association. Check the server log and retry.                                                                 |
| A charge removed in BazaN is still there after import | A normal import removes it only if its apartment and period are still in `nal_czynsz`. Otherwise use a clean import.                                        |
| Many charges were removed (`Usunięte naliczenia`)     | The charge file may be incomplete. Check the export, then import the full file again to restore them.                                                       |
| `Import wstrzymany` on a result card                  | A large part of the charges would be removed (at least 10 and over 20%), so nothing was saved for that association. Check the file, then confirm or fix it. |

Server-side detail is logged under the `import:handler` and `api:admin:import`
contexts for the text files and `settlements:import`,
`settlements:clean-import` and `api:admin:import:settlements` for the PDFs. The
logs show counts, record kinds and IDs, never file names or file contents; see
[Deployment](deployment.md#logs).

## Where the code is

The pipeline is in `src/lib/import/` (grouping in `utils.ts`, parsing in
`parse-hoa-files.ts` and `src/lib/import/parsers/`, checks in `validators.ts` and the
other `*-validation.ts` files, writes in `import-hoa-transaction.ts` and
`importers/`). The page is `src/components/import/`, the routes are
`src/app/api/admin/import/` and `.../import/validate/`. The behaviour is
specified in `openspec/specs/data-import/spec.md`.

The settlement import is in `src/lib/settlements/` (reading the PDF in
`parsers/`, checks in `validation/`, the steps in `use-cases/`), its section in
`src/components/settlement-import/` and its routes in
`src/app/api/admin/import/settlements/`. It is specified in
`openspec/specs/utility-settlements/spec.md`.
