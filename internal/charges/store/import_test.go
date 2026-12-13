package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/charges/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
)

func TestImportChargeQueries(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err)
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
	err := s.CreateImportCharges(ctx, db.Writer(), rows)
	require.NoError(t, err)
	err = s.CreateImportCharges(ctx, db.Writer(), rows)
	require.NoError(t, err)
	list, err := s.ListImportCharges(ctx, db.Writer(), []string{"import-apt-chg"}, []string{"202501"}, []int32{1, 2})
	require.NoError(t, err, "list = %+v err = %v, want two charges (duplicate skipped)", list, err)
	require.Equal(t, 2, len(list), "list = %+v err = %v, want two charges (duplicate skipped)", list, err)

	list[0].Description = "Czynsz poprawiony"
	err = s.UpdateImportCharge(ctx, db.Writer(), list[0])
	require.NoError(t, err)
	pairs, err := s.ListChargesForPairs(ctx, db.Writer(), []string{"import-apt-chg"}, []string{"202501"})
	require.NoError(t, err, "pairs = %+v err = %v, want two charges", pairs, err)
	require.Equal(t, 2, len(pairs), "pairs = %+v err = %v, want two charges", pairs, err)
	assert.False(t, pairs[0].Description != "Czynsz poprawiony" && pairs[1].Description != "Czynsz poprawiony", "update not stored: %+v", pairs)

	stored, err := s.ListStoredChargesByHoa(ctx, "import-hoa-chg-id")
	assert.NoError(t, err, "stored = %+v err = %v, want legacy keys", stored, err)
	assert.Equal(t, 2, len(stored), "stored = %+v err = %v, want legacy keys", stored, err)
	assert.Equal(t, "W1", stored[0].ExternalOwnerID, "stored = %+v err = %v, want legacy keys", stored, err)
	assert.Equal(t, "import-chg-1", stored[0].ExternalApartmentID, "stored = %+v err = %v, want legacy keys", stored, err)

	notification := charges.Notification{LineNo: 1, ApartmentID: "import-apt-chg", Description: "Oplata",
		Quantity: decimal.NewFromInt(1), Unit: "szt", UnitPrice: decimal.NewFromInt(25), TotalAmount: decimal.NewFromInt(25)}
	err = s.CreateImportNotifications(ctx, db.Writer(), []charges.Notification{notification})
	require.NoError(t, err)
	notifications, err := s.ListImportNotifications(ctx, db.Writer(), "import-hoa-chg-id")
	require.NoError(t, err, "notifications = %+v err = %v", notifications, err)
	require.Equal(t, 1, len(notifications), "notifications = %+v err = %v", notifications, err)
	_, err = s.DeleteNotificationsByIDs(ctx, db.Writer(), []string{notifications[0].ID})
	require.NoError(t, err)
	count, err := s.DeleteHoaCharges(ctx, db.Writer(), "import-hoa-chg-id")
	assert.NoError(t, err, "delete hoa charges = %d err = %v, want 2", count, err)
	assert.Equal(t, int64(2), count, "delete hoa charges = %d err = %v, want 2", count, err)
}
