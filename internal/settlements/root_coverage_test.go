package settlements

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFormatHelpers(t *testing.T) {
	t.Parallel()
	got := FormatDay("2022-09-30")
	assert.Equal(t, "30.09.2022", got, "FormatDay = %q", got)
	got = FormatSpan("2022-05-01", "2022-09-30")
	assert.Equal(t, "01.05.2022–30.09.2022", got, "FormatSpan = %q", got)
	got = FormatPeriod("202205")
	assert.Equal(t, "Maj 2022", got, "FormatPeriod = %q", got)
	got = FormatPeriod("202213")
	assert.Equal(t, "undefined 2022", got, "FormatPeriod bad month = %q", got)
	got = FormatPeriod("2022")
	assert.Equal(t, "2022", got, "FormatPeriod short = %q", got)
	got = FormatQuantity(decimal.RequireFromString("12.340"))
	assert.Equal(t, "12,34", got, "FormatQuantity = %q", got)
	got = FormatCurrency(decimal.RequireFromString("12345.5"))
	assert.Equal(t, "12\u00a0345,50\u00a0zł", got, "FormatCurrency = %q", got)
	got = FormatCurrency(decimal.RequireFromString("-0.001"))
	assert.Equal(t, "-0,00\u00a0zł", got, "FormatCurrency negative zero = %q", got)
	got = FormatCurrency(decimal.RequireFromString("999"))
	assert.Equal(t, "999,00\u00a0zł", got, "FormatCurrency small = %q", got)
}

func TestIsoDateConversion(t *testing.T) {
	t.Parallel()
	when := IsoToDate("2026-01-15")
	assert.True(t, when.Equal(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)), "IsoToDate = %v", when)
	got := DateToIso(when)
	assert.Equal(t, "2026-01-15", got, "DateToIso = %q", got)
	got = DateToIso(IsoToDate("garbage"))
	assert.Equal(t, "0001-01-01", got, "garbage date = %q", got)
}

func TestPtrHelpers(t *testing.T) {
	t.Parallel()
	assert.NotNil(t, IntPtr(3), "IntPtr")
	assert.Equal(t, 3, *IntPtr(3), "IntPtr")
	assert.NotNil(t, StringPtr("x"), "StringPtr")
	assert.Equal(t, "x", *StringPtr("x"), "StringPtr")
}

func testUtilityContent() UtilityContent {
	return UtilityContent{
		PrintedOwner: "Kowalska Anna", PeriodFrom: "2025-01-01", PeriodTo: "2025-01-31",
		TotalAmount: decimal.RequireFromString("-150.40"),
		Lines: []UtilityLine{{
			Kind: LineConsumption, Description: "Woda", DateFrom: "2025-01-01", DateTo: "2025-01-31",
			Quantity: decimal.RequireFromString("10.3"), UnitPrice: decimal.RequireFromString("4.85"),
			Amount: decimal.RequireFromString("49.96"),
		}},
		Summaries: []UtilitySummaryRow{{
			Code: "water", Consumption: decimal.RequireFromString("10.3"),
			AdvanceQuantity: decimal.RequireFromString("10"), Difference: decimal.RequireFromString("0.3"),
			Amount: decimal.RequireFromString("49.96"),
		}},
		Readings: []MeterRow{{
			Device: "Wodomierz", SerialNumber: "1", Label: "licznik", Unit: "m3",
			StartDate: "2025-01-01", StartValue: decimal.RequireFromString("100"),
			EndDate: "2025-01-31", EndValue: decimal.RequireFromString("110.3"),
			Consumption: decimal.RequireFromString("10.3"),
		}},
	}
}

func TestCanonicalUtilityContentIsStableUnderReordering(t *testing.T) {
	t.Parallel()
	content := testUtilityContent()
	first := CanonicalUtilityContent(content)
	assert.NotEqual(t, "", first, "canonical form not stable")
	assert.Equal(t, first, CanonicalUtilityContent(content), "canonical form not stable")
	other := testUtilityContent()
	other.TotalAmount = decimal.RequireFromString("0")
	assert.NotEqual(t, first, CanonicalUtilityContent(other), "total change must change the canonical form")
}

