// Package store holds the SQL of the payments.
package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	sharedpayments "github.com/nasus20202/atu-ekartoteka/internal/shared/payments"

	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
)

// Payments runs the payment queries.
type Payments struct {
	db *database.DB
}

// NewPayments creates the payment store.
func NewPayments(db *database.DB) *Payments {
	return &Payments{db: db}
}

// ListUserPayments lists the payments from startYear of every apartment of
// the user, grouped by apartment in apartment order, newest year first.
func (s *Payments) ListUserPayments(ctx context.Context, userID string, startYear int) ([]payments.Payment, error) {
	rows, err := New(s.db.Reader(ctx)).ListUserPaymentsFromYear(ctx, ListUserPaymentsFromYearParams{
		UserID: &userID, StartYear: int32(startYear), //nolint:gosec // G115: a calendar year fits int32
	})
	if err != nil {
		return nil, err
	}
	list := make([]payments.Payment, len(rows))
	for i, row := range rows {
		list[i] = toPayment(row)
	}
	return list, nil
}

// FindApartmentPaymentByYear returns the payment of the year when the
// apartment belongs to the user, or nil.
func (s *Payments) FindApartmentPaymentByYear(ctx context.Context, apartmentID, userID string, year int) (*payments.Payment, error) {
	row, err := New(s.db.Reader(ctx)).FindApartmentPaymentByYear(ctx, FindApartmentPaymentByYearParams{
		ApartmentID: apartmentID, UserID: &userID, Year: int32(year), //nolint:gosec // G115: ParsePaymentYear bounds the year to 1900-2100
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	payment := toPayment(ListUserPaymentsFromYearRow(row))
	return &payment, nil
}

// ListApartmentPaymentYears lists the payment years from startYear of an
// apartment of the user, newest first.
func (s *Payments) ListApartmentPaymentYears(ctx context.Context, apartmentID, userID string, startYear int) ([]int, error) {
	rows, err := New(s.db.Reader(ctx)).ListApartmentPaymentYears(ctx, ListApartmentPaymentYearsParams{
		ApartmentID: apartmentID, UserID: &userID, StartYear: int32(startYear), //nolint:gosec // G115: a calendar year fits int32
	})
	if err != nil {
		return nil, err
	}
	years := make([]int, len(rows))
	for i, year := range rows {
		years[i] = int(year)
	}
	return years, nil
}

func toPayment(row ListUserPaymentsFromYearRow) payments.Payment {
	return payments.Payment{
		ID: row.ID, ApartmentID: row.ApartmentId, Year: int(row.Year),
		DateFrom: row.DateFrom, DateTo: row.DateTo,
		OpeningBalance: row.OpeningBalance, OpeningDebt: row.OpeningDebt, OpeningSurplus: row.OpeningSurplus,
		Payments: sharedpayments.Months{
			row.JanuaryPayments, row.FebruaryPayments, row.MarchPayments, row.AprilPayments,
			row.MayPayments, row.JunePayments, row.JulyPayments, row.AugustPayments,
			row.SeptemberPayments, row.OctoberPayments, row.NovemberPayments, row.DecemberPayments,
		},
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

// ListAllApartmentPayments lists every payment of one apartment, newest year
// first, without a window (the admin detail).
func (s *Payments) ListAllApartmentPayments(ctx context.Context, apartmentID string) ([]payments.Payment, error) {
	rows, err := New(s.db.Reader(ctx)).ListAllApartmentPayments(ctx, apartmentID)
	if err != nil {
		return nil, err
	}
	list := make([]payments.Payment, len(rows))
	for i, row := range rows {
		list[i] = toPayment(ListUserPaymentsFromYearRow(row))
	}
	return list, nil
}
