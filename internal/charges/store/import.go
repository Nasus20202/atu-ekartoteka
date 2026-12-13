package store

import (
	"context"

	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/cuid"
)

func withID(id string) string {
	if id == "" {
		return cuid.New()
	}
	return id
}

// ListImportCharges lists charges by apartment, period and line number on q.
func (s *Charges) ListImportCharges(ctx context.Context, q database.Querier, apartmentIDs, periods []string, lineNos []int32) ([]charges.Charge, error) {
	rows, err := New(q).ListImportCharges(ctx, ListImportChargesParams{
		ApartmentIds: apartmentIDs, Periods: periods, LineNos: lineNos,
	})
	if err != nil {
		return nil, err
	}
	list := make([]charges.Charge, len(rows))
	for i, row := range rows {
		list[i] = charges.Charge{
			ID: row.ID, ExternalLineNo: int(row.ExternalLineNo), ApartmentID: row.ApartmentId,
			DateFrom: row.DateFrom, DateTo: row.DateTo, Period: row.Period, Description: row.Description,
			Quantity: row.Quantity, Unit: row.Unit, UnitPrice: row.UnitPrice, TotalAmount: row.TotalAmount,
			CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		}
	}
	return list, nil
}

// CreateImportCharges inserts charge lines on q in pipelined batches,
// skipping duplicates.
func (s *Charges) CreateImportCharges(ctx context.Context, q database.Querier, rows []charges.Charge) error {
	argSets := make([][]any, len(rows))
	for i, row := range rows {
		argSets[i] = []any{
			withID(row.ID), int32(row.ExternalLineNo), row.ApartmentID, //nolint:gosec // file line numbers fit int32 after the conversion check
			row.DateFrom, row.DateTo, row.Period, row.Description,
			row.Quantity, row.Unit, row.UnitPrice, row.TotalAmount,
		}
	}
	return database.ExecBatched(ctx, q, insertImportCharge, argSets)
}

// UpdateImportCharge rewrites one charge line on q.
func (s *Charges) UpdateImportCharge(ctx context.Context, q database.Querier, row charges.Charge) error {
	return New(q).UpdateImportCharge(ctx, UpdateImportChargeParams{
		ID: row.ID, DateFrom: row.DateFrom, DateTo: row.DateTo, Description: row.Description,
		Quantity: row.Quantity, Unit: row.Unit, UnitPrice: row.UnitPrice, TotalAmount: row.TotalAmount,
	})
}

// ListChargesForPairs lists the charges of the given apartments and periods
// on q; the caller keeps the ones whose line is not in the file.
func (s *Charges) ListChargesForPairs(ctx context.Context, q database.Querier, apartmentIDs, periods []string) ([]charges.Charge, error) {
	rows, err := New(q).ListChargesForPairs(ctx, ListChargesForPairsParams{ApartmentIds: apartmentIDs, Periods: periods})
	if err != nil {
		return nil, err
	}
	list := make([]charges.Charge, len(rows))
	for i, row := range rows {
		list[i] = charges.Charge{
			ID: row.ID, ExternalLineNo: int(row.ExternalLineNo), ApartmentID: row.ApartmentId,
			DateFrom: row.DateFrom, DateTo: row.DateTo, Period: row.Period, Description: row.Description,
			Quantity: row.Quantity, Unit: row.Unit, UnitPrice: row.UnitPrice, TotalAmount: row.TotalAmount,
			CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		}
	}
	return list, nil
}

// DeleteChargesByIDs deletes charge lines on q.
func (s *Charges) DeleteChargesByIDs(ctx context.Context, q database.Querier, ids []string) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	return New(q).DeleteChargesByIDs(ctx, ids)
}

// DeleteHoaCharges deletes every charge of an association on q (clean import).
func (s *Charges) DeleteHoaCharges(ctx context.Context, q database.Querier, hoaID string) (int64, error) {
	return New(q).DeleteHoaCharges(ctx, hoaID)
}

