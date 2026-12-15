# Spec Delta

## ADDED Requirements

### Requirement: Payment Months Are Twelve-Value Arrays

The payment record SHALL return `monthPayments` and `monthCharges`, each as an array of twelve decimal strings, January first. The array SHALL replace the flat per-month keys, so the record carries no `januaryPayments` or `calculatedJanuaryCharges` style keys.

#### Scenario: Full year

- **GIVEN** a payment year with payments and charges in every month
- **WHEN** the payment record is returned
- **THEN** `monthPayments` and `monthCharges` each hold twelve decimal strings in month order

#### Scenario: Month without a value

- **GIVEN** a payment year with no charge records in March
- **WHEN** the payment record is returned
- **THEN** the third value of `monthCharges` is `"0"`

### Requirement: Closing Balance Is Named closingBalance

The payment record SHALL return the derived closing balance as `closingBalance`, as defined by the derived closing balance requirement, and SHALL NOT return `calculatedClosingBalance`.

#### Scenario: Derived closing balance returned

- **GIVEN** a payment year whose derived closing balance is -200.00
- **WHEN** the payment record is returned
- **THEN** `closingBalance` is `"-200.00"` and no `calculatedClosingBalance` key is present

### Requirement: Legacy File Figures Are Never Returned

The payment record SHALL NOT return the monthly payments, monthly charges or closing balance stored from the import file under any name, including `monthlyPayments`, `monthlyCharges` and any file closing balance. Their shape matches the arrays of the file, but the values returned are the derived ones only.

#### Scenario: File values absent from the response

- **GIVEN** a payment whose imported closing balance is 500.00 and whose derived closing balance is -200.00
- **WHEN** the payment record is returned
- **THEN** `closingBalance` is `"-200.00"` and the value `"500.00"` appears nowhere in the response

## MODIFIED Requirements

### Requirement: Skip Empty Months in Monthly Listings

The system SHALL hide month rows where both the charge value and the payment value are zero, in all monthly listing views. Yearly totals and balance rows SHALL continue to reflect the full data set (and SHALL NOT be affected by the filtered rendering).

#### Scenario: Empty month is hidden in tenant payment table

- **GIVEN** a tenant viewing the payment detail table for a year where January has `monthCharges[0] = 0` and `monthPayments[0] = 0`
- **WHEN** the table renders
- **THEN** the January row is not displayed
- **AND** the rows for non-empty months are displayed in their normal calendar order

#### Scenario: Empty month is hidden in dashboard payments card

- **GIVEN** a tenant viewing the dashboard payments card for a year that has any zero-charge-and-zero-payment months
- **WHEN** the card renders the per-month list
- **THEN** the empty months are omitted from the list

#### Scenario: Empty month is hidden in admin payments view

- **GIVEN** an admin viewing the per-apartment payments accordion
- **WHEN** the embedded payment table renders
- **THEN** months that are empty for both columns are hidden, identical to the tenant view

#### Scenario: Yearly totals reflect full year regardless of hidden rows

- **GIVEN** any month is hidden because it is empty or beyond the cutoff
- **WHEN** the `Razem` footer row renders
- **THEN** the totals continue to be computed from all 12 monthly columns of the `Payment` record plus the `Bilans otwarcia` values (the hidden rows are still part of the total)

#### Scenario: Year with all zero months still renders header and totals

- **GIVEN** a payment record where every month has zero charge and zero payment
- **WHEN** the table renders
- **THEN** no month rows are rendered
- **AND** the opening balance, `Razem` footer (showing the `Bilans otwarcia` values as its totals), and closing balance rows are still rendered

#### Scenario: Bilans otwarcia row not affected

- **GIVEN** a payment record with non-zero opening balance components but zero values for all twelve months
- **WHEN** the table renders
- **THEN** the `Bilans otwarcia` row is rendered with its actual `openingDebt` and `openingSurplus` values regardless of the empty-month filter
