package parse

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
)

// PaymentEntry is one row of wplaty.txt. The validators also run over
// payments loaded from the database in this shape.
type PaymentEntry struct {
	ExternalID      string            `json:"externalId"`
	ApartmentCode   string            `json:"apartmentCode"`
	Year            int               `json:"year"`
	DateFrom        *isotime.Time     `json:"dateFrom"`
	DateTo          *isotime.Time     `json:"dateTo"`
	OpeningDebt     decimal.Decimal   `json:"openingDebt"`
	OpeningSurplus  decimal.Decimal   `json:"openingSurplus"`
	OpeningBalance  decimal.Decimal   `json:"openingBalance"`
	TotalCharges    decimal.Decimal   `json:"totalCharges"`
	MonthlyCharges  []decimal.Decimal `json:"monthlyCharges"`
	MonthlyPayments []decimal.Decimal `json:"monthlyPayments"`
	ClosingBalance  decimal.Decimal   `json:"closingBalance"`
}

const (
	paymentFields       = 34
	monthsInYear        = 12
	firstChargeIndex    = 9
	firstPaymentIndex   = 10
	monthFieldStride    = 2
	closingBalanceIndex = 33
	emptyAmount         = "0"
)

// Payments reads wplaty.txt. An unreadable amount or year fails the whole
// file with a *dataimport.DecimalError or a plain error. Empty monthly
// fields are zero.
func Payments(content []byte) ([]PaymentEntry, error) {
	entries := []PaymentEntry{}

	for _, line := range SplitLines(Decode(content)) {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || !strings.Contains(trimmed, fieldSeparator) {
			continue
		}
		parts := strings.Split(trimmed, fieldSeparator)
		if len(parts) < paymentFields {
			continue
		}
		entry, keep, err := parsePaymentParts(trimAll(parts))
		if err != nil {
			return nil, err
		}
		if !keep {
			continue
		}
		entries = append(entries, entry)
	}

	return entries, nil
}

func parsePaymentParts(parts []string) (PaymentEntry, bool, error) {
	year, err := strconv.Atoi(parts[2])
	if err != nil {
		return PaymentEntry{}, false, fmt.Errorf("invalid payment year %q in wplaty.txt", parts[2])
	}
	entry := PaymentEntry{
		ExternalID:    parts[0],
		ApartmentCode: parts[1],
		Year:          year,
		DateFrom:      Date(parts[3]),
		DateTo:        Date(parts[4]),
	}
	if entry.OpeningDebt, err = DecimalValue(parts[5]); err != nil {
		return entry, false, err
	}
	if entry.OpeningSurplus, err = DecimalValue(parts[6]); err != nil {
		return entry, false, err
	}
	// The file has opening debt and surplus separately; the balance is surplus - debt
	entry.OpeningBalance = entry.OpeningSurplus.Sub(entry.OpeningDebt)

	entry.MonthlyCharges = make([]decimal.Decimal, monthsInYear)
	entry.MonthlyPayments = make([]decimal.Decimal, monthsInYear)
	for month := range monthsInYear {
		if entry.MonthlyCharges[month], err = DecimalValue(orZero(parts[firstChargeIndex+month*monthFieldStride])); err != nil {
			return entry, false, err
		}
		if entry.MonthlyPayments[month], err = DecimalValue(orZero(parts[firstPaymentIndex+month*monthFieldStride])); err != nil {
			return entry, false, err
		}
	}
	entry.TotalCharges = dataimport.SumDecimals(entry.MonthlyCharges)
	entry.ClosingBalance, err = DecimalValue(parts[closingBalanceIndex])
	return entry, err == nil, err
}

func orZero(value string) string {
	if value == "" {
		return emptyAmount
	}
	return value
}
