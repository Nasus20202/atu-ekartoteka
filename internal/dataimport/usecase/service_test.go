package usecase

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	sharedpayments "github.com/nasus20202/atu-ekartoteka/internal/shared/payments"
)

var testNow = time.Date(2026, 3, 15, 12, 0, 0, 0, time.UTC)

func file(path, content string) dataimport.File {
	return dataimport.File{Name: path, Content: []byte(content)}
}

func lokLine() string {
	return "W1#Jan Kowalski##A1#ul. Testowa#1#1#00-001#Gdansk#mail@test.pl###50.5#1000\n"
}

func chargeLine(lineNo, qty, price, total string) string {
	return fmt.Sprintf("W1#A1#01/01/2025#31/01/2025#202501#%s#Czynsz#%s#szt#%s#%s\n", lineNo, qty, price, total)
}

func paymentLine(closing string) string {
	fields := []string{"W1", "A1", "2025", "01/01/2025", "31/12/2025", "0", "0", "0", "0"}
	for month := 0; month < 12; month++ {
		if month == 0 {
			fields = append(fields, "100", "100")
		} else {
			fields = append(fields, "0", "0")
		}
	}
	fields = append(fields, closing)
	return strings.Join(fields, "#") + "\n"
}

func notificationFile() string {
	return "Naglowek wspolnoty\n#\nStopka wspolnoty\n#\nW1#A1#1#Oplata#1#szt#25#25\n"
}

func happyFiles() []dataimport.File {
	return []dataimport.File{
		file("HOA1/lok.txt", lokLine()),
		file("HOA1/nal_czynsz.txt", chargeLine("1", "1", "100", "100")+chargeLine("2", "2", "10", "20")),
		file("HOA1/pow_czynsz.txt", notificationFile()),
		file("HOA1/wplaty.txt", paymentLine("0")),
	}
}

func options(clean bool) dataimport.ImportOptions {
	return dataimport.ImportOptions{CleanImport: clean, Now: &testNow}
}

func TestImportCreatesAndReimportSkips(t *testing.T) {
	db := &fakeDB{}
	service := newService(db)
	result := service.Import(context.Background(), happyFiles(), options(false))
	if !result.OK || !result.Data.Success {
		t.Fatalf("import = %+v, want success", result.Data)
	}
	hoaResult := result.Data.Results[0]
	if hoaResult.Apartments.Created != 1 || hoaResult.Charges == nil || hoaResult.Charges.Created != 2 ||
		hoaResult.Notifications == nil || hoaResult.Notifications.Created != 1 ||
		hoaResult.Payments == nil || hoaResult.Payments.Created != 1 {
		t.Errorf("stats = %+v, want 1 apartment, 2 charges, 1 notification, 1 payment created", hoaResult)
	}
	if len(db.hoas) != 1 || db.hoas[0].Header == nil || *db.hoas[0].Header != "Naglowek wspolnoty" ||
		db.hoas[0].Footer == nil || *db.hoas[0].Footer != "Stopka wspolnoty" {
		t.Errorf("hoa = %+v, want header and footer from pow_czynsz.txt", db.hoas)
	}

	again := service.Import(context.Background(), happyFiles(), options(false))
	if !again.Data.Success {
		t.Fatalf("reimport = %+v, want success", again.Data)
	}
	hoaResult = again.Data.Results[0]
	if hoaResult.Apartments.Created != 0 || hoaResult.Apartments.Updated != 0 ||
		hoaResult.Charges.Created != 0 || hoaResult.Charges.Updated != 0 ||
		hoaResult.Notifications.Created != 0 || hoaResult.Notifications.Updated != 0 ||
		hoaResult.Payments.Created != 0 || hoaResult.Payments.Updated != 0 {
		t.Errorf("reimport stats = %+v, want no creates or updates", hoaResult)
	}
	if len(db.chargesList) != 2 || len(db.paymentsList) != 1 {
		t.Errorf("stored charges/payments = %d/%d, want 2/1", len(db.chargesList), len(db.paymentsList))
	}
}

