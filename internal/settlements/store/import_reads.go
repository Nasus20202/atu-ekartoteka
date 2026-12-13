package store

import (
	"context"
	"fmt"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

// Reads for the settlement PDF import: the apartment candidates a record may
// match, the charges and stored settlements it is checked against, and the
// counts a clean import would remove. All filtering is in the queries.

// CandidatesByExternalID returns the apartment records of a printed external
// apartment ID, for utility records.
func (s *Settlements) CandidatesByExternalID(ctx context.Context, externalID string) ([]settlements.ApartmentCandidate, error) {
	rows, err := New(s.db.Writer()).FindCandidatesByExternalID(ctx, externalID)
	if err != nil {
		return nil, err
	}
	out := make([]settlements.ApartmentCandidate, len(rows))
	for i, r := range rows {
		out[i] = settlements.ApartmentCandidate{
			ID: r.ID, ExternalApartmentID: r.ExternalApartmentId, HomeownersAssociationID: r.HomeownersAssociationId,
			Owner: r.Owner, Address: r.Address, Building: r.Building, Number: r.Number,
			ValidFrom: r.ValidFrom, ValidTo: r.ValidTo,
		}
	}
	return out, nil
}

// CandidatesByAddress returns the apartment records at a printed address, for
// annual records; the street may carry a prefix.
func (s *Settlements) CandidatesByAddress(ctx context.Context, address settlements.ApartmentAddress) ([]settlements.ApartmentCandidate, error) {
	rows, err := New(s.db.Writer()).FindCandidatesByAddress(ctx, FindCandidatesByAddressParams{
		Number: address.Number, Building: address.Building, Street: address.Street,
	})
	if err != nil {
		return nil, err
	}
	out := make([]settlements.ApartmentCandidate, len(rows))
	for i, r := range rows {
		out[i] = settlements.ApartmentCandidate{
			ID: r.ID, ExternalApartmentID: r.ExternalApartmentId, HomeownersAssociationID: r.HomeownersAssociationId,
			Owner: r.Owner, Address: r.Address, Building: r.Building, Number: r.Number,
			ValidFrom: r.ValidFrom, ValidTo: r.ValidTo,
		}
	}
	return out, nil
}

// ApartmentCharges returns the charges of an apartment in the given periods.
func (s *Settlements) ApartmentCharges(ctx context.Context, apartmentID string, periods []string) ([]settlements.ChargeRow, error) {
	if periods == nil {
		periods = []string{}
	}
	rows, err := New(s.db.Writer()).ListApartmentCharges(ctx, ListApartmentChargesParams{ApartmentID: apartmentID, Periods: periods})
	if err != nil {
		return nil, err
	}
	out := make([]settlements.ChargeRow, len(rows))
	for i, r := range rows {
		out[i] = settlements.ChargeRow{Period: r.Period, Description: r.Description, Quantity: r.Quantity, UnitPrice: r.UnitPrice, TotalAmount: r.TotalAmount}
	}
	return out, nil
}

// CommunityCharges returns the charge totals of every description of an
// association in one year, with whether December booked an allocation of it.
func (s *Settlements) CommunityCharges(ctx context.Context, hoaID string, year int) ([]settlements.CommunityCharges, error) {
	q := New(s.db.Writer())
	yearText := fmt.Sprintf("%04d", year)
	totals, err := q.CommunityChargeTotals(ctx, CommunityChargeTotalsParams{
		HoaID: hoaID, YearStart: yearText + "01", YearEnd: yearText + "12",
	})
	if err != nil {
		return nil, err
	}
	allocatedRows, err := q.CommunityAllocatedDescriptions(ctx, CommunityAllocatedDescriptionsParams{HoaID: hoaID, DecemberPeriod: yearText + "12"})
	if err != nil {
		return nil, err
	}
	allocated := map[string]bool{}
	for _, d := range allocatedRows {
		allocated[d] = true
	}
	out := make([]settlements.CommunityCharges, len(totals))
	for i, r := range totals {
		out[i] = settlements.CommunityCharges{Description: r.Description, Total: r.Total, Allocated: allocated[r.Description]}
	}
	return out, nil
}

func replacedArrays(scopes []settlements.ReplacedPeriods, typ settlements.DocumentType, hoaID string) (froms, tos []time.Time) {
	froms, tos = []time.Time{}, []time.Time{}
	for _, scope := range scopes {
		if scope.Type != typ || (hoaID != "" && scope.HomeownersAssociationID != hoaID) {
			continue
		}
		for _, p := range scope.Periods {
			froms = append(froms, settlements.IsoToDate(p.PeriodFrom))
			tos = append(tos, settlements.IsoToDate(p.PeriodTo))
		}
	}
	return froms, tos
}

// OverlappingPeriods returns the stored periods of the apartment that share
// days with the given one, without the record of exactly that period and
// without those a clean import removes.
func (s *Settlements) OverlappingPeriods(ctx context.Context, typ settlements.DocumentType, apartment settlements.ApartmentCandidate, period settlements.StoredPeriod, replaced []settlements.ReplacedPeriods) ([]settlements.StoredPeriod, error) {
	froms, tos := replacedArrays(replaced, typ, apartment.HomeownersAssociationID)
	params := ListOverlappingUtilityPeriodsParams{
		ApartmentID: apartment.ID, PeriodFrom: settlements.IsoToDate(period.PeriodFrom), PeriodTo: settlements.IsoToDate(period.PeriodTo),
		ReplacedFroms: froms, ReplacedTos: tos,
	}
	q := New(s.db.Writer())
	if typ == settlements.DocumentUtility {
		rows, err := q.ListOverlappingUtilityPeriods(ctx, params)
		return periodsOf(rows, err)
	}
	rows, err := q.ListOverlappingAnnualPeriods(ctx, ListOverlappingAnnualPeriodsParams{
		ApartmentID: params.ApartmentID, PeriodFrom: params.PeriodFrom, PeriodTo: params.PeriodTo,
		ReplacedFroms: froms, ReplacedTos: tos,
	})
	return periodsOf(rows, err)
}

func periodsOf[T any](rows []T, err error) ([]settlements.StoredPeriod, error) {
	if err != nil {
		return nil, err
	}
	has := func(r T) (time.Time, time.Time) {
		switch v := any(r).(type) {
		case ListOverlappingUtilityPeriodsRow:
			return v.PeriodFrom, v.PeriodTo
		case ListOverlappingAnnualPeriodsRow:
			return v.PeriodFrom, v.PeriodTo
		}
		return time.Time{}, time.Time{}
	}
	out := make([]settlements.StoredPeriod, len(rows))
	for i, r := range rows {
		from, to := has(r)
		out[i] = settlements.StoredPeriod{PeriodFrom: settlements.DateToIso(from), PeriodTo: settlements.DateToIso(to)}
	}
	return out, nil
}
