package store_test

import (
	"context"
	"testing"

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
		if _, err := db.Writer().Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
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
	if err != nil {
		t.Fatal(err)
	}
	if summary.Hoa.Count != 1 || summary.Users.Count != 1 {
		t.Errorf("counts hoa/users = %+v %+v", summary.Hoa, summary.Users)
	}
	if summary.Apartments.Count != 2 || summary.Apartments.Active != 1 {
		t.Errorf("apartments = %+v", summary.Apartments)
	}
	if summary.Charges.Count != 2 || summary.Charges.RangeFrom == nil || *summary.Charges.RangeFrom != "2025-01-01T00:00:00.000Z" ||
		summary.Charges.RangeTo == nil || *summary.Charges.RangeTo != "2025-03-01T00:00:00.000Z" {
		t.Errorf("charges = %+v", summary.Charges)
	}
	if summary.Notifications.Count != 1 || summary.Payments.Count != 1 ||
		summary.UtilitySettlements.Count != 1 || summary.MeterReadings.Count != 1 ||
		summary.AnnualSettlements.Count != 1 {
		t.Errorf("summary = %+v", summary)
	}
	if summary.MeterReadings.LastChangedAt != nil {
		t.Errorf("meter readings have no last change: %+v", summary.MeterReadings)
	}

	source, err := s.AssociationStatsSource(ctx)
	if err != nil {
		t.Fatal(err)
	}
	rows := admin.BuildAssociationStatsRows(source)
	var found bool
	for _, row := range rows {
		if row.ID == "stats-hoa-1" {
			found = true
			if row.Apartments != 2 || row.Charges != 2 || row.Notifications != 1 ||
				row.Payments != 1 || row.UtilitySettlements != 1 || row.AnnualSettlements != 1 {
				t.Errorf("association row = %+v", row)
			}
			if row.LastChargePeriod == nil || *row.LastChargePeriod != "2025-03-01T00:00:00.000Z" {
				t.Errorf("last charge period = %+v", row.LastChargePeriod)
			}
		}
	}
	if !found {
		t.Errorf("stats hoa not in %+v", rows)
	}
}

func TestDashboardStatsOnEmptyDatabase(t *testing.T) {
	db := dbtest.New(t).DB
	s := adminstore.NewStats(db)
	stats, err := s.DashboardStats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if stats.Hoa.Count != 0 || stats.Users.Count != 0 {
		t.Errorf("empty stats = %+v, want zero counts", stats)
	}
	if stats.Hoa.LastChangedAt != nil {
		t.Errorf("last changed = %v, want nil on an empty database", stats.Hoa.LastChangedAt)
	}
}
