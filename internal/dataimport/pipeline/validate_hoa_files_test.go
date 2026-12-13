package pipeline

import (
	"testing"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/parse"
)

func TestRunValidatorsPaths(t *testing.T) {
	result := &dataimport.HOAImportResult{}
	if !RunValidators(nil, nil, result) || len(result.Warnings) != 0 || len(result.Errors) != 0 {
		t.Fatalf("both nil must pass untouched: %+v", result)
	}

	// A charge whose total disagrees with quantity x unit price warns.
	badCharge := parse.ChargeEntry{
		ID: "W001", ApartmentExternalID: "APT001", Period: "202501", LineNo: 1,
		Quantity: decimal.NewFromInt(2), UnitPrice: decimal.NewFromInt(10), TotalAmount: decimal.NewFromInt(99),
	}
	result = &dataimport.HOAImportResult{}
	if !RunValidators([]parse.ChargeEntry{badCharge}, nil, result) {
		t.Fatalf("warning-only charges must pass: %+v", result)
	}
	if len(result.Warnings) == 0 {
		t.Error("mismatched line total must warn")
	}

	// A payment whose closing balance does not add up blocks the import.
	badPayment := parse.PaymentEntry{
		ExternalID: "W001", ApartmentCode: "APT001", Year: 2025,
		OpeningBalance: decimal.NewFromInt(100), ClosingBalance: decimal.NewFromInt(999),
	}
	result = &dataimport.HOAImportResult{}
	if RunValidators(nil, []parse.PaymentEntry{badPayment}, result) {
		t.Fatal("mismatched payment must block")
	}
	if len(result.Errors) == 0 {
		t.Error("blocking payment must add an error")
	}

	// Both kinds present and consistent: passes, cross-file checks run.
	okPayment := parse.PaymentEntry{
		ExternalID: "W001", ApartmentCode: "APT001", Year: 2025,
		OpeningBalance: decimal.NewFromInt(100), ClosingBalance: decimal.NewFromInt(100),
	}
	result = &dataimport.HOAImportResult{}
	if !RunValidators([]parse.ChargeEntry{badCharge}, []parse.PaymentEntry{okPayment}, result) {
		t.Fatalf("consistent entries must pass: %+v", result)
	}
}

func TestValidateHOAFilesGates(t *testing.T) {
	duplicate := ParsedHOAFiles{DuplicateErrors: []dataimport.ImportErrorItem{{Message: "duplikat"}}}
	result := &dataimport.HOAImportResult{}
	if ValidateHOAFiles(duplicate, result, dataimport.ImportOptions{}) {
		t.Fatal("duplicates must stop validation")
	}
	if len(result.Errors) != 1 || result.Errors[0].Message != "duplikat" {
		t.Errorf("errors = %+v", result.Errors)
	}

	skipped := ParsedHOAFiles{ChargeEntries: []parse.ChargeEntry{{ID: "W001", TotalAmount: decimal.NewFromInt(99), Quantity: decimal.NewFromInt(2), UnitPrice: decimal.NewFromInt(10)}}}
	result = &dataimport.HOAImportResult{}
	if !ValidateHOAFiles(skipped, result, dataimport.ImportOptions{SkipValidation: true}) {
		t.Fatal("skip-validation must pass")
	}
	if len(result.Warnings) != 0 {
		t.Errorf("skip-validation must not warn: %+v", result.Warnings)
	}

	result = &dataimport.HOAImportResult{}
	if !ValidateHOAFiles(skipped, result, dataimport.ImportOptions{}) {
		t.Fatal("validating must pass with warnings only")
	}
	if len(result.Warnings) == 0 {
		t.Error("validation without skip must warn about the line total")
	}
}

func TestSkippedSourcesAndYearEntries(t *testing.T) {
	parsed := ParsedHOAFiles{
		ChargeEntries: []parse.ChargeEntry{
			{ID: "W001", ApartmentExternalID: "APT001"},
			{ID: "W002", ApartmentExternalID: "APT002"},
		},
		Notifications: &NotificationData{Entries: []parse.NotificationEntry{
			{ExternalID: "W001", ApartmentCode: "APT001"},
		}},
		Payments: []parse.PaymentEntry{
			{ExternalID: "W003", ApartmentCode: "APT003", Year: 2024, OpeningBalance: decimal.NewFromInt(5)},
		},
	}
	sources := SkippedSources(parsed)
	if len(sources.Charges) != 2 || sources.Charges[1].OwnerID != "W002" || sources.Charges[1].ApartmentID != "APT002" {
		t.Errorf("charges = %+v", sources.Charges)
	}
	if len(sources.Notifications) != 1 || sources.Notifications[0].OwnerID != "W001" {
		t.Errorf("notifications = %+v", sources.Notifications)
	}
	if len(sources.Payments) != 1 || sources.Payments[0].ApartmentID != "APT003" {
		t.Errorf("payments = %+v", sources.Payments)
	}

	withoutNotifications := SkippedSources(ParsedHOAFiles{})
	if len(withoutNotifications.Charges) != 0 || len(withoutNotifications.Notifications) != 0 || len(withoutNotifications.Payments) != 0 {
		t.Errorf("empty = %+v", withoutNotifications)
	}

	years := YearEntries(parsed.Payments)
	if len(years) != 1 || years[0].ExternalID != "W003" || years[0].Year != 2024 || years[0].OpeningBalance.String() != "5" {
		t.Errorf("years = %+v", years)
	}
	if got := YearEntries(nil); len(got) != 0 {
		t.Errorf("empty years = %+v", got)
	}
}