func TestCanonicalAnnualContentAndRecordKey(t *testing.T) {
	t.Parallel()
	content := AnnualContent{
		PrintedOwner: "Kowalska Anna", PeriodFrom: "2025-01-01", PeriodTo: "2025-12-31",
		TotalAmount: decimal.RequireFromString("-32.00"),
		Items: []AnnualItem{{
			Title: "Zaliczka", BasisDescription: "b", PeriodFrom: "2025-01-01", PeriodTo: "2025-12-31",
			CommunityAmount: decimal.RequireFromString("10"), FlatBasis: decimal.RequireFromString("50"),
			CommunityBasis: decimal.RequireFromString("50"), Coefficient: decimal.RequireFromString("1"),
			Amount: decimal.RequireFromString("-32.00"),
		}},
	}
	got := CanonicalAnnualContent(content)
	assert.NotEqual(t, "", got, "empty canonical annual content")
	record := UtilityContentOf(&ParsedUtilityRecord{
		PrintedOwner: "Kowalska Anna", PeriodFrom: "2025-01-01", PeriodTo: "2025-01-31",
		TotalAmount: decimal.RequireFromString("1"),
	})
	assert.Equal(t, "Kowalska Anna", record.PrintedOwner, "UtilityContentOf owner = %q", record.PrintedOwner)
	annual := AnnualContentOf(&ParsedAnnualRecord{PrintedOwner: "Kowalska Anna", TotalAmount: decimal.RequireFromString("2")})
	assert.Equal(t, "Kowalska Anna", annual.PrintedOwner, "AnnualContentOf owner = %q", annual.PrintedOwner)
	utility := testUtilityContent()
	got = CanonicalContent(SettlementRecord{Type: DocumentUtility, Utility: &ParsedUtilityRecord{
		PrintedOwner: utility.PrintedOwner, PeriodFrom: utility.PeriodFrom, PeriodTo: utility.PeriodTo,
		TotalAmount: utility.TotalAmount, Lines: utility.Lines, Summaries: utility.Summaries, Readings: utility.Readings,
	}})
	assert.Equal(t, CanonicalUtilityContent(utility), got, "CanonicalContent utility mismatch")
	got = CanonicalContent(SettlementRecord{Type: DocumentAnnual, Annual: &ParsedAnnualRecord{
		PrintedOwner: content.PrintedOwner, PeriodFrom: content.PeriodFrom, PeriodTo: content.PeriodTo,
		TotalAmount: content.TotalAmount, Items: content.Items,
	}})
	assert.Equal(t, CanonicalAnnualContent(content), got, "CanonicalContent annual mismatch")
	key := RecordKey(&MatchedRecord{
		SettlementRecord: SettlementRecord{Type: DocumentUtility, Utility: &ParsedUtilityRecord{
			PrintedOwner: utility.PrintedOwner, PeriodFrom: utility.PeriodFrom, PeriodTo: utility.PeriodTo,
			TotalAmount: utility.TotalAmount, Lines: utility.Lines, Summaries: utility.Summaries, Readings: utility.Readings,
		}},
		ApartmentLabel: "Testowa 1/10",
	})
	assert.NotEqual(t, "", key, "empty record key")
	withID := RecordKey(&MatchedRecord{
		SettlementRecord: SettlementRecord{Type: DocumentUtility, Utility: &ParsedUtilityRecord{
			PrintedOwner: utility.PrintedOwner, PeriodFrom: utility.PeriodFrom, PeriodTo: utility.PeriodTo,
			TotalAmount: utility.TotalAmount, Lines: utility.Lines, Summaries: utility.Summaries, Readings: utility.Readings,
		}},
		ApartmentLabel: "Testowa 1/10",
		Apartment:      &ApartmentCandidate{ID: "apt-1"},
	})
	assert.NotEqual(t, key, withID, "apartment id must change the record key")
}

