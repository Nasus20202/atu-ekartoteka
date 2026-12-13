package pipeline

import (
	"testing"

	"github.com/shopspring/decimal"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/parse"

	"github.com/stretchr/testify/require"
)

func TestRunValidatorsPaths(t *testing.T) {
	t.Parallel()
	result := &dataimport.HOAImportResult{}
	require.True(t, RunValidators(nil, nil, result), "both nil must pass untouched: %+v", result)
	require.Equal(t, 0, len(result.Warnings), "both nil must pass untouched: %+v", result)
	require.Equal(t, 0, len(result.Errors), "both nil must pass untouched: %+v", result)

	// A charge whose total disagrees with quantity x unit price warns.
	badCharge := parse.ChargeEntry{
		ID: "W001", ApartmentExternalID: "APT001", Period: "202501", LineNo: 1,
		Quantity: decimal.NewFromInt(2), UnitPrice: decimal.NewFromInt(10), TotalAmount: decimal.NewFromInt(99),
	}
	result = &dataimport.HOAImportResult{}
	require.True(t, RunValidators([]parse.ChargeEntry{badCharge}, nil, result), "warning-only charges must pass: %+v", result)
	assert.NotEqual(t, 0, len(result.Warnings), "mismatched line total must warn")

	// A payment whose closing balance does not add up blocks the import.
	badPayment := parse.PaymentEntry{
		ExternalID: "W001", ApartmentCode: "APT001", Year: 2025,
		OpeningBalance: decimal.NewFromInt(100), ClosingBalance: decimal.NewFromInt(999),
	}
	result = &dataimport.HOAImportResult{}
	assert.False(t, RunValidators(nil, []parse.PaymentEntry{badPayment}, result), "mismatched payment must block")
	assert.NotEqual(t, 0, len(result.Errors), "blocking payment must add an error")

	// Both kinds present and consistent: passes, cross-file checks run.
	okPayment := parse.PaymentEntry{
		ExternalID: "W001", ApartmentCode: "APT001", Year: 2025,
		OpeningBalance: decimal.NewFromInt(100), ClosingBalance: decimal.NewFromInt(100),
	}
	result = &dataimport.HOAImportResult{}
	require.True(t, RunValidators([]parse.ChargeEntry{badCharge}, []parse.PaymentEntry{okPayment}, result), "consistent entries must pass: %+v", result)
}

func TestValidateHOAFilesGates(t *testing.T) {
	t.Parallel()
	duplicate := ParsedHOAFiles{DuplicateErrors: []dataimport.ImportErrorItem{{Message: "duplikat"}}}
	result := &dataimport.HOAImportResult{}
	assert.False(t, ValidateHOAFiles(duplicate, result, dataimport.ImportOptions{}), "duplicates must stop validation")
	assert.Equal(t, 1, len(result.Errors), "errors = %+v", result.Errors)
	assert.Equal(t, "duplikat", result.Errors[0].Message, "errors = %+v", result.Errors)

	skipped := ParsedHOAFiles{ChargeEntries: []parse.ChargeEntry{{ID: "W001", TotalAmount: decimal.NewFromInt(99), Quantity: decimal.NewFromInt(2), UnitPrice: decimal.NewFromInt(10)}}}
	result = &dataimport.HOAImportResult{}
	require.True(t, ValidateHOAFiles(skipped, result, dataimport.ImportOptions{SkipValidation: true}), "skip-validation must pass")
	assert.Equal(t, 0, len(result.Warnings), "skip-validation must not warn: %+v", result.Warnings)

	result = &dataimport.HOAImportResult{}
	require.True(t, ValidateHOAFiles(skipped, result, dataimport.ImportOptions{}), "validating must pass with warnings only")
	assert.NotEqual(t, 0, len(result.Warnings), "validation without skip must warn about the line total")
}

func TestSkippedSourcesAndYearEntries(t *testing.T) {
	t.Parallel()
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
	assert.Equal(t, 2, len(sources.Charges), "charges = %+v", sources.Charges)
	assert.Equal(t, "W002", sources.Charges[1].OwnerID, "charges = %+v", sources.Charges)
	assert.Equal(t, "APT002", sources.Charges[1].ApartmentID, "charges = %+v", sources.Charges)
	assert.Equal(t, 1, len(sources.Notifications), "notifications = %+v", sources.Notifications)
	assert.Equal(t, "W001", sources.Notifications[0].OwnerID, "notifications = %+v", sources.Notifications)
	assert.Equal(t, 1, len(sources.Payments), "payments = %+v", sources.Payments)
	assert.Equal(t, "APT003", sources.Payments[0].ApartmentID, "payments = %+v", sources.Payments)

	withoutNotifications := SkippedSources(ParsedHOAFiles{})
	assert.Equal(t, 0, len(withoutNotifications.Charges), "empty = %+v", withoutNotifications)
	assert.Equal(t, 0, len(withoutNotifications.Notifications), "empty = %+v", withoutNotifications)
	assert.Equal(t, 0, len(withoutNotifications.Payments), "empty = %+v", withoutNotifications)

	years := YearEntries(parsed.Payments)
	assert.Equal(t, 1, len(years), "years = %+v", years)
	assert.Equal(t, "W003", years[0].ExternalID, "years = %+v", years)
	assert.Equal(t, 2024, years[0].Year, "years = %+v", years)
	assert.Equal(t, "5", years[0].OpeningBalance.String(), "years = %+v", years)
	got := YearEntries(nil)
	assert.Equal(t, 0, len(got), "empty years = %+v", got)
}
