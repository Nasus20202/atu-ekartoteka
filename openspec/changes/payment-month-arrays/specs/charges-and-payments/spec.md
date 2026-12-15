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