func TestImportBalanceMismatchBlocksBeforeWriting(t *testing.T) {
	db := &fakeDB{}
	service := newService(db)
	files := []dataimport.File{
		file("HOA1/lok.txt", lokLine()),
		file("HOA1/wplaty.txt", paymentLine("50")),
	}
	result := service.Import(context.Background(), files, options(false))
	if result.Data.Success {
		t.Fatalf("import = %+v, want failure", result.Data)
	}
	hoaResult := result.Data.Results[0]
	if len(hoaResult.Errors) != 1 || hoaResult.Errors[0].Kind != dataimport.ErrorBalanceMismatch {
		t.Errorf("errors = %+v, want one balance-mismatch", hoaResult.Errors)
	}
	// With apartments parsed, the error stays on the HOA card and is not
	// copied into the batch file errors.
	if len(result.Data.Errors) != 0 {
		t.Errorf("batch errors = %+v, want none", result.Data.Errors)
	}
	if len(db.hoas) != 0 || len(db.apartments) != 0 || len(db.paymentsList) != 0 {
		t.Errorf("nothing may be written, hoas=%d apartments=%d payments=%d", len(db.hoas), len(db.apartments), len(db.paymentsList))
	}
}

func TestImportDuplicateRecordAcrossFilesStops(t *testing.T) {
	db := &fakeDB{}
	service := newService(db)
	row := paymentLine("0")
	files := []dataimport.File{
		file("HOA1/lok.txt", lokLine()),
		file("HOA1/wplaty1.txt", row),
		file("HOA1/wplaty2.txt", row),
	}
	result := service.Import(context.Background(), files, options(false))
	hoaResult := result.Data.Results[0]
	if len(hoaResult.Errors) != 1 || hoaResult.Errors[0].Kind != dataimport.ErrorDuplicateRecords {
		t.Fatalf("errors = %+v, want duplicate-records", hoaResult.Errors)
	}
	if !strings.Contains(hoaResult.Errors[0].Message, "Zduplikowane rekordy w plikach wplaty1.txt i wplaty2.txt (1): W1#A1|2025") {
		t.Errorf("message = %q", hoaResult.Errors[0].Message)
	}
	if len(db.paymentsList) != 0 {
		t.Errorf("payments written = %d, want 0", len(db.paymentsList))
	}
}

func TestImportMissingFilesGroup(t *testing.T) {
	db := &fakeDB{}
	service := newService(db)
	result := service.Import(context.Background(), []dataimport.File{file("HOA1/wplaty.wmb", "20260101")}, options(false))
	hoaResult := result.Data.Results[0]
	if len(hoaResult.Errors) != 1 || hoaResult.Errors[0].Kind != dataimport.ErrorMissingFiles {
		t.Errorf("errors = %+v, want missing-files", hoaResult.Errors)
	}
}

func seedApartment(t *testing.T) *fakeDB {
	t.Helper()
	db := &fakeDB{hoas: []hoa.HomeownersAssociation{{ID: "hoa-db-HOA1", ExternalID: "HOA1", Name: "HOA1"}}}
	db.apartments = []apartments.Apartment{{
		ID: "apt-1", ExternalOwnerID: "W1", ExternalApartmentID: "A1", Owner: strp("Jan Kowalski"),
		Email: strp("mail@test.pl"), Address: strp("ul. Testowa"), Building: strp("1"), Number: "1",
		PostalCode: strp("00-001"), City: strp("Gdansk"), ShareNumerator: floatp(50.5), ShareDenominator: floatp(1000),
		IsActive: true, HomeownersAssociationID: "hoa-db-HOA1",
	}}
	from := time.Date(2025, 1, 1, 0, 0, 0, 0, time.Local)
	to := time.Date(2025, 1, 31, 0, 0, 0, 0, time.Local)
	for lineNo := 1; lineNo <= 60; lineNo++ {
		db.chargesList = append(db.chargesList, charges.Charge{
			ID: fmt.Sprintf("chg-%d", lineNo), ExternalLineNo: lineNo, ApartmentID: "apt-1",
			DateFrom: from, DateTo: to, Period: "202501", Description: "Czynsz",
			Quantity: decOf("1"), Unit: "szt", UnitPrice: decOf("10"), TotalAmount: decOf("10"),
		})
	}
	return db
}

func removalFiles() []dataimport.File {
	content := ""
	for lineNo := 1; lineNo <= 5; lineNo++ {
		content += chargeLine(fmt.Sprint(lineNo), "1", "10", "10")
	}
	return []dataimport.File{
		file("HOA1/lok.txt", lokLine()),
		file("HOA1/nal_czynsz.txt", content),
	}
}