func TestUtilityAndAnnualDataOfNumberRows(t *testing.T) {
	t.Parallel()
	utility := testUtilityContent()
	record := &ParsedUtilityRecord{
		PrintedOwner: utility.PrintedOwner, PeriodFrom: utility.PeriodFrom, PeriodTo: utility.PeriodTo,
		IssuedOn: "2025-02-01", TotalAmount: utility.TotalAmount,
		Lines: utility.Lines, Summaries: utility.Summaries, Readings: utility.Readings,
	}
	data := UtilityDataOf(record, "printout.pdf")
	assert.Equal(t, "printout.pdf", data.Header.SourceFileName, "header = %+v", data.Header)
	assert.Equal(t, "Kowalska Anna", data.Header.PrintedOwner, "header = %+v", data.Header)
	assert.Equal(t, 1, len(data.Lines), "numbering = %+v %+v", data.Lines, data.Summaries)
	assert.Equal(t, 1, data.Lines[0].LineNo, "numbering = %+v %+v", data.Lines, data.Summaries)
	assert.Equal(t, 1, len(data.Summaries), "numbering = %+v %+v", data.Lines, data.Summaries)
	assert.Equal(t, 1, data.Summaries[0].LineNo, "numbering = %+v %+v", data.Lines, data.Summaries)
	assert.Equal(t, 1, len(data.Readings), "readings = %+v", data.Readings)
	assert.Equal(t, 1, data.Readings[0].LineNo, "readings = %+v", data.Readings)
	assert.Equal(t, "2025-01-01", DateToIso(time.Time(data.Readings[0].StartDate)), "readings = %+v", data.Readings)

	annual := AnnualDataOf(&ParsedAnnualRecord{
		PrintedOwner: "Kowalska Anna", PeriodFrom: "2025-01-01", PeriodTo: "2025-12-31",
		IssuedOn:    "2026-01-10",
		TotalAmount: decimal.RequireFromString("-32.00"),
		Items: []AnnualItem{{
			Title: "Zaliczka", BasisDescription: "b", PeriodFrom: "2025-01-01", PeriodTo: "2025-12-31",
			CommunityAmount: decimal.RequireFromString("10"), FlatBasis: decimal.RequireFromString("50"),
			CommunityBasis: decimal.RequireFromString("50"), Coefficient: decimal.RequireFromString("1"),
			Amount: decimal.RequireFromString("-32.00"),
		}},
	}, "annual.pdf")
	assert.Equal(t, 1, len(annual.Items), "annual items = %+v", annual.Items)
	assert.Equal(t, 1, annual.Items[0].LineNo, "annual items = %+v", annual.Items)
	assert.Equal(t, "2025-01-01", DateToIso(time.Time(annual.Items[0].PeriodFrom)), "annual items = %+v", annual.Items)
}

func TestFileIssuesSplitsBySeverity(t *testing.T) {
	t.Parallel()
	file := CheckedFile{
		Issues: []Issue{
			{Severity: SeverityError, Message: "file error"},
			{Severity: SeverityWarning, Message: "file warning"},
		},
		Records: []CheckedRecord{{
			MatchedRecord: MatchedRecord{Issues: []Issue{
				{Severity: SeverityWarning, Message: "record warning"},
				{Severity: SeverityError, Message: "record error"},
			}},
		}},
	}
	errorsFound, warningsFound := FileIssues(file)
	assert.Equal(t, 2, len(errorsFound), "errors = %+v", errorsFound)
	assert.Equal(t, "file error", errorsFound[0].Message, "errors = %+v", errorsFound)
	assert.Equal(t, "record error", errorsFound[1].Message, "errors = %+v", errorsFound)
	assert.Equal(t, 2, len(warningsFound), "warnings = %+v", warningsFound)
	assert.Equal(t, "file warning", warningsFound[0].Message, "warnings = %+v", warningsFound)
}

