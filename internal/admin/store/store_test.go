package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/admin"
	adminstore "github.com/nasus20202/atu-ekartoteka/internal/admin/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
)

func TestMain(m *testing.M) { dbtest.Main(m) }

func TestDashboardAndAssociationStats(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err)
	}
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt")
		VALUES ('stats-hoa-1', 'stats-ext-1', 'Stats HOA', now())`)
	exec(`INSERT INTO "User" (id, email, "updatedAt") VALUES ('stats-user-1', 'stats@example.com', now())`)
	exec(`INSERT INTO "Apartment" (id, number, "homeownersAssociationId", "userId", "isActive", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ('stats-apt-1', '1', 'stats-hoa-1', 'stats-user-1', true, 'stats-apt-1', 'stats-own-1', now()),
		       ('stats-apt-2', '2', 'stats-hoa-1', NULL, false, 'stats-apt-2', 'stats-own-2', now())`)
	exec(`INSERT INTO "Charge" (id, "externalLineNo", "apartmentId", "dateFrom", "dateTo", period, description, quantity, unit, "unitPrice", "totalAmount", "updatedAt")
		VALUES ('stats-ch-1', 1, 'stats-apt-1', '2025-01-01', '2025-01-31', '202501', 'x', 1, 'szt', 1, 1, now()),
		       ('stats-ch-2', 1, 'stats-apt-2', '2025-03-01', '2025-03-31', '202503', 'y', 1, 'szt', 1, 2, now())`)
	exec(`INSERT INTO "ChargeNotification" (id, "lineNo", "apartmentId", description, quantity, unit, "unitPrice", "totalAmount", "updatedAt")
		VALUES ('stats-n-1', 1, 'stats-apt-1', 'x', 1, 'szt', 1, 1, now())`)
	exec(`INSERT INTO "Payment" (id, "apartmentId", year, "dateFrom", "dateTo", "openingBalance", "closingBalance", "updatedAt")
		VALUES ('stats-p-1', 'stats-apt-2', 2025, '2025-01-01', '2025-12-31', 0, 0, now())`)
	exec(`INSERT INTO "UtilitySettlement" (id, "apartmentId", "periodFrom", "periodTo", "issuedOn", "printedOwner", "sourceFileName", "totalAmount", "updatedAt")
		VALUES ('stats-u-1', 'stats-apt-1', '2025-01-01', '2025-06-30', '2025-07-10', 'Jan', 'media.pdf', 1, now())`)
	exec(`INSERT INTO "MeterReading" (id, "lineNo", "settlementId", device, "serialNumber", label, unit, "startDate", "startValue", "endDate", "endValue", consumption)
		VALUES ('stats-m-1', 1, 'stats-u-1', 'CW 01', 's1', 'CW', 'm3', '2025-01-01', 100, '2025-06-30', 110, 10)`)
	exec(`INSERT INTO "AnnualCostSettlement" (id, "apartmentId", "periodFrom", "periodTo", "issuedOn", "printedOwner", "sourceFileName", "totalAmount", "updatedAt")
		VALUES ('stats-a-1', 'stats-apt-2', '2025-01-01', '2025-12-31', '2026-01-10', 'Piotr', 'costs.pdf', 2, now())`)

	s := adminstore.NewStats(db)
	summary, err := s.DashboardStats(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, summary.Hoa.Count, "counts hoa/users = %+v %+v", summary.Hoa, summary.Users)
	assert.Equal(t, 1, summary.Users.Count, "counts hoa/users = %+v %+v", summary.Hoa, summary.Users)
	assert.Equal(t, 2, summary.Apartments.Count, "apartments = %+v", summary.Apartments)
	assert.Equal(t, 1, summary.Apartments.Active, "apartments = %+v", summary.Apartments)
	assert.Equal(t, 2, summary.Charges.Count, "charges = %+v", summary.Charges)
	assert.NotNil(t, summary.Charges.RangeFrom, "charges = %+v", summary.Charges)
	assert.Equal(t, "2025-01-01T00:00:00.000Z", *summary.Charges.RangeFrom, "charges = %+v", summary.Charges)
	assert.NotNil(t, summary.Charges.RangeTo, "charges = %+v", summary.Charges)
	assert.Equal(t, "2025-03-01T00:00:00.000Z", *summary.Charges.RangeTo, "charges = %+v", summary.Charges)
	assert.Equal(t, 1, summary.Notifications.Count, "summary = %+v", summary)
	assert.Equal(t, 1, summary.Payments.Count, "summary = %+v", summary)
	assert.Equal(t, 1, summary.UtilitySettlements.Count, "summary = %+v", summary)
	assert.Equal(t, 1, summary.MeterReadings.Count, "summary = %+v", summary)
	assert.Equal(t, 1, summary.AnnualSettlements.Count, "summary = %+v", summary)
	assert.Nil(t, summary.MeterReadings.LastChangedAt, "meter readings have no last change: %+v", summary.MeterReadings)

	source, err := s.AssociationStatsSource(ctx)
	require.NoError(t, err)
	rows := admin.BuildAssociationStatsRows(source)
	var found bool
	for _, row := range rows {
		if row.ID == "stats-hoa-1" {
			found = true
			assert.Equal(t, 2, row.Apartments, "association row = %+v", row)
			assert.Equal(t, 2, row.Charges, "association row = %+v", row)
			assert.Equal(t, 1, row.Notifications, "association row = %+v", row)
			assert.Equal(t, 1, row.Payments, "association row = %+v", row)
			assert.Equal(t, 1, row.UtilitySettlements, "association row = %+v", row)
			assert.Equal(t, 1, row.AnnualSettlements, "association row = %+v", row)
			assert.NotNil(t, row.LastChargePeriod, "last charge period = %+v", row.LastChargePeriod)
			assert.Equal(t, "2025-03-01T00:00:00.000Z", *row.LastChargePeriod, "last charge period = %+v", row.LastChargePeriod)
		}
	}
	assert.True(t, found, "stats hoa not in %+v", rows)
}

func TestDashboardStatsOnEmptyDatabase(t *testing.T) {
	db := dbtest.New(t).DB
	s := adminstore.NewStats(db)
	stats, err := s.DashboardStats(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 0, stats.Hoa.Count, "empty stats = %+v, want zero counts", stats)
	assert.Equal(t, 0, stats.Users.Count, "empty stats = %+v, want zero counts", stats)
	assert.Nil(t, stats.Hoa.LastChangedAt, "last changed = %v, want nil on an empty database", stats.Hoa.LastChangedAt)
}