func TestChargeRemovalHeldBackThenConfirmed(t *testing.T) {
	db := seedApartment(t)
	service := newService(db)
	result := service.Import(context.Background(), removalFiles(), options(false))
	hoaResult := result.Data.Results[0]
	if hoaResult.PendingChargeRemoval == nil || *hoaResult.PendingChargeRemoval != (dataimport.ChargeRemoval{Removed: 55, Kept: 5}) {
		t.Fatalf("pending = %+v, want {55 5}", hoaResult.PendingChargeRemoval)
	}
	if len(hoaResult.Errors) != 1 || hoaResult.Errors[0].Kind != dataimport.ErrorChargeRemovalUnconfirmed {
		t.Errorf("errors = %+v, want charge-removal-unconfirmed", hoaResult.Errors)
	}
	if len(result.Data.Errors) != 0 {
		t.Errorf("batch errors = %+v, held back HOA must not be a file error", result.Data.Errors)
	}
	if len(db.chargesList) != 60 {
		t.Errorf("stored charges = %d, want 60 (rolled back)", len(db.chargesList))
	}

	confirmed := options(false)
	confirmed.ConfirmedChargeRemovals = map[string]int{"HOA1": 55}
	result = service.Import(context.Background(), removalFiles(), confirmed)
	hoaResult = result.Data.Results[0]
	if !result.Data.Success {
		t.Fatalf("confirmed import = %+v, want success", result.Data)
	}
	if hoaResult.Charges == nil || hoaResult.Charges.Deleted != 55 || len(db.chargesList) != 5 {
		t.Errorf("deleted = %+v stored = %d, want 55 deleted and 5 left", hoaResult.Charges, len(db.chargesList))
	}
	removed := 0
	for _, warning := range hoaResult.Warnings {
		if warning.Kind == dataimport.WarningChargesRemoved {
			removed++
		}
	}
	if removed != 55 {
		t.Errorf("charges-removed warnings = %d, want 55", removed)
	}
}

func TestCleanImportDeletesExisting(t *testing.T) {
	db := seedApartment(t)
	db.notifications = []charges.Notification{{ID: "ntf-old", LineNo: 9, ApartmentID: "apt-1", Description: "Stare",
		Quantity: decOf("1"), Unit: "szt", UnitPrice: decOf("5"), TotalAmount: decOf("5")}}
	db.paymentsList = []payments.ImportedPayment{{ID: "pay-old", ApartmentID: "apt-1", Year: 2024,
		DateFrom: time.Date(2024, 1, 1, 0, 0, 0, 0, time.Local), DateTo: time.Date(2024, 12, 31, 0, 0, 0, 0, time.Local),
		MonthlyPayments: sharedpayments.Months{}, LegacyMonthlyCharges: sharedpayments.Months{}}}
	service := newService(db)
	result := service.Import(context.Background(), happyFiles(), options(true))
	if !result.Data.Success {
		t.Fatalf("clean import = %+v, want success", result.Data)
	}
	for _, charge := range db.chargesList {
		if charge.ID == "chg-1" {
			t.Errorf("old charge survived the clean import")
		}
	}
	if len(db.paymentsList) != 1 || db.paymentsList[0].Year != 2025 {
		t.Errorf("payments = %+v, want only the 2025 row", db.paymentsList)
	}
	if len(db.notifications) != 1 || db.notifications[0].LineNo != 1 {
		t.Errorf("notifications = %+v, want only the imported line", db.notifications)
	}
}

func TestTransactionFailureRollsBackHoa(t *testing.T) {
	db := &fakeDB{failPaymentCreate: true}
	service := newService(db)
	result := service.Import(context.Background(), happyFiles(), options(false))
	hoaResult := result.Data.Results[0]
	if result.Data.Success || len(hoaResult.Errors) != 1 || hoaResult.Errors[0].Kind != dataimport.ErrorTransaction {
		t.Fatalf("result = %+v, want one transaction error", hoaResult)
	}
	if len(db.hoas) != 0 || len(db.apartments) != 0 || len(db.chargesList) != 0 {
		t.Errorf("rollback left hoas=%d apartments=%d charges=%d, want 0", len(db.hoas), len(db.apartments), len(db.chargesList))
	}
}

