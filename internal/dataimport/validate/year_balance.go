package validate

import (
	"fmt"
	"slices"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
)

const monthsInYear = 12

// BalancePaymentSource is a stored payment row with its apartment, as the
// year balance overview reads it.
type BalancePaymentSource struct {
	ApartmentID     string
	ApartmentLabel  string
	OwnerID         string
	Year            int
	OpeningBalance  decimal.Decimal
	MonthlyPayments [monthsInYear]decimal.Decimal
}

// MonthlyChargeSums are the charge sums of each apartment by "YYYYMM" period.
type MonthlyChargeSums map[string]map[string]decimal.Decimal

// CalculatedClosingBalance is the closing balance derived from charge records
// (applyDerivedFigures): opening balance + payments - charges of the year.
func CalculatedClosingBalance(year int, opening decimal.Decimal, payments [monthsInYear]decimal.Decimal, sums map[string]decimal.Decimal) decimal.Decimal {
	charges := make([]decimal.Decimal, monthsInYear)
	for month := range monthsInYear {
		if sum, ok := sums[fmt.Sprintf("%d%02d", year, month+1)]; ok {
			charges[month] = sum
		}
	}
	return opening.Add(dataimport.SumDecimals(payments[:])).Sub(dataimport.SumDecimals(charges))
}

type yearFigures struct{ opening, closing decimal.Decimal }

type apartmentHistory struct {
	label, ownerID string
	years          map[int]yearFigures
	order          []int
}

func (h *apartmentHistory) set(year int, figures yearFigures) {
	if _, ok := h.years[year]; !ok {
		h.order = append(h.order, year)
	}
	h.years[year] = figures
}

func buildHistories(payments []BalancePaymentSource, sums MonthlyChargeSums) []*apartmentHistory {
	histories := []*apartmentHistory{}
	index := map[string]*apartmentHistory{}
	for _, payment := range payments {
		history := index[payment.ApartmentID]
		if history == nil {
			history = &apartmentHistory{label: payment.ApartmentLabel, ownerID: payment.OwnerID, years: map[int]yearFigures{}}
			index[payment.ApartmentID] = history
			histories = append(histories, history)
		}
		history.set(payment.Year, yearFigures{
			opening: payment.OpeningBalance,
			closing: CalculatedClosingBalance(payment.Year, payment.OpeningBalance, payment.MonthlyPayments, sums[payment.ApartmentID]),
		})
	}
	return histories
}

func isOutsideTolerance(difference decimal.Decimal) bool {
	return difference.Abs().GreaterThan(dataimport.WplatyBalanceTolerance)
}

// BuildYearBalanceRows sums one HOA's apartment records per year. A year is
// marked when the records present in it and in the next stored year do not
// carry over; a record is compared only with the same apartment record in
// the next stored year.
func BuildYearBalanceRows(payments []BalancePaymentSource, sums MonthlyChargeSums) []dataimport.YearBalanceSummary {
	histories := buildHistories(payments, sums)
	totals := map[int]yearFigures{}
	years := []int{}
	for _, history := range histories {
		for _, year := range history.order {
			current, ok := totals[year]
			if !ok {
				years = append(years, year)
			}
			figures := history.years[year]
			totals[year] = yearFigures{current.opening.Add(figures.opening), current.closing.Add(figures.closing)}
		}
	}
	slices.Sort(years)

	rows := []dataimport.YearBalanceSummary{}
	for i, year := range years {
		var previous, next *int
		if i > 0 {
			previous = &years[i-1]
		}
		if i+1 < len(years) {
			next = &years[i+1]
		}
		records, carryOver, newOpening := yearRecords(histories, year, previous, next)
		rows = append(rows, dataimport.YearBalanceSummary{
			Year:              year,
			OpeningBalance:    totals[year].opening.StringFixed(2),
			CalculatedClosing: totals[year].closing.StringFixed(2),
			ClosingMismatch:   next != nil && isOutsideTolerance(carryOver),
			Records:           records,
			NewRecordsOpening: newOpening.StringFixed(2),
		})
	}
	return rows
}

func yearRecords(histories []*apartmentHistory, year int, previous, next *int) ([]dataimport.YearRecord, decimal.Decimal, decimal.Decimal) {
	records := []dataimport.YearRecord{}
	carryOver, newOpening := decimal.Zero, decimal.Zero
	for _, history := range histories {
		figures, ok := history.years[year]
		if !ok {
			continue
		}
		record := dataimport.YearRecord{
			ApartmentLabel: history.label,
			OwnerID:        history.ownerID,
			Opening:        figures.opening.StringFixed(2),
			Closing:        figures.closing.StringFixed(2),
			Status:         dataimport.RecordLast,
		}
		if previous != nil {
			_, had := history.years[*previous]
			record.IsNew = !had
		}
		if next != nil {
			record.Status = dataimport.RecordEnded
			if nextFigures, has := history.years[*next]; has {
				difference := figures.closing.Sub(nextFigures.opening)
				record.NextOpening = ptr(nextFigures.opening.StringFixed(2))
				record.Difference = ptr(difference.StringFixed(2))
				record.Status = dataimport.RecordMatch
				if isOutsideTolerance(difference) {
					record.Status = dataimport.RecordMismatch
				}
				carryOver = carryOver.Add(difference)
			}
		}
		if record.IsNew {
			newOpening = newOpening.Add(figures.opening)
		}
		records = append(records, record)
	}
	return records, carryOver, newOpening
}
