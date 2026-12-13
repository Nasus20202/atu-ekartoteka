package payments

import (
	"time"

	"github.com/shopspring/decimal"

	sharedpayments "github.com/nasus20202/atu-ekartoteka/internal/shared/payments"
)

// ImportedPayment is a payment row as wplaty.txt loads it: the legacy monthly
// charges and the closing balance from the file, kept unchanged.
type ImportedPayment struct {
	ID                   string
	ApartmentID          string
	Year                 int
	DateFrom             time.Time
	DateTo               time.Time
	OpeningDebt          decimal.Decimal
	OpeningSurplus       decimal.Decimal
	OpeningBalance       decimal.Decimal
	LegacyClosingBalance decimal.Decimal
	MonthlyPayments      sharedpayments.Months
	LegacyMonthlyCharges sharedpayments.Months
}

// StoredPayment is a stored payment with the legacy keys of its apartment.
type StoredPayment struct {
	ImportedPayment
	ExternalOwnerID     string
	ExternalApartmentID string
}

// PreviousYearQuery is one condition of the cross-year and drift checks: the
// stored payment of an apartment for a year, complete (its period ends on or
// after DateToFrom).
type PreviousYearQuery struct {
	ApartmentID string
	Year        int
	DateToFrom  time.Time
}

// PreviousYearPayment is a stored payment row the year checks read.
type PreviousYearPayment struct {
	ApartmentID     string
	Year            int
	DateTo          time.Time
	OpeningBalance  decimal.Decimal
	ClosingBalance  decimal.Decimal
	MonthlyPayments sharedpayments.Months
}