func TestValidateFilesWritesNothing(t *testing.T) {
	db := &fakeDB{}
	service := newService(db)
	service.Runner = nil // any transaction attempt would panic
	files := []dataimport.File{
		file("HOA1/lok.txt", lokLine()),
		file("HOA1/wplaty.txt", paymentLine("50")),
	}
	result := service.ValidateFiles(context.Background(), files, options(false))
	if result.Data.Success {
		t.Fatalf("validation = %+v, want failure", result.Data)
	}
	if len(result.Data.Results[0].Errors) != 1 {
		t.Errorf("errors = %+v, want the balance mismatch", result.Data.Results[0].Errors)
	}
	if len(db.hoas) != 0 {
		t.Errorf("validation wrote an HOA")
	}
}

func seedStoredPayment() payments.ImportedPayment {
	jans := sharedpayments.Months{}
	jans[0] = decOf("100")
	return payments.ImportedPayment{
		ID: "pay-1", ApartmentID: "apt-1", Year: 2025,
		DateFrom: time.Date(2025, 1, 1, 0, 0, 0, 0, time.Local), DateTo: time.Date(2025, 12, 31, 0, 0, 0, 0, time.Local),
		OpeningDebt: decimal.Zero, OpeningSurplus: decimal.Zero, OpeningBalance: decimal.Zero,
		LegacyClosingBalance: decimal.Zero, MonthlyPayments: jans, LegacyMonthlyCharges: jans,
	}
}

func TestValidateDatabase(t *testing.T) {
	db := seedApartment(t)
	db.paymentsList = []payments.ImportedPayment{seedStoredPayment()}
	db.chargesList = []charges.Charge{{
		ID: "chg-jan", ExternalLineNo: 1, ApartmentID: "apt-1",
		DateFrom: time.Date(2025, 1, 1, 0, 0, 0, 0, time.Local), DateTo: time.Date(2025, 1, 31, 0, 0, 0, 0, time.Local),
		Period: "202501", Description: "Czynsz", Quantity: decOf("1"), Unit: "szt",
		UnitPrice: decOf("100"), TotalAmount: decOf("100"),
	}}
	service := newService(db)

	full := service.ValidateDatabase(context.Background(), false)
	if !full.OK || !full.Data.Result.Success || full.Data.FullValidationSkipped {
		t.Fatalf("full validation = %+v, want ok success", full)
	}
	hoaResult := full.Data.Result.Results[0]
	if len(hoaResult.YearBalances) != 1 || hoaResult.YearBalances[0].Status != dataimport.YearOK {
		t.Errorf("year balances = %+v, want one ok year", hoaResult.YearBalances)
	}

	skipped := service.ValidateDatabase(context.Background(), true)
	if !skipped.Data.FullValidationSkipped || !skipped.Data.Result.Success {
		t.Errorf("skipped validation = %+v, want skipped success", skipped.Data)
	}
	if len(skipped.Data.Result.Results[0].Errors) != 0 || len(skipped.Data.Result.Results[0].Warnings) != 0 {
		t.Errorf("skipped result = %+v, want no findings", skipped.Data.Result.Results[0])
	}

	broken := seedStoredPayment()
	broken.LegacyClosingBalance = decOf("50")
	db.paymentsList = []payments.ImportedPayment{broken}
	failed := service.ValidateDatabase(context.Background(), false)
	if failed.Data.Result.Success {
		t.Errorf("validation of a broken closing balance = %+v, want failure", failed.Data)
	}
	if len(failed.Data.Result.Results[0].Errors) != 1 || failed.Data.Result.Results[0].Errors[0].Kind != dataimport.ErrorBalanceMismatch {
		t.Errorf("errors = %+v, want balance-mismatch", failed.Data.Result.Results[0].Errors)
	}
}

func TestValidateDatabaseLoadsGoldenStyleFiles(t *testing.T) {
	// The balance-mismatch-blocks golden corpus: two consistent years pass,
	// the third row (delta 0.02) blocks.
	db := &fakeDB{}
	service := newService(db)
	files := []dataimport.File{
		file("HOA1/lok.txt", lokLine()),
		file("HOA1/wplaty.txt", paymentLine("0")+"W1#A1#2026#01/01/2026#31/12/2026#0#0#0#0#100#100#0#0#0#0#0#0#0#0#0#0#0#0#0#0#0#0#0#0#0#0#0#0#-0,02\n"),
	}
	result := service.ValidateFiles(context.Background(), files, options(false))
	if result.Data.Success {
		t.Errorf("validation = %+v, want the 2026 row blocked", result.Data)
	}
}
