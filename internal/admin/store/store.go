// Package store holds the SQL of the admin statistics.
package store

import (
	"context"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/nasus20202/atu-ekartoteka/internal/admin"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

// statsCacheTTL bounds how long a statistics result is reused. The admin
// dashboard tolerates seconds of staleness (its gauges refresh on the same
// scale, and the replica already lags writes), while one cold computation
// scans the largest tables and would otherwise repeat on every request.
const statsCacheTTL = 15 * time.Second

// Stats runs the statistics queries.
type Stats struct {
	db *database.DB

	mu                 sync.Mutex
	dashboardCache     admin.DatabaseStatsDto
	dashboardCachedAt  time.Time
	associationsCache  admin.AssociationStatsSource
	associationsCached bool
	associationsAt     time.Time
}

// NewStats creates the statistics store.
func NewStats(db *database.DB) *Stats {
	return &Stats{db: db}
}

func timePtr(value pgtype.Timestamptz) *time.Time {
	if !value.Valid {
		return nil
	}
	return &value.Time
}

func plain(count int64, lastChanged pgtype.Timestamptz) admin.DataTypeStatsDto {
	return admin.DataTypeStatsDto{
		Count: int(count), LastChangedAt: admin.IsoOrNull(timePtr(lastChanged)),
	}
}

func ranged(count int64, from, to pgtype.Timestamptz, lastChanged pgtype.Timestamptz) admin.DataTypeStatsDto {
	return admin.DataTypeStatsDto{
		Count: int(count), RangeFrom: admin.IsoOrNull(timePtr(from)),
		RangeTo: admin.IsoOrNull(timePtr(to)), LastChangedAt: admin.IsoOrNull(timePtr(lastChanged)),
	}
}

// DashboardStats reads the totals, ranges and last changes of every data
// type. The nine counts are independent table scans, so they run
// concurrently; the page waits for the slowest instead of the sum.
func (s *Stats) DashboardStats(ctx context.Context) (admin.DatabaseStatsDto, error) {
	s.mu.Lock()
	if !s.dashboardCachedAt.IsZero() && time.Since(s.dashboardCachedAt) < statsCacheTTL {
		cached := s.dashboardCache
		s.mu.Unlock()
		return cached, nil
	}
	s.mu.Unlock()
	q := New(s.db.Reader(ctx))
	var hoa HoaStatsRow
	var apartmentRow ApartmentStatsRow
	var userRow UserStatsRow
	var chargeRow ChargeStatsRow
	var notificationRow NotificationStatsRow
	var paymentRow PaymentStatsRow
	var utilityRow UtilitySettlementStatsRow
	var meterRow MeterReadingStatsRow
	var annualRow AnnualSettlementStatsRow
	err := sharedusecase.RunAll(ctx,
		func(ctx context.Context) error { row, err := q.HoaStats(ctx); hoa = row; return err },
		func(ctx context.Context) error { row, err := q.ApartmentStats(ctx); apartmentRow = row; return err },
		func(ctx context.Context) error { row, err := q.UserStats(ctx); userRow = row; return err },
		func(ctx context.Context) error { row, err := q.ChargeStats(ctx); chargeRow = row; return err },
		func(ctx context.Context) error {
			row, err := q.NotificationStats(ctx)
			notificationRow = row
			return err
		},
		func(ctx context.Context) error { row, err := q.PaymentStats(ctx); paymentRow = row; return err },
		func(ctx context.Context) error {
			row, err := q.UtilitySettlementStats(ctx)
			utilityRow = row
			return err
		},
		func(ctx context.Context) error { row, err := q.MeterReadingStats(ctx); meterRow = row; return err },
		func(ctx context.Context) error { row, err := q.AnnualSettlementStats(ctx); annualRow = row; return err },
	)
	if err != nil {
		return admin.DatabaseStatsDto{}, err
	}
	charges := plain(chargeRow.Count, chargeRow.LastChangedAt)
	charges.RangeFrom = admin.PeriodToIsoMonth(&chargeRow.RangeFrom)
	charges.RangeTo = admin.PeriodToIsoMonth(&chargeRow.RangeTo)
	result := admin.DatabaseStatsDto{
		Hoa:                plain(hoa.Count, hoa.LastChangedAt),
		Apartments:         admin.ApartmentStatsDto{DataTypeStatsDto: plain(apartmentRow.Count, apartmentRow.LastChangedAt), Active: int(apartmentRow.Active)},
		Users:              plain(userRow.Count, userRow.LastChangedAt),
		Charges:            charges,
		Notifications:      plain(notificationRow.Count, notificationRow.LastChangedAt),
		Payments:           ranged(paymentRow.Count, paymentRow.RangeFrom, paymentRow.RangeTo, paymentRow.LastChangedAt),
		UtilitySettlements: ranged(utilityRow.Count, utilityRow.RangeFrom, utilityRow.RangeTo, utilityRow.LastChangedAt),
		MeterReadings: admin.DataTypeStatsDto{
			Count: int(meterRow.Count), RangeFrom: admin.IsoOrNull(timePtr(meterRow.RangeFrom)),
			RangeTo: admin.IsoOrNull(timePtr(meterRow.RangeTo)),
		},
		AnnualSettlements: ranged(annualRow.Count, annualRow.RangeFrom, annualRow.RangeTo, annualRow.LastChangedAt),
	}
	s.mu.Lock()
	s.dashboardCache = result
	s.dashboardCachedAt = time.Now()
	s.mu.Unlock()
	return result, nil
}
