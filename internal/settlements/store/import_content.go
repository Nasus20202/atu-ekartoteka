package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

// MeterHistory returns the stored readings the new ones must agree with:
// those of the same meter that meet them on a date, and those stored for
// another apartment. The record being replaced, and those a clean import
// removes, are left out.
func (s *Settlements) MeterHistory(ctx context.Context, readings []settlements.MeterRow, apartment settlements.ApartmentCandidate, period settlements.StoredPeriod, replaced []settlements.ReplacedPeriods) ([]settlements.StoredReading, error) {
	if len(readings) == 0 {
		return []settlements.StoredReading{}, nil
	}
	hoas, froms, tos := []string{}, []time.Time{}, []time.Time{}
	for _, scope := range replaced {
		if scope.Type != settlements.DocumentUtility {
			continue
		}
		for _, p := range scope.Periods {
			hoas = append(hoas, scope.HomeownersAssociationID)
			froms = append(froms, settlements.IsoToDate(p.PeriodFrom))
			tos = append(tos, settlements.IsoToDate(p.PeriodTo))
		}
	}
	serials, starts, ends := make([]string, len(readings)), make([]time.Time, len(readings)), make([]time.Time, len(readings))
	for i, r := range readings {
		serials[i], starts[i], ends[i] = r.SerialNumber, settlements.IsoToDate(r.StartDate), settlements.IsoToDate(r.EndDate)
	}
	rows, err := New(s.db.Writer()).ListMeterHistory(ctx, ListMeterHistoryParams{
		ApartmentID: apartment.ID, PeriodFrom: settlements.IsoToDate(period.PeriodFrom), PeriodTo: settlements.IsoToDate(period.PeriodTo),
		ReplacedHoas: hoas, ReplacedFroms: froms, ReplacedTos: tos,
		Serials: serials, Starts: starts, Ends: ends, ExternalID: apartment.ExternalApartmentID,
	})
	if err != nil {
		return nil, err
	}
	out := make([]settlements.StoredReading, len(rows))
	for i, r := range rows {
		out[i] = settlements.StoredReading{
			SerialNumber: r.SerialNumber, ExternalApartmentID: r.ExternalApartmentId,
			StartDate: settlements.DateToIso(r.StartDate), StartValue: r.StartValue,
			EndDate: settlements.DateToIso(r.EndDate), EndValue: r.EndValue,
		}
	}
	return out, nil
}

// StoredUtilityContent returns the stored utility settlement of the period as
// comparable content, or nil when there is none.
func (s *Settlements) StoredUtilityContent(ctx context.Context, apartmentID string, period settlements.StoredPeriod) (*settlements.UtilityContent, error) {
	q := New(s.db.Writer())
	row, err := q.FindUtilitySettlementByPeriod(ctx, FindUtilitySettlementByPeriodParams{
		ApartmentID: apartmentID, PeriodFrom: settlements.IsoToDate(period.PeriodFrom), PeriodTo: settlements.IsoToDate(period.PeriodTo),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	lines, err := q.ListUtilityLines(ctx, row.ID)
	if err != nil {
		return nil, err
	}
	summaries, err := q.ListUtilitySummaries(ctx, row.ID)
	if err != nil {
		return nil, err
	}
	readings, err := q.ListUtilitySettlementReadings(ctx, row.ID)
	if err != nil {
		return nil, err
	}
	content := settlements.UtilityContent{
		PrintedOwner: row.PrintedOwner, PeriodFrom: settlements.DateToIso(row.PeriodFrom), PeriodTo: settlements.DateToIso(row.PeriodTo),
		TotalAmount: row.TotalAmount,
		Lines:       make([]settlements.UtilityLine, len(lines)),
		Summaries:   make([]settlements.UtilitySummaryRow, len(summaries)),
		Readings:    make([]settlements.MeterRow, len(readings)),
	}
	for i, l := range lines {
		content.Lines[i] = settlements.UtilityLine{
			Kind: settlements.LineKind(string(l.Kind)), Description: l.Description,
			DateFrom: settlements.DateToIso(l.DateFrom), DateTo: settlements.DateToIso(l.DateTo),
			Quantity: l.Quantity, UnitPrice: l.UnitPrice, Amount: l.Amount,
		}
	}
	for i, sum := range summaries {
		content.Summaries[i] = settlements.UtilitySummaryRow{
			Code: sum.Code, Consumption: sum.Consumption, AdvanceQuantity: sum.AdvanceQuantity,
			Difference: sum.Difference, Amount: sum.Amount,
		}
	}
	for i, r := range readings {
		content.Readings[i] = settlements.MeterRow{
			Device: r.Device, SerialNumber: r.SerialNumber, Label: r.Label, Unit: r.Unit,
			StartDate: settlements.DateToIso(r.StartDate), StartValue: r.StartValue,
			EndDate: settlements.DateToIso(r.EndDate), EndValue: r.EndValue, Consumption: r.Consumption,
		}
	}
	return &content, nil
}

// StoredAnnualContent returns the stored annual settlement of the period as
// comparable content, or nil when there is none.
func (s *Settlements) StoredAnnualContent(ctx context.Context, apartmentID string, period settlements.StoredPeriod) (*settlements.AnnualContent, error) {
	q := New(s.db.Writer())
	row, err := q.FindAnnualSettlementByPeriod(ctx, FindAnnualSettlementByPeriodParams{
		ApartmentID: apartmentID, PeriodFrom: settlements.IsoToDate(period.PeriodFrom), PeriodTo: settlements.IsoToDate(period.PeriodTo),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	items, err := q.ListAnnualItems(ctx, row.ID)
	if err != nil {
		return nil, err
	}
	content := settlements.AnnualContent{
		PrintedOwner: row.PrintedOwner, PeriodFrom: settlements.DateToIso(row.PeriodFrom), PeriodTo: settlements.DateToIso(row.PeriodTo),
		TotalAmount: row.TotalAmount, Items: make([]settlements.AnnualItem, len(items)),
	}
	for i, item := range items {
		content.Items[i] = settlements.AnnualItem{
			Title: item.Title, BasisDescription: item.BasisDescription,
			PeriodFrom: settlements.DateToIso(item.PeriodFrom), PeriodTo: settlements.DateToIso(item.PeriodTo),
			CommunityAmount: item.CommunityAmount, FlatBasis: item.FlatBasis, CommunityBasis: item.CommunityBasis,
			Coefficient: item.Coefficient, Amount: item.Amount,
		}
	}
	return &content, nil
}

// CountReplaced counts the stored settlements a clean import of these periods
// would remove.
func (s *Settlements) CountReplaced(ctx context.Context, scopes []settlements.ReplacedPeriods) (int, error) {
	q := New(s.db.Writer())
	total := int64(0)
	for _, scope := range scopes {
		froms, tos := []time.Time{}, []time.Time{}
		for _, p := range scope.Periods {
			froms = append(froms, settlements.IsoToDate(p.PeriodFrom))
			tos = append(tos, settlements.IsoToDate(p.PeriodTo))
		}
		var err error
		var count int64
		if scope.Type == settlements.DocumentUtility {
			count, err = q.CountUtilityReplaced(ctx, CountUtilityReplacedParams{HoaID: scope.HomeownersAssociationID, Froms: froms, Tos: tos})
		} else {
			count, err = q.CountAnnualReplaced(ctx, CountAnnualReplacedParams{HoaID: scope.HomeownersAssociationID, Froms: froms, Tos: tos})
		}
		if err != nil {
			return 0, err
		}
		total += count
	}
	return int(total), nil
}
