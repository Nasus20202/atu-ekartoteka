package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/charges/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
)

func TestImportChargeQueries(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Writer().Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	cleanup := func() {
		exec(`DELETE FROM "Apartment" WHERE "externalApartmentId" LIKE 'import-chg-%'`)
		exec(`DELETE FROM "HomeownersAssociation" WHERE "externalId" = 'import-hoa-chg'`)
	}
	cleanup()
	t.Cleanup(cleanup)
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ('import-hoa-chg-id', 'import-hoa-chg', 'HOA', now())`)
	exec(`INSERT INTO "Apartment" (id, number, "homeownersAssociationId", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ('import-apt-chg', '1', 'import-hoa-chg-id', 'import-chg-1', 'W1', now())`)

	s := store.NewCharges(db)
	from := time.Date(2025, 1, 1, 0, 0, 0, 0, time.Local)
	to := time.Date(2025, 1, 31, 0, 0, 0, 0, time.Local)
	rows := []charges.Charge{
		{ExternalLineNo: 1, ApartmentID: "import-apt-chg", DateFrom: from, DateTo: to, Period: "202501",
			Description: "Czynsz", Quantity: decimal.NewFromInt(1), Unit: "szt",
			UnitPrice: decimal.NewFromInt(10), TotalAmount: decimal.NewFromInt(10)},
		{ExternalLineNo: 2, ApartmentID: "import-apt-chg", DateFrom: from, DateTo: to, Period: "202501",
			Description: "Media", Quantity: decimal.NewFromInt(2), Unit: "szt",
			UnitPrice: decimal.NewFromInt(5), TotalAmount: decimal.NewFromInt(10)},
	}
	if err := s.CreateImportCharges(ctx, db.Writer(), rows); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateImportCharges(ctx, db.Writer(), rows); err != nil {
		t.Fatal(err)
	}
	list, err := s.ListImportCharges(ctx, db.Writer(), []string{"import-apt-chg"}, []string{"202501"}, []int32{1, 2})
	if err != nil || len(list) != 2 {
		t.Fatalf("list = %+v err = %v, want two charges (duplicate skipped)", list, err)
	}

	list[0].Description = "Czynsz poprawiony"
	if err := s.UpdateImportCharge(ctx, db.Writer(), list[0]); err != nil {
		t.Fatal(err)
	}
	pairs, err := s.ListChargesForPairs(ctx, db.Writer(), []string{"import-apt-chg"}, []string{"202501"})
	if err != nil || len(pairs) != 2 {
		t.Fatalf("pairs = %+v err = %v, want two charges", pairs, err)
	}
	if pairs[0].Description != "Czynsz poprawiony" && pairs[1].Description != "Czynsz poprawiony" {
		t.Errorf("update not stored: %+v", pairs)
	}

	stored, err := s.ListStoredChargesByHoa(ctx, "import-hoa-chg-id")
	if err != nil || len(stored) != 2 || stored[0].ExternalOwnerID != "W1" || stored[0].ExternalApartmentID != "import-chg-1" {
		t.Errorf("stored = %+v err = %v, want legacy keys", stored, err)
	}

	notification := charges.Notification{LineNo: 1, ApartmentID: "import-apt-chg", Description: "Oplata",
		Quantity: decimal.NewFromInt(1), Unit: "szt", UnitPrice: decimal.NewFromInt(25), TotalAmount: decimal.NewFromInt(25)}
	if err := s.CreateImportNotifications(ctx, db.Writer(), []charges.Notification{notification}); err != nil {
		t.Fatal(err)
	}
	notifications, err := s.ListImportNotifications(ctx, db.Writer(), "import-hoa-chg-id")
	if err != nil || len(notifications) != 1 {
		t.Fatalf("notifications = %+v err = %v", notifications, err)
	}
	if _, err := s.DeleteNotificationsByIDs(ctx, db.Writer(), []string{notifications[0].ID}); err != nil {
		t.Fatal(err)
	}
	if count, err := s.DeleteHoaCharges(ctx, db.Writer(), "import-hoa-chg-id"); err != nil || count != 2 {
		t.Errorf("delete hoa charges = %d err = %v, want 2", count, err)
	}
}