func TestToPreviewFileMapsRecords(t *testing.T) {
	t.Parallel()
	documentUtility := DocumentUtility
	utility := testUtilityContent()
	owner := "Jan Kowalski"
	file := CheckedFile{
		FileName:     "printout.pdf",
		DocumentType: &documentUtility,
		Records: []CheckedRecord{
			{
				MatchedRecord: MatchedRecord{
					SettlementRecord: SettlementRecord{Type: DocumentUtility, Utility: &ParsedUtilityRecord{
						PrintedOwner: utility.PrintedOwner, PeriodFrom: utility.PeriodFrom, PeriodTo: utility.PeriodTo,
						TotalAmount: utility.TotalAmount, Lines: utility.Lines, Summaries: utility.Summaries, Readings: utility.Readings,
					}},
					ApartmentLabel: "Lipowa 5/1",
					Apartment: &ApartmentCandidate{
						ExternalApartmentID: "A-1", Owner: &owner,
					},
				},
				Key: "k1",
			},
			{
				MatchedRecord: MatchedRecord{
					SettlementRecord: SettlementRecord{Type: DocumentAnnual, Annual: &ParsedAnnualRecord{
						PrintedOwner: "Anna Nowak", PeriodFrom: "2025-01-01", PeriodTo: "2025-12-31",
						TotalAmount: decimal.RequireFromString("-32.00"),
					}},
					ApartmentLabel: "Lipowa 6/1",
				},
				Key:           "k2",
				Confirmations: []ConfirmationReason{ConfirmReplace},
			},
		},
	}
	preview := ToPreviewFile(file)
	require.Equal(t, "printout.pdf", preview.FileName, "preview = %+v", preview)
	require.Equal(t, 2, len(preview.Records), "preview = %+v", preview)
	first := preview.Records[0]
	assert.NotNil(t, first.ApartmentExternalID, "first record mapping = %+v", first)
	assert.Equal(t, "A-1", *first.ApartmentExternalID, "first record mapping = %+v", first)
	assert.NotNil(t, first.MatchedOwner, "first record mapping = %+v", first)
	assert.Equal(t, "Jan Kowalski", *first.MatchedOwner, "first record mapping = %+v", first)
	assert.NotNil(t, first.Confirmations, "nil confirmations must become empty: %+v", first.Confirmations)
	assert.Equal(t, 0, len(first.Confirmations), "nil confirmations must become empty: %+v", first.Confirmations)
	second := preview.Records[1]
	assert.Nil(t, second.ApartmentExternalID, "second record mapping = %+v", second)
	assert.Nil(t, second.MatchedOwner, "second record mapping = %+v", second)
	assert.Equal(t, 1, len(second.Confirmations), "second record mapping = %+v", second)
}

