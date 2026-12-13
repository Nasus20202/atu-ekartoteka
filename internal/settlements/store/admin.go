package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

// Admin methods read the settlements of one apartment record without a user
// scope and without a history window, for callers that already required
// admin access.

// ListAdminUtilityPeriods lists the utility periods of an apartment, newest first.
func (s *Settlements) ListAdminUtilityPeriods(ctx context.Context, apartmentID string) ([]settlements.PeriodDTO, error) {
	rows, err := New(s.db.Reader(ctx)).ListAdminUtilityPeriods(ctx, apartmentID)
	if err != nil {
		return nil, err
	}
	periods := make([]settlements.PeriodDTO, len(rows))
	for i, row := range rows {
		periods[i] = settlements.ToPeriodDTO(row.ID, row.PeriodFrom, row.PeriodTo)
	}
	return periods, nil
}

// ListAdminAnnualPeriods lists the annual periods of an apartment, newest first.
func (s *Settlements) ListAdminAnnualPeriods(ctx context.Context, apartmentID string) ([]settlements.PeriodDTO, error) {
	rows, err := New(s.db.Reader(ctx)).ListAdminAnnualPeriods(ctx, apartmentID)
	if err != nil {
		return nil, err
	}
	periods := make([]settlements.PeriodDTO, len(rows))
	for i, row := range rows {
		periods[i] = settlements.ToPeriodDTO(row.ID, row.PeriodFrom, row.PeriodTo)
	}
	return periods, nil
}

// FindAdminUtilitySettlement returns one utility settlement of the apartment
// with its lines, readings and sums, or nil.
func (s *Settlements) FindAdminUtilitySettlement(ctx context.Context, apartmentID, id string) (*UtilitySettlement, error) {
	q := New(s.db.Reader(ctx))
	row, err := q.FindAdminUtilitySettlement(ctx, FindAdminUtilitySettlementParams{ApartmentID: apartmentID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	lines, err := q.ListUtilityLines(ctx, id)
	if err != nil {
		return nil, err
	}
	readings, err := q.ListUtilitySettlementReadings(ctx, id)
	if err != nil {
		return nil, err
	}
	kindRows, err := q.UtilityKindSums(ctx, id)
	if err != nil {
		return nil, err
	}
	codeRows, err := q.UtilityCodeSums(ctx, id)
	if err != nil {
		return nil, err
	}
	return &UtilitySettlement{
		Settlement: settlements.StoredSettlement{
			ID: row.ID, PeriodFrom: row.PeriodFrom, PeriodTo: row.PeriodTo, IssuedOn: row.IssuedOn,
			PrintedOwner: row.PrintedOwner, SourceFileName: row.SourceFileName, TotalAmount: row.TotalAmount,
		},
		Lines: toLines(lines), Readings: toReadings(readings),
		CodeSums: toCodeSums(codeRows), KindSums: toKindSums(kindRows),
	}, nil
}

// FindAdminAnnualSettlement returns one annual settlement of the apartment
// with its items, or nil.
func (s *Settlements) FindAdminAnnualSettlement(ctx context.Context, apartmentID, id string) (*AnnualSettlement, error) {
	q := New(s.db.Reader(ctx))
	row, err := q.FindAdminAnnualSettlement(ctx, FindAdminAnnualSettlementParams{ApartmentID: apartmentID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	items, err := q.ListAnnualItems(ctx, id)
	if err != nil {
		return nil, err
	}
	storedItems := make([]settlements.StoredAnnualItem, len(items))
	for i, item := range items {
		storedItems[i] = settlements.StoredAnnualItem{
			ID: item.ID, Title: item.Title, BasisDescription: item.BasisDescription,
			PeriodFrom: item.PeriodFrom, PeriodTo: item.PeriodTo,
			CommunityAmount: item.CommunityAmount, FlatBasis: item.FlatBasis,
			CommunityBasis: item.CommunityBasis, Coefficient: item.Coefficient, Amount: item.Amount,
		}
	}
	return &AnnualSettlement{
		Settlement: settlements.StoredSettlement{
			ID: row.ID, PeriodFrom: row.PeriodFrom, PeriodTo: row.PeriodTo, IssuedOn: row.IssuedOn,
			PrintedOwner: row.PrintedOwner, SourceFileName: row.SourceFileName, TotalAmount: row.TotalAmount,
		},
		Items: storedItems,
	}, nil
}

// ListAdminMeterReadings lists the readings of every utility settlement of
// the apartment, narrowed and ordered as the query asks.
func (s *Settlements) ListAdminMeterReadings(ctx context.Context, apartmentID string, query settlements.ReadingsQuery) ([]MeterReading, error) {
	rows, err := New(s.db.Reader(ctx)).ListAdminMeterReadings(ctx, ListAdminMeterReadingsParams{
		ApartmentID: apartmentID, Device: query.Meter,
		SortKey: query.Sort.Key, SortDirection: string(query.Sort.Direction),
	})
	if err != nil {
		return nil, err
	}
	readings := make([]MeterReading, len(rows))
	for i, row := range rows {
		codes := row.Codes
		if codes == nil {
			codes = []string{}
		}
		readings[i] = MeterReading{
			Reading: settlements.StoredMeterReading{
				ID: row.ID, Device: row.Device, SerialNumber: row.SerialNumber, Label: row.Label,
				Unit: row.Unit, StartDate: row.StartDate, StartValue: row.StartValue,
				EndDate: row.EndDate, EndValue: row.EndValue, Consumption: row.Consumption,
			},
			Codes: codes,
		}
	}
	return readings, nil
}

// ListAdminMeterOptions lists every meter with a reading of the apartment.
func (s *Settlements) ListAdminMeterOptions(ctx context.Context, apartmentID string) ([]settlements.MeterOptionDTO, error) {
	rows, err := New(s.db.Reader(ctx)).ListAdminMeterOptions(ctx, apartmentID)
	if err != nil {
		return nil, err
	}
	options := make([]settlements.MeterOptionDTO, len(rows))
	for i, row := range rows {
		label := row.Label
		if label == "" {
			label = row.Device
		}
		options[i] = settlements.MeterOptionDTO{Device: row.Device, Label: label}
	}
	return options, nil
}