// ListStoredChargesByHoa lists every charge of an association with the legacy
// keys of its apartment, for the on-demand database validation.
func (s *Charges) ListStoredChargesByHoa(ctx context.Context, hoaID string) ([]charges.StoredCharge, error) {
	rows, err := New(s.db.Writer()).ListStoredChargesByHoa(ctx, hoaID)
	if err != nil {
		return nil, err
	}
	list := make([]charges.StoredCharge, len(rows))
	for i, row := range rows {
		list[i] = charges.StoredCharge{
			Charge: charges.Charge{
				ID: row.ID, ExternalLineNo: int(row.ExternalLineNo), ApartmentID: row.ApartmentId,
				DateFrom: row.DateFrom, DateTo: row.DateTo, Period: row.Period, Description: row.Description,
				Quantity: row.Quantity, Unit: row.Unit, UnitPrice: row.UnitPrice, TotalAmount: row.TotalAmount,
				CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
			},
			ExternalOwnerID: row.ExternalOwnerId, ExternalApartmentID: row.ExternalApartmentId,
		}
	}
	return list, nil
}

func toNotification(row ChargeNotification) charges.Notification {
	return charges.Notification{
		ID: row.ID, LineNo: int(row.LineNo), ApartmentID: row.ApartmentId, Description: row.Description,
		Quantity: row.Quantity, Unit: row.Unit, UnitPrice: row.UnitPrice, TotalAmount: row.TotalAmount,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

// ListImportNotifications lists the notification lines of an association on q.
func (s *Charges) ListImportNotifications(ctx context.Context, q database.Querier, hoaID string) ([]charges.Notification, error) {
	rows, err := New(q).ListImportNotifications(ctx, hoaID)
	if err != nil {
		return nil, err
	}
	list := make([]charges.Notification, len(rows))
	for i, row := range rows {
		list[i] = toNotification(row)
	}
	return list, nil
}

// CreateImportNotifications inserts notification lines on q in pipelined
// batches, skipping duplicates.
func (s *Charges) CreateImportNotifications(ctx context.Context, q database.Querier, rows []charges.Notification) error {
	argSets := make([][]any, len(rows))
	for i, row := range rows {
		argSets[i] = []any{
			withID(row.ID), int32(row.LineNo), row.ApartmentID, //nolint:gosec // file line numbers fit int32 after the conversion check
			row.Description, row.Quantity, row.Unit, row.UnitPrice, row.TotalAmount,
		}
	}
	return database.ExecBatched(ctx, q, insertImportNotification, argSets)
}

// UpdateImportNotification rewrites one notification line on q.
func (s *Charges) UpdateImportNotification(ctx context.Context, q database.Querier, row charges.Notification) error {
	return New(q).UpdateImportNotification(ctx, UpdateImportNotificationParams{
		ID: row.ID, Description: row.Description, Quantity: row.Quantity, Unit: row.Unit,
		UnitPrice: row.UnitPrice, TotalAmount: row.TotalAmount,
	})
}

// DeleteNotificationsByIDs deletes notification lines on q.
func (s *Charges) DeleteNotificationsByIDs(ctx context.Context, q database.Querier, ids []string) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	return New(q).DeleteNotificationsByIDs(ctx, ids)
}

// DeleteHoaNotifications deletes every notification of an association on q (clean import).
func (s *Charges) DeleteHoaNotifications(ctx context.Context, q database.Querier, hoaID string) (int64, error) {
	return New(q).DeleteHoaNotifications(ctx, hoaID)
}

// MonthlyChargeSumsOn sums charge lines per apartment and period on q.
func (s *Charges) MonthlyChargeSumsOn(ctx context.Context, q database.Querier, apartmentIDs []string, fromPeriod string, toPeriod *string) (payments.MonthlyChargeSums, error) {
	sums := payments.MonthlyChargeSums{}
	if len(apartmentIDs) == 0 {
		return sums, nil
	}
	rows, err := New(q).MonthlyChargeSums(ctx, MonthlyChargeSumsParams{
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
