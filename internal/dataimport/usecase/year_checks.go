package usecase

import (
	"context"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/parse"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/pipeline"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/validate"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
)

// crossYearWarnings warns when a year's opening balance differs from the
// closing balance stored from the files for the previous complete year.
func (s *Service) crossYearWarnings(ctx context.Context, q database.Querier, apartmentMap map[string]string, entries []parse.PaymentEntry) ([]dataimport.ImportWarning, error) {
	yearEntries := pipeline.YearEntries(entries)
	keys := validate.PreviousYearKeys(apartmentMap, yearEntries)
	if len(keys) == 0 {
		return []dataimport.ImportWarning{}, nil
	}
	queries := make([]payments.PreviousYearQuery, len(keys))
	for i, key := range keys {
		queries[i] = payments.PreviousYearQuery{
			ApartmentID: key.ApartmentID, Year: key.Year, DateToFrom: validate.FullYearEndThreshold(key.Year),
		}
	}
	rows, err := s.Payments.ListPreviousYearPayments(ctx, q, queries)
	if err != nil {
		return nil, err
	}
	wanted := make(map[validate.PaymentKey]bool, len(keys))
	for _, key := range keys {
		wanted[key] = true
	}
	stored := map[validate.PaymentKey]validate.StoredYearEnd{}
	for _, row := range rows {
		key := validate.PaymentKey{ApartmentID: row.ApartmentID, Year: row.Year}
		if wanted[key] {
			stored[key] = validate.StoredYearEnd{
				LegacyClosingBalance: row.ClosingBalance, DateTo: row.DateTo,
			}
		}
	}
	return validate.CrossYearBalances(apartmentMap, yearEntries, stored), nil
}

// driftWarnings warns when a year's opening balance differs from the closing
// balance derived from charge records for the previous complete year.
func (s *Service) driftWarnings(ctx context.Context, q database.Querier, apartmentMap map[string]string, entries []parse.PaymentEntry) ([]dataimport.ImportWarning, error) {
	targets, queries := pipeline.DriftTargets(apartmentMap, pipeline.YearEntries(entries))
	if len(targets) == 0 {
		return []dataimport.ImportWarning{}, nil
	}
	paymentQueries := make([]payments.PreviousYearQuery, len(queries))
	for i, query := range queries {
		paymentQueries[i] = payments.PreviousYearQuery{
			ApartmentID: query.ApartmentID, Year: query.Year, DateToFrom: query.DateToFrom,
		}
	}
	rows, err := s.Payments.ListPreviousYearPayments(ctx, q, paymentQueries)
	if err != nil {
		return nil, err
	}
	complete := completePrevious(rows, queries)
	previous := make([]pipeline.PreviousPayment, len(complete))
	apartmentIDs := map[string]bool{}
	for i, row := range complete {
		previous[i] = pipeline.PreviousPayment{
			ApartmentID: row.ApartmentID, Year: row.Year,
			OpeningBalance:  row.OpeningBalance,
			MonthlyPayments: monthsArray(row.MonthlyPayments),
		}
		apartmentIDs[row.ApartmentID] = true
	}
	from, to, ok := pipeline.ChargeSumsRange(previous)
	if !ok {
		return []dataimport.ImportWarning{}, nil
	}
	sums, err := s.Charges.MonthlyChargeSumsOn(ctx, q, keysOf(apartmentIDs), from, &to)
	if err != nil {
		return nil, err
	}
	legacySums := validate.MonthlyChargeSums{}
	for apartmentID, byPeriod := range sums {
		converted := map[string]decimal.Decimal{}
		for period, total := range byPeriod {
			converted[period] = total
		}
		legacySums[apartmentID] = converted
	}
	return pipeline.BalanceDriftWarnings(targets, previous, legacySums), nil
}

// completePrevious keeps the rows that answer one of the queries and whose
// period ends a complete year.
func completePrevious(rows []payments.PreviousYearPayment, queries []pipeline.PreviousYearQuery) []payments.PreviousYearPayment {
	wanted := make(map[string]bool, len(queries))
	for _, query := range queries {
		wanted[paymentKey(query.ApartmentID, query.Year)] = true
	}
	complete := []payments.PreviousYearPayment{}
	for _, row := range rows {
		if wanted[paymentKey(row.ApartmentID, row.Year)] && validate.CoversFullYear(row.DateTo, row.Year) {
			complete = append(complete, row)
		}
	}
	return complete
}
