package store

import (
	"context"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/cuid"
	sharedpayments "github.com/nasus20202/atu-ekartoteka/internal/shared/payments"
)

func toImportedPayment(row ListImportPaymentsRow) payments.ImportedPayment {
	paymentValues := [12]decimal.Decimal{
		row.JanuaryPayments, row.FebruaryPayments, row.MarchPayments, row.AprilPayments,
		row.MayPayments, row.JunePayments, row.JulyPayments, row.AugustPayments,
		row.SeptemberPayments, row.OctoberPayments, row.NovemberPayments, row.DecemberPayments,
	}
	chargeValues := [12]decimal.Decimal{
		row.JanuaryCharges, row.FebruaryCharges, row.MarchCharges, row.AprilCharges,
		row.MayCharges, row.JuneCharges, row.JulyCharges, row.AugustCharges,
		row.SeptemberCharges, row.OctoberCharges, row.NovemberCharges, row.DecemberCharges,
	}
	return payments.ImportedPayment{
		ID: row.ID, ApartmentID: row.ApartmentId, Year: int(row.Year),
		DateFrom: row.DateFrom, DateTo: row.DateTo,
		OpeningDebt: row.OpeningDebt, OpeningSurplus: row.OpeningSurplus, OpeningBalance: row.OpeningBalance,
		LegacyClosingBalance: row.ClosingBalance,
		MonthlyPayments:      paymentValues,
		LegacyMonthlyCharges: chargeValues,
	}
}

func withID(id string) string {
	if id == "" {
		return cuid.New()
	}
	return id
}

func importPaymentParams(row payments.ImportedPayment) InsertImportPaymentParams {
	months := row.MonthlyPayments
	charges := row.LegacyMonthlyCharges
	return InsertImportPaymentParams{
		ID: withID(row.ID), ApartmentID: row.ApartmentID, Year: int32(row.Year), //nolint:gosec // a calendar year fits int32
		DateFrom: row.DateFrom, DateTo: row.DateTo,
		OpeningDebt: row.OpeningDebt, OpeningSurplus: row.OpeningSurplus, OpeningBalance: row.OpeningBalance,
		ClosingBalance:  row.LegacyClosingBalance,
		JanuaryPayments: months[0], FebruaryPayments: months[1], MarchPayments: months[2], AprilPayments: months[3],
		MayPayments: months[4], JunePayments: months[5], JulyPayments: months[6], AugustPayments: months[7],
		SeptemberPayments: months[8], OctoberPayments: months[9], NovemberPayments: months[10], DecemberPayments: months[11],
		JanuaryCharges: charges[0], FebruaryCharges: charges[1], MarchCharges: charges[2], AprilCharges: charges[3],
		MayCharges: charges[4], JuneCharges: charges[5], JulyCharges: charges[6], AugustCharges: charges[7],
		SeptemberCharges: charges[8], OctoberCharges: charges[9], NovemberCharges: charges[10], DecemberCharges: charges[11],
	}
}

func updatePaymentParams(row payments.ImportedPayment) UpdateImportPaymentParams {
	insert := importPaymentParams(row)
	return UpdateImportPaymentParams{
		ID: row.ID, DateFrom: insert.DateFrom, DateTo: insert.DateTo,
		OpeningDebt: insert.OpeningDebt, OpeningSurplus: insert.OpeningSurplus,
		OpeningBalance: insert.OpeningBalance, ClosingBalance: insert.ClosingBalance,
		JanuaryPayments: insert.JanuaryPayments, FebruaryPayments: insert.FebruaryPayments,
		MarchPayments: insert.MarchPayments, AprilPayments: insert.AprilPayments,
		MayPayments: insert.MayPayments, JunePayments: insert.JunePayments,
		JulyPayments: insert.JulyPayments, AugustPayments: insert.AugustPayments,
		SeptemberPayments: insert.SeptemberPayments, OctoberPayments: insert.OctoberPayments,
		NovemberPayments: insert.NovemberPayments, DecemberPayments: insert.DecemberPayments,
		JanuaryCharges: insert.JanuaryCharges, FebruaryCharges: insert.FebruaryCharges,
		MarchCharges: insert.MarchCharges, AprilCharges: insert.AprilCharges,
		MayCharges: insert.MayCharges, JuneCharges: insert.JuneCharges,
		JulyCharges: insert.JulyCharges, AugustCharges: insert.AugustCharges,
		SeptemberCharges: insert.SeptemberCharges, OctoberCharges: insert.OctoberCharges,
		NovemberCharges: insert.NovemberCharges, DecemberCharges: insert.DecemberCharges,
	}
}

// ListImportPayments lists payments by apartment and year on q.
func (s *Payments) ListImportPayments(ctx context.Context, q database.Querier, apartmentIDs []string, years []int32) ([]payments.ImportedPayment, error) {
	rows, err := New(q).ListImportPayments(ctx, ListImportPaymentsParams{ApartmentIds: apartmentIDs, Years: years})
	if err != nil {
		return nil, err
	}
	list := make([]payments.ImportedPayment, len(rows))
	for i, row := range rows {
		list[i] = toImportedPayment(row)
	}
	return list, nil
}