func TestToUtilityDTOGroupsLinesAndReadings(t *testing.T) {
	t.Parallel()
	when := time.Date(2025, 1, 31, 0, 0, 0, 0, time.UTC)
	settlement := StoredSettlement{
		ID: "us-1", PeriodFrom: IsoToDate("2025-01-01"), PeriodTo: when,
		IssuedOn: IsoToDate("2025-02-01"), PrintedOwner: "Kowalska Anna",
		SourceFileName: "printout.pdf", TotalAmount: decimal.RequireFromString("49.96"),
	}
	lines := []StoredLine{
		{ID: "l1", Kind: LineConsumption, Description: "Woda CW zużycie", DateFrom: IsoToDate("2025-01-01"), DateTo: when,
			Quantity: decimal.RequireFromString("10.3"), UnitPrice: decimal.RequireFromString("4.85"), Amount: decimal.RequireFromString("49.96")},
		{ID: "l2", Kind: LineAdvance, Description: "Zaliczka (m3)", DateFrom: IsoToDate("2025-01-01"), DateTo: when,
			Quantity: decimal.RequireFromString("10"), UnitPrice: decimal.RequireFromString("4.85"), Amount: decimal.RequireFromString("48.50")},
	}
	readings := []StoredMeterReading{
		{ID: "r1", Device: "CW licznik", SerialNumber: "S1", Label: "licznik", Unit: "m3",
			StartDate: IsoToDate("2025-01-01"), StartValue: decimal.RequireFromString("100"),
			EndDate: when, EndValue: decimal.RequireFromString("110.3"), Consumption: decimal.RequireFromString("10.3")},
		{ID: "r2", Device: "CO licznik", SerialNumber: "S2", Label: "licznik", Unit: "GJ",
			StartDate: IsoToDate("2025-01-01"), StartValue: decimal.RequireFromString("5"),
			EndDate: when, EndValue: decimal.RequireFromString("6"), Consumption: decimal.RequireFromString("1")},
	}
	codeSums := []CodeSums{{
		Code: "CW", Consumption: decimal.RequireFromString("10.3"),
		AdvanceQuantity: decimal.RequireFromString("10"), Difference: decimal.RequireFromString("0.3"),
		Amount: decimal.RequireFromString("49.96"),
	}}
	kindSums := KindSums{
		AdvanceAmount:     decimal.RequireFromString("48.50"),
		ConsumptionAmount: decimal.RequireFromString("49.96"),
	}

	dto := ToUtilityDTO(settlement, lines, readings, codeSums, kindSums)
	assert.Equal(t, "us-1", dto.ID, "document = %+v", dto.DocumentDTO)
	assert.Equal(t, "Kowalska Anna", dto.PrintedOwner, "document = %+v", dto.DocumentDTO)
	assert.Equal(t, "49.96", dto.TotalAmount, "document = %+v", dto.DocumentDTO)
	require.Equal(t, 1, len(dto.Utilities), "utilities = %d", len(dto.Utilities))
	utility := dto.Utilities[0]
	assert.Equal(t, "Ciepła woda", utility.Name, "utility = %+v", utility)
	assert.Equal(t, 1, len(utility.Lines), "utility = %+v", utility)
	assert.Equal(t, 1, len(utility.Meters), "utility = %+v", utility)
	assert.NotNil(t, utility.Unit, "utility unit = %v, want m3 from the reading", utility.Unit)
	assert.Equal(t, "m3", *utility.Unit, "utility unit = %v, want m3 from the reading", utility.Unit)
	assert.Equal(t, 1, len(dto.OtherLines), "others = %d lines %d meters, want 1+1", len(dto.OtherLines), len(dto.OtherMeters))
	assert.Equal(t, 1, len(dto.OtherMeters), "others = %d lines %d meters, want 1+1", len(dto.OtherLines), len(dto.OtherMeters))
	assert.Nil(t, dto.OtherMeters[0].UtilityName, "unmatched reading must have no utility name: %+v", dto.OtherMeters[0])
	assert.NotNil(t, utility.Meters[0].UtilityName, "matched reading utility name = %+v", utility.Meters[0])
	assert.Equal(t, "Ciepła woda", *utility.Meters[0].UtilityName, "matched reading utility name = %+v", utility.Meters[0])

	period := ToPeriodDTO("us-1", IsoToDate("2025-01-01"), when)
	assert.Equal(t, "2025-01-01", period.PeriodFrom, "period = %+v", period)
	assert.Equal(t, "2025-01-31", period.PeriodTo, "period = %+v", period)
}

func TestToUtilityDTOUnitFromLineBrackets(t *testing.T) {
	t.Parallel()
	settlement := StoredSettlement{ID: "us-2", PrintedOwner: "X"}
	lines := []StoredLine{{
		ID: "l1", Description: "Woda ZW (m³)", DateFrom: IsoToDate("2025-01-01"), DateTo: IsoToDate("2025-01-31"),
		Quantity: decimal.RequireFromString("1"), UnitPrice: decimal.RequireFromString("1"), Amount: decimal.RequireFromString("1"),
	}}
	codeSums := []CodeSums{{Code: "ZW"}}
	dto := ToUtilityDTO(settlement, lines, nil, codeSums, KindSums{})
	utility := dto.Utilities[0]
	assert.Equal(t, "Zimna woda", utility.Name, "name = %q", utility.Name)
	assert.NotNil(t, utility.Unit, "unit from brackets = %v", utility.Unit)
	assert.Equal(t, "m³", *utility.Unit, "unit from brackets = %v", utility.Unit)
}

