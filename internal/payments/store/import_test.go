package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	"github.com/nasus20202/atu-ekartoteka/internal/payments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	sharedpayments "github.com/nasus20202/atu-ekartoteka/internal/shared/payments"

	"github.com/stretchr/testify/require"
)

func TestImportPaymentQueries(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err)
	}
	cleanup := func() {
		exec(`DELETE FROM "Apartment" WHERE "externalApartmentId" LIKE 'import-pay-%'`)
		exec(`DELETE FROM "HomeownersAssociation" WHERE "externalId" = 'import-hoa-pay'`)
	}
	cleanup()
	t.Cleanup(cleanup)
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ('import-hoa-pay-id', 'import-hoa-pay', 'HOA', now())`)
	exec(`INSERT INTO "Apartment" (id, number, "homeownersAssociationId", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ('import-apt-pay', '1', 'import-hoa-pay-id', 'import-pay-1', 'W1', now())`)

	s := store.NewPayments(db)
	paymentsMonths := sharedpayments.Months{}
	paymentsMonths[0] = decimal.NewFromInt(100)
	chargesMonths := sharedpayments.Months{}
	chargesMonths[0] = decimal.NewFromInt(100)
	row := payments.ImportedPayment{
		ApartmentID: "import-apt-pay", Year: 2025,
		DateFrom: time.Date(2025, 1, 1, 0, 0, 0, 0, time.Local), DateTo: time.Date(2025, 12, 31, 0, 0, 0, 0, time.Local),
		OpeningDebt: decimal.Zero, OpeningSurplus: decimal.Zero, OpeningBalance: decimal.Zero,
		LegacyClosingBalance: decimal.Zero, MonthlyPayments: paymentsMonths, LegacyMonthlyCharges: chargesMonths,
	}
	err := s.CreateImportPayments(ctx, db.Writer(), []payments.ImportedPayment{row})
	require.NoError(t, err)
	err = s.CreateImportPayments(ctx, db.Writer(), []payments.ImportedPayment{row})
	require.NoError(t, err)
	list, err := s.ListImportPayments(ctx, db.Writer(), []string{"import-apt-pay"}, []int32{2025})
	require.NoError(t, err, "list = %+v err = %v, want one payment (duplicate skipped)", list, err)
	require.Equal(t, 1, len(list), "list = %+v err = %v, want one payment (duplicate skipped)", list, err)
	assert.True(t, list[0].LegacyMonthlyCharges[0].Equal(decimal.NewFromInt(100)), "legacy january charges = %v, want 100", list[0].LegacyMonthlyCharges[0])

	list[0].LegacyClosingBalance = decimal.NewFromInt(7)
	err = s.UpdateImportPayment(ctx, db.Writer(), list[0])
	require.NoError(t, err)
	previous, err := s.ListPreviousYearPayments(ctx, db.Writer(), []payments.PreviousYearQuery{
		{ApartmentID: "import-apt-pay", Year: 2025, DateToFrom: time.Date(2025, 12, 30, 0, 0, 0, 0, time.Local)},
		{ApartmentID: "import-apt-pay", Year: 2024, DateToFrom: time.Date(2024, 12, 30, 0, 0, 0, 0, time.Local)},
	})
	require.NoError(t, err, "previous = %+v err = %v, want the 2025 row", previous, err)
	require.Equal(t, 1, len(previous), "previous = %+v err = %v, want the 2025 row", previous, err)
	assert.True(t, previous[0].ClosingBalance.Equal(decimal.NewFromInt(7)), "closing = %v, want updated 7", previous[0].ClosingBalance)

	stored, err := s.ListStoredPaymentsByHoa(ctx, "import-hoa-pay-id")
	assert.NoError(t, err, "stored = %+v err = %v, want legacy keys", stored, err)
	assert.Equal(t, 1, len(stored), "stored = %+v err = %v, want legacy keys", stored, err)
	assert.Equal(t, "W1", stored[0].ExternalOwnerID, "stored = %+v err = %v, want legacy keys", stored, err)
	assert.Equal(t, "import-pay-1", stored[0].ExternalApartmentID, "stored = %+v err = %v, want legacy keys", stored, err)

	count, err := s.DeleteHoaPayments(ctx, db.Writer(), "import-hoa-pay-id")
	assert.NoError(t, err, "delete hoa payments = %d err = %v, want 1", count, err)
	assert.Equal(t, int64(1), count, "delete hoa payments = %d err = %v, want 1", count, err)
}
