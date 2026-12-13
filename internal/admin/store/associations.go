package store

import (
	"context"
	"slices"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/admin"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

// AssociationStatsSource reads the per-association groups the statistics rows
// are built from: the database groups per association or per apartment, and
// the rows combine the apartment groups per association.
func (s *Stats) AssociationStatsSource(ctx context.Context) (admin.AssociationStatsSource, error) {
	s.mu.Lock()
	if s.associationsCached && time.Since(s.associationsAt) < statsCacheTTL {
		cached := cloneAssociationSource(s.associationsCache)
		s.mu.Unlock()
		return cached, nil
	}
	s.mu.Unlock()
	q := New(s.db.Reader(ctx))
	// The eight groupings are independent reads; run them concurrently.
	var associations []ListAssociationsForStatsRow
	var apartmentCounts []ApartmentCountsByHoaRow
	var owners []ListApartmentOwnersRow
	var charges []ChargeCountsByApartmentRow
	var notifications []NotificationCountsByApartmentRow
	var payments []PaymentCountsByApartmentRow
	var utility []UtilitySettlementCountsByApartmentRow
	var annual []AnnualSettlementCountsByApartmentRow
	err := sharedusecase.RunAll(ctx,
		func(ctx context.Context) error {
			rows, err := q.ListAssociationsForStats(ctx)
			associations = rows
			return err
		},
		func(ctx context.Context) error {
			rows, err := q.ApartmentCountsByHoa(ctx)
			apartmentCounts = rows
			return err
		},
		func(ctx context.Context) error { rows, err := q.ListApartmentOwners(ctx); owners = rows; return err },
		func(ctx context.Context) error {
			rows, err := q.ChargeCountsByApartment(ctx)
			charges = rows
			return err
		},
		func(ctx context.Context) error {
			rows, err := q.NotificationCountsByApartment(ctx)
			notifications = rows
			return err
		},
		func(ctx context.Context) error {
			rows, err := q.PaymentCountsByApartment(ctx)
			payments = rows
			return err
		},
		func(ctx context.Context) error {
			rows, err := q.UtilitySettlementCountsByApartment(ctx)
			utility = rows
			return err
		},
		func(ctx context.Context) error {
			rows, err := q.AnnualSettlementCountsByApartment(ctx)
			annual = rows
			return err
		},
	)
	if err != nil {
		return admin.AssociationStatsSource{}, err
	}
	source := admin.AssociationStatsSource{
		Associations:       make([]admin.AssociationRecord, len(associations)),
		ApartmentCounts:    make([]admin.AssociationCount, len(apartmentCounts)),
		Apartments:         make([]admin.ApartmentOwner, len(owners)),
		Charges:            make([]admin.ApartmentChargeCount, len(charges)),
		Notifications:      counts(notifications, func(r NotificationCountsByApartmentRow) string { return r.ApartmentId }, func(r NotificationCountsByApartmentRow) int64 { return r.Count }),
		Payments:           counts(payments, func(r PaymentCountsByApartmentRow) string { return r.ApartmentId }, func(r PaymentCountsByApartmentRow) int64 { return r.Count }),
		UtilitySettlements: counts(utility, func(r UtilitySettlementCountsByApartmentRow) string { return r.ApartmentId }, func(r UtilitySettlementCountsByApartmentRow) int64 { return r.Count }),
		AnnualSettlements:  counts(annual, func(r AnnualSettlementCountsByApartmentRow) string { return r.ApartmentId }, func(r AnnualSettlementCountsByApartmentRow) int64 { return r.Count }),
	}
	for i, row := range associations {
		source.Associations[i] = admin.AssociationRecord{
			ID: row.ID, Name: row.Name,
			ApartmentsDataDate: row.ApartmentsDataDate, ChargesDataDate: row.ChargesDataDate,
			NotificationsDataDate: row.NotificationsDataDate,
		}
	}
	for i, row := range apartmentCounts {
		source.ApartmentCounts[i] = admin.AssociationCount{HoaID: row.HomeownersAssociationId, Count: int(row.Count)}
	}
	for i, row := range owners {
		source.Apartments[i] = admin.ApartmentOwner{ID: row.ID, HoaID: row.HomeownersAssociationId}
	}
	for i, row := range charges {
		lastPeriod := row.LastPeriod
		source.Charges[i] = admin.ApartmentChargeCount{
			ApartmentCount: admin.ApartmentCount{ApartmentID: row.ApartmentId, Count: int(row.Count)},
			LastPeriod:     &lastPeriod,
		}
	}
	s.mu.Lock()
	s.associationsCache = cloneAssociationSource(source)
	s.associationsCached = true
	s.associationsAt = time.Now()
	s.mu.Unlock()
	return source, nil
}

func cloneAssociationSource(source admin.AssociationStatsSource) admin.AssociationStatsSource {
	return admin.AssociationStatsSource{
		Associations:       slices.Clone(source.Associations),
		ApartmentCounts:    slices.Clone(source.ApartmentCounts),
		Apartments:         slices.Clone(source.Apartments),
		Charges:            slices.Clone(source.Charges),
		Notifications:      slices.Clone(source.Notifications),
		Payments:           slices.Clone(source.Payments),
		UtilitySettlements: slices.Clone(source.UtilitySettlements),
		AnnualSettlements:  slices.Clone(source.AnnualSettlements),
	}
}

func counts[T any](rows []T, apartment func(T) string, count func(T) int64) []admin.ApartmentCount {
	list := make([]admin.ApartmentCount, len(rows))
	for i, row := range rows {
		list[i] = admin.ApartmentCount{ApartmentID: apartment(row), Count: int(count(row))}
	}
	return list
}
