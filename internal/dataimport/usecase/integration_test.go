package usecase

import (
	"context"
	"fmt"
	"testing"

	"go.uber.org/zap"

	apartmentsstore "github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	chargesstore "github.com/nasus20202/atu-ekartoteka/internal/charges/store"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	hoastore "github.com/nasus20202/atu-ekartoteka/internal/hoa/store"
	paymentsstore "github.com/nasus20202/atu-ekartoteka/internal/payments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
)

func chargeFiles(lines int, price string) []dataimport.File {
	content := ""
	for lineNo := 1; lineNo <= lines; lineNo++ {
		content += chargeLine(fmt.Sprint(lineNo), "1", price, price)
	}
	return []dataimport.File{
		file("HOA1/lok.txt", lokLine()),
		file("HOA1/nal_czynsz.txt", content),
	}
}

// TestImportAgainstRealStores runs the whole flow on a real database: one
// transaction per HOA through the owning stores, charge pruning with the
// confirmation hold-back, and the on-demand database validation.
func TestImportAgainstRealStores(t *testing.T) {
	db := dbtest.New(t).DB
	charges := chargesstore.NewCharges(db)
	apartmentStore := apartmentsstore.NewApartments(db)
	hoaStore := hoastore.NewHoas(db)
	service := &Service{
		Runner: db, Reads: db.Writer(), Hoas: hoaStore,
		Apartments: apartmentStore, Charges: charges, Notifications: charges,
		Payments: paymentsstore.NewPayments(db),
		Logger:   func(string) *zap.Logger { return zap.NewNop() },
	}
	ctx := context.Background()

	result := service.Import(ctx, happyFiles(), options(false))
	if !result.OK || !result.Data.Success {
		t.Fatalf("import = %+v, want success", result.Data)
	}

	// Re-importing the same files changes nothing.
	again := service.Import(ctx, happyFiles(), options(false))
	hoaResult := again.Data.Results[0]
	if hoaResult.Apartments.Updated != 0 || hoaResult.Charges.Updated != 0 || hoaResult.Payments.Updated != 0 {
		t.Errorf("reimport stats = %+v, want no updates", hoaResult)
	}

	hoaList, err := hoaStore.ListAllHoas(ctx)
	if err != nil || len(hoaList) != 1 {
		t.Fatalf("hoas = %+v err = %v", hoaList, err)
	}
	hoaID := hoaList[0].ID
	apartmentList, err := apartmentStore.ListImportApartments(ctx, db.Writer(), hoaID)
	if err != nil || len(apartmentList) != 1 {
		t.Fatalf("apartments = %+v err = %v", apartmentList, err)
	}
	apartmentID := apartmentList[0].ID
	countCharges := func() int {
		t.Helper()
		list, err := charges.ListImportCharges(ctx, db.Writer(), []string{apartmentID}, []string{"202501"},
			[]int32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15})
		if err != nil {
			t.Fatal(err)
		}
		return len(list)
	}
	if got := countCharges(); got != 2 {
		t.Fatalf("stored charges = %d, want 2", got)
	}

	// Grow to 15 lines, then a file with 2 lines would remove 13 of 15: the
	// removal is held back and the stored charges stay, until confirmed.
	grown := service.Import(ctx, chargeFiles(15, "10"), options(false))
	if !grown.Data.Success {
		t.Fatalf("grow import = %+v, want success", grown.Data)
	}
	held := service.Import(ctx, chargeFiles(2, "10"), options(false))
	if held.Data.Results[0].PendingChargeRemoval == nil ||
		*held.Data.Results[0].PendingChargeRemoval != (dataimport.ChargeRemoval{Removed: 13, Kept: 2}) {
		t.Fatalf("pending = %+v, want {13 2}", held.Data.Results[0].PendingChargeRemoval)
	}
	if got := countCharges(); got != 15 {
		t.Errorf("stored charges after hold-back = %d, want 15", got)
	}
	confirmed := options(false)
	confirmed.ConfirmedChargeRemovals = map[string]int{"HOA1": 13}
	done := service.Import(ctx, chargeFiles(2, "10"), confirmed)
	if !done.Data.Success {
		t.Fatalf("confirmed import = %+v, want success", done.Data)
	}
	if got := countCharges(); got != 2 {
		t.Errorf("stored charges after confirm = %d, want 2", got)
	}

	validation := service.ValidateDatabase(ctx, false)
	if !validation.OK || !validation.Data.Result.Success {
		t.Errorf("database validation = %+v, want success", validation.Data)
	}
}
