// Package store holds the SQL of the charges.
package store

import (
	"context"

	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
)

// Charges runs the charge queries.
type Charges struct {
	db *database.DB
}

// NewCharges creates the charge store.
func NewCharges(db *database.DB) *Charges {
	return &Charges{db: db}
}

// TotalsByPeriod counts the charge lines and sums their totals per period
// across the user's apartments; periods without charges are absent.
func (s *Charges) TotalsByPeriod(ctx context.Context, userID, fromPeriod string, periods []string) (charges.TotalsByPeriod, error) {
	rows, err := New(s.db.Reader(ctx)).ChargeTotalsByPeriod(ctx, ChargeTotalsByPeriodParams{
		UserID: &userID, FromPeriod: fromPeriod, Periods: periods,
	})
	if err != nil {
		return nil, err
	}
	totals := charges.TotalsByPeriod{}
	for _, row := range rows {
		totals[row.Period] = charges.PeriodTotal{Count: int(row.LineCount), Total: row.TotalAmount}
	}
	return totals, nil
}

// MonthlyChargeSums sums the charge lines per apartment and period in one
// grouped query. A nil toPeriod keeps every period from fromPeriod.
func (s *Charges) MonthlyChargeSums(ctx context.Context, apartmentIDs []string, fromPeriod string, toPeriod *string) (payments.MonthlyChargeSums, error) {
	sums := payments.MonthlyChargeSums{}
	if len(apartmentIDs) == 0 {
		return sums, nil
	}
	rows, err := New(s.db.Reader(ctx)).MonthlyChargeSums(ctx, MonthlyChargeSumsParams{
		ApartmentIds: apartmentIDs, FromPeriod: fromPeriod, ToPeriod: toPeriod,
	})
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		byPeriod := sums[row.ApartmentId]
		if byPeriod == nil {
			byPeriod = payments.ChargeSumsByPeriod{}
			sums[row.ApartmentId] = byPeriod
		}
		byPeriod[row.Period] = row.TotalAmount
	}
	return sums, nil
}

// ListUserCharges lists the charges of all the user's apartments in the
// window, grouped by apartment in apartment order, newest period first.
func (s *Charges) ListUserCharges(ctx context.Context, userID, fromPeriod, toPeriod string) ([]charges.Charge, error) {
	rows, err := New(s.db.Reader(ctx)).ListUserChargesInWindow(ctx, ListUserChargesInWindowParams{
		UserID: &userID, FromPeriod: fromPeriod, ToPeriod: toPeriod,
	})
	return toCharges(rows), err
}

// ListApartmentCharges lists the charges of one apartment in the window,
// newest period first.
func (s *Charges) ListApartmentCharges(ctx context.Context, apartmentID, fromPeriod, toPeriod string) ([]charges.Charge, error) {
	rows, err := New(s.db.Reader(ctx)).ListApartmentChargesInWindow(ctx, ListApartmentChargesInWindowParams{
		ApartmentID: apartmentID, FromPeriod: fromPeriod, ToPeriod: toPeriod,
	})
	return toCharges(rows), err
}

func toCharges(rows []Charge) []charges.Charge {
	list := make([]charges.Charge, len(rows))
	for i, row := range rows {
		list[i] = charges.Charge{
			ID: row.ID, ExternalLineNo: int(row.ExternalLineNo), ApartmentID: row.ApartmentId,
			DateFrom: row.DateFrom, DateTo: row.DateTo, Period: row.Period, Description: row.Description,
			Quantity: row.Quantity, Unit: row.Unit, UnitPrice: row.UnitPrice, TotalAmount: row.TotalAmount,
			CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		}
	}
	return list
}

// ListAllApartmentCharges lists every charge of one apartment, newest period
// first, without a window (the admin detail).
func (s *Charges) ListAllApartmentCharges(ctx context.Context, apartmentID string) ([]charges.Charge, error) {
	rows, err := New(s.db.Reader(ctx)).ListAllApartmentCharges(ctx, apartmentID)
	return toCharges(rows), err
}