// CreateImportPayments inserts payment rows on q in pipelined batches,
// skipping duplicates.
func (s *Payments) CreateImportPayments(ctx context.Context, q database.Querier, rows []payments.ImportedPayment) error {
	argSets := make([][]any, len(rows))
	for i, row := range rows {
		p := importPaymentParams(row)
		argSets[i] = []any{
			p.ID, p.ApartmentID, p.Year, p.DateFrom, p.DateTo,
			p.OpeningDebt, p.OpeningSurplus, p.OpeningBalance, p.ClosingBalance,
			p.JanuaryPayments, p.FebruaryPayments, p.MarchPayments, p.AprilPayments,
			p.MayPayments, p.JunePayments, p.JulyPayments, p.AugustPayments,
			p.SeptemberPayments, p.OctoberPayments, p.NovemberPayments, p.DecemberPayments,
			p.JanuaryCharges, p.FebruaryCharges, p.MarchCharges, p.AprilCharges,
			p.MayCharges, p.JuneCharges, p.JulyCharges, p.AugustCharges,
			p.SeptemberCharges, p.OctoberCharges, p.NovemberCharges, p.DecemberCharges,
		}
	}
	return database.ExecBatched(ctx, q, insertImportPayment, argSets)
}

// UpdateImportPayment rewrites one payment row on q.
func (s *Payments) UpdateImportPayment(ctx context.Context, q database.Querier, row payments.ImportedPayment) error {
	return New(q).UpdateImportPayment(ctx, updatePaymentParams(row))
}

// DeleteHoaPayments deletes every payment of an association on q (clean import).
func (s *Payments) DeleteHoaPayments(ctx context.Context, q database.Querier, hoaID string) (int64, error) {
	return New(q).DeleteHoaPayments(ctx, hoaID)
}

// ListPreviousYearPayments lists stored payments for the given apartments
// and years on q; the caller keeps the complete ones.
func (s *Payments) ListPreviousYearPayments(ctx context.Context, q database.Querier, queries []payments.PreviousYearQuery) ([]payments.PreviousYearPayment, error) {
	if len(queries) == 0 {
		return []payments.PreviousYearPayment{}, nil
	}
	apartmentIDs := make([]string, len(queries))
	years := make([]int32, len(queries))
	for i, query := range queries {
		apartmentIDs[i] = query.ApartmentID
		years[i] = int32(query.Year) //nolint:gosec // a calendar year fits int32
	}
	rows, err := New(q).ListPreviousYearPayments(ctx, ListPreviousYearPaymentsParams{ApartmentIds: apartmentIDs, Years: years})
	if err != nil {
		return nil, err
	}
	list := make([]payments.PreviousYearPayment, len(rows))
	for i, row := range rows {
		list[i] = payments.PreviousYearPayment{
			ApartmentID: row.ApartmentId, Year: int(row.Year), DateTo: row.DateTo,
			OpeningBalance: row.OpeningBalance, ClosingBalance: row.ClosingBalance,
			MonthlyPayments: sharedpayments.Months{
				row.JanuaryPayments, row.FebruaryPayments, row.MarchPayments, row.AprilPayments,
				row.MayPayments, row.JunePayments, row.JulyPayments, row.AugustPayments,
				row.SeptemberPayments, row.OctoberPayments, row.NovemberPayments, row.DecemberPayments,
			},
		}
	}
	return list, nil
}

// ListStoredPaymentsByHoa lists every payment of an association with the
// legacy keys of its apartment, oldest apartment and year first, for the
// on-demand database validation.
func (s *Payments) ListStoredPaymentsByHoa(ctx context.Context, hoaID string) ([]payments.StoredPayment, error) {
	rows, err := New(s.db.Writer()).ListStoredPaymentsByHoa(ctx, hoaID)
	if err != nil {
		return nil, err
	}
	list := make([]payments.StoredPayment, len(rows))
	for i, row := range rows {
		list[i] = payments.StoredPayment{
			ImportedPayment: payments.ImportedPayment{
				ID: row.ID, ApartmentID: row.ApartmentId, Year: int(row.Year),
				DateFrom: row.DateFrom, DateTo: row.DateTo,
				OpeningDebt: row.OpeningDebt, OpeningSurplus: row.OpeningSurplus, OpeningBalance: row.OpeningBalance,
				LegacyClosingBalance: row.ClosingBalance,
				MonthlyPayments: sharedpayments.Months{
					row.JanuaryPayments, row.FebruaryPayments, row.MarchPayments, row.AprilPayments,
					row.MayPayments, row.JunePayments, row.JulyPayments, row.AugustPayments,
					row.SeptemberPayments, row.OctoberPayments, row.NovemberPayments, row.DecemberPayments,
				},
				LegacyMonthlyCharges: sharedpayments.Months{
					row.JanuaryCharges, row.FebruaryCharges, row.MarchCharges, row.AprilCharges,
					row.MayCharges, row.JuneCharges, row.JulyCharges, row.AugustCharges,
					row.SeptemberCharges, row.OctoberCharges, row.NovemberCharges, row.DecemberCharges,
				},
			},
			ExternalOwnerID:     row.ExternalOwnerId,
			ExternalApartmentID: row.ExternalApartmentId,
		}
	}
	return list, nil
}