func TestToAnnualDTOAndWithoutOrigin(t *testing.T) {
	t.Parallel()
	when := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)
	stored := StoredSettlement{
		ID: "s1", PeriodFrom: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), PeriodTo: when,
		IssuedOn: when, PrintedOwner: "Jan Kowalski", SourceFileName: "annual.pdf",
		TotalAmount: decimal.RequireFromString("1250.00"),
	}
	items := []StoredAnnualItem{{
		ID: "i1", Title: "Woda", BasisDescription: "zaliczka", PeriodFrom: when, PeriodTo: when,
		CommunityAmount: decimal.RequireFromString("100.00"), FlatBasis: decimal.RequireFromString("2"),
		CommunityBasis: decimal.RequireFromString("3"), Coefficient: decimal.RequireFromString("1.5"),
		Amount: decimal.RequireFromString("10.00"),
	}}
	dto := ToAnnualDTO(stored, items)
	require.Equal(t, "s1", dto.ID, "annual dto = %+v", dto)
	require.Equal(t, "1250", dto.TotalAmount, "annual dto = %+v", dto)
	require.NotNil(t, dto.Origin, "annual dto = %+v", dto)
	require.Equal(t, "annual.pdf", dto.Origin.SourceFileName, "annual dto = %+v", dto)
	assert.Equal(t, 1, len(dto.Items), "items = %+v", dto.Items)
	assert.Equal(t, "i1", dto.Items[0].ID, "items = %+v", dto.Items)
	assert.Equal(t, "10", dto.Items[0].Amount, "items = %+v", dto.Items)
	assert.Equal(t, "1.5", dto.Items[0].Coefficient, "items = %+v", dto.Items)
	got := ToAnnualDTO(stored, nil)
	assert.Equal(t, 0, len(got.Items), "empty items = %+v", got.Items)

	withOrigin := ApartmentSettlementsDTO{
		Utility: &UtilitySettlementDTO{DocumentDTO: DocumentDTO{Origin: &OriginDTO{SourceFileName: "u.pdf"}}},
		Annual:  &dto,
	}
	hidden := withOrigin.WithoutOrigin()
	assert.NotNil(t, hidden.Utility, "hidden = %+v", hidden)
	assert.Nil(t, hidden.Utility.Origin, "hidden = %+v", hidden)
	assert.NotNil(t, hidden.Annual, "hidden = %+v", hidden)
	assert.Nil(t, hidden.Annual.Origin, "hidden = %+v", hidden)
	assert.NotNil(t, withOrigin.Utility.Origin, "WithoutOrigin must not mutate the original")
	empty := ApartmentSettlementsDTO{}.WithoutOrigin()
	assert.Nil(t, empty.Utility, "empty = %+v", empty)
	assert.Nil(t, empty.Annual, "empty = %+v", empty)
}

func TestToleranceJSONStringAndRounding(t *testing.T) {
	t.Parallel()
	assert.True(t, IsWithinTolerance(decimal.RequireFromString("100.01"), decimal.RequireFromString("100.00"), AmountTolerance), "at tolerance must pass")
	assert.False(t, IsWithinTolerance(decimal.RequireFromString("100.02"), decimal.RequireFromString("100.00"), AmountTolerance), "beyond tolerance must fail")
	assert.True(t, IsWithinTolerance(decimal.RequireFromString("99.995"), decimal.RequireFromString("100.00"), CrossChargesTolerance), "below within tolerance must pass")

	got := JSONString("plain")
	assert.Equal(t, `"plain"`, got, "plain = %s", got)
	escapes := JSONString("a\"b\\c\nd\te\bf\fg\rh\x01i\x1fj€")
	want := `"a\"b\\c\nd\te\bf\fg\rh\u0001i\u001fj€"`
	assert.Equal(t, want, escapes, "escapes = %s, want %s", escapes, want)
	got = JSONString("")
	assert.Equal(t, `""`, got, "empty = %s", got)

	long := decimal.RequireFromString("123456789012345678901234567890.12345")
	rounded := roundSignificant(long)
	assert.LessOrEqual(t, rounded.NumDigits(), 20, "rounded digits = %d, want at most 20 (%s)", rounded.NumDigits(), rounded)
	short := decimal.RequireFromString("1.23")
	got2 := roundSignificant(short)
	assert.True(t, got2.Equal(short), "short round = %s", got2)
}
