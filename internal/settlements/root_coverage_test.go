package settlements

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func TestFormatHelpers(t *testing.T) {
	if got := FormatDay("2022-09-30"); got != "30.09.2022" {
		t.Errorf("FormatDay = %q", got)
	}
	if got := FormatSpan("2022-05-01", "2022-09-30"); got != "01.05.2022–30.09.2022" {
		t.Errorf("FormatSpan = %q", got)
	}
	if got := FormatPeriod("202205"); got != "Maj 2022" {
		t.Errorf("FormatPeriod = %q", got)
	}
	if got := FormatPeriod("202213"); got != "undefined 2022" {
		t.Errorf("FormatPeriod bad month = %q", got)
	}
	if got := FormatPeriod("2022"); got != "2022" {
		t.Errorf("FormatPeriod short = %q", got)
	}
	if got := FormatQuantity(decimal.RequireFromString("12.340")); got != "12,34" {
		t.Errorf("FormatQuantity = %q", got)
	}
	if got := FormatCurrency(decimal.RequireFromString("12345.5")); got != "12\u00a0345,50\u00a0zł" {
		t.Errorf("FormatCurrency = %q", got)
	}
	if got := FormatCurrency(decimal.RequireFromString("-0.001")); got != "-0,00\u00a0zł" {
		t.Errorf("FormatCurrency negative zero = %q", got)
	}
	if got := FormatCurrency(decimal.RequireFromString("999")); got != "999,00\u00a0zł" {
		t.Errorf("FormatCurrency small = %q", got)
	}
}

func TestIsoDateConversion(t *testing.T) {
	when := IsoToDate("2026-01-15")
	if !when.Equal(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("IsoToDate = %v", when)
	}
	if got := DateToIso(when); got != "2026-01-15" {
		t.Errorf("DateToIso = %q", got)
	}
	if got := DateToIso(IsoToDate("garbage")); got != "0001-01-01" {
		t.Errorf("garbage date = %q", got)
	}
}

func TestPtrHelpers(t *testing.T) {
	if IntPtr(3) == nil || *IntPtr(3) != 3 {
		t.Error("IntPtr")
	}
	if StringPtr("x") == nil || *StringPtr("x") != "x" {
		t.Error("StringPtr")
	}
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
	content := testUtilityContent()
	first := CanonicalUtilityContent(content)
	if first == "" || CanonicalUtilityContent(content) != first {
		t.Error("canonical form not stable")
	}
	other := testUtilityContent()
	other.TotalAmount = decimal.RequireFromString("0")
	if CanonicalUtilityContent(other) == first {
		t.Error("total change must change the canonical form")
	}
}

func TestCanonicalAnnualContentAndRecordKey(t *testing.T) {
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
	if got := CanonicalAnnualContent(content); got == "" {
		t.Error("empty canonical annual content")
	}
	record := UtilityContentOf(&ParsedUtilityRecord{
		PrintedOwner: "Kowalska Anna", PeriodFrom: "2025-01-01", PeriodTo: "2025-01-31",
		TotalAmount: decimal.RequireFromString("1"),
	})
	if record.PrintedOwner != "Kowalska Anna" {
		t.Errorf("UtilityContentOf owner = %q", record.PrintedOwner)
	}
	annual := AnnualContentOf(&ParsedAnnualRecord{PrintedOwner: "Kowalska Anna", TotalAmount: decimal.RequireFromString("2")})
	if annual.PrintedOwner != "Kowalska Anna" {
		t.Errorf("AnnualContentOf owner = %q", annual.PrintedOwner)
	}
	utility := testUtilityContent()
	if got := CanonicalContent(SettlementRecord{Type: DocumentUtility, Utility: &ParsedUtilityRecord{
		PrintedOwner: utility.PrintedOwner, PeriodFrom: utility.PeriodFrom, PeriodTo: utility.PeriodTo,
		TotalAmount: utility.TotalAmount, Lines: utility.Lines, Summaries: utility.Summaries, Readings: utility.Readings,
	}}); got != CanonicalUtilityContent(utility) {
		t.Errorf("CanonicalContent utility mismatch")
	}
	if got := CanonicalContent(SettlementRecord{Type: DocumentAnnual, Annual: &ParsedAnnualRecord{
		PrintedOwner: content.PrintedOwner, PeriodFrom: content.PeriodFrom, PeriodTo: content.PeriodTo,
		TotalAmount: content.TotalAmount, Items: content.Items,
	}}); got != CanonicalAnnualContent(content) {
		t.Errorf("CanonicalContent annual mismatch")
	}
	key := RecordKey(&MatchedRecord{
		SettlementRecord: SettlementRecord{Type: DocumentUtility, Utility: &ParsedUtilityRecord{
			PrintedOwner: utility.PrintedOwner, PeriodFrom: utility.PeriodFrom, PeriodTo: utility.PeriodTo,
			TotalAmount: utility.TotalAmount, Lines: utility.Lines, Summaries: utility.Summaries, Readings: utility.Readings,
		}},
		ApartmentLabel: "Testowa 1/10",
	})
	if key == "" {
		t.Error("empty record key")
	}
	withID := RecordKey(&MatchedRecord{
		SettlementRecord: SettlementRecord{Type: DocumentUtility, Utility: &ParsedUtilityRecord{
			PrintedOwner: utility.PrintedOwner, PeriodFrom: utility.PeriodFrom, PeriodTo: utility.PeriodTo,
			TotalAmount: utility.TotalAmount, Lines: utility.Lines, Summaries: utility.Summaries, Readings: utility.Readings,
		}},
		ApartmentLabel: "Testowa 1/10",
		Apartment:      &ApartmentCandidate{ID: "apt-1"},
	})
	if withID == key {
		t.Error("apartment id must change the record key")
	}
}

func TestUtilityAndAnnualDataOfNumberRows(t *testing.T) {
	utility := testUtilityContent()
	record := &ParsedUtilityRecord{
		PrintedOwner: utility.PrintedOwner, PeriodFrom: utility.PeriodFrom, PeriodTo: utility.PeriodTo,
		IssuedOn: "2025-02-01", TotalAmount: utility.TotalAmount,
		Lines: utility.Lines, Summaries: utility.Summaries, Readings: utility.Readings,
	}
	data := UtilityDataOf(record, "printout.pdf")
	if data.Header.SourceFileName != "printout.pdf" || data.Header.PrintedOwner != "Kowalska Anna" {
		t.Errorf("header = %+v", data.Header)
	}
	if len(data.Lines) != 1 || data.Lines[0].LineNo != 1 || len(data.Summaries) != 1 || data.Summaries[0].LineNo != 1 {
		t.Errorf("numbering = %+v %+v", data.Lines, data.Summaries)
	}
	if len(data.Readings) != 1 || data.Readings[0].LineNo != 1 || DateToIso(time.Time(data.Readings[0].StartDate)) != "2025-01-01" {
		t.Errorf("readings = %+v", data.Readings)
	}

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
	if len(annual.Items) != 1 || annual.Items[0].LineNo != 1 || DateToIso(time.Time(annual.Items[0].PeriodFrom)) != "2025-01-01" {
		t.Errorf("annual items = %+v", annual.Items)
	}
}

func TestFileIssuesSplitsBySeverity(t *testing.T) {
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
	if len(errorsFound) != 2 || errorsFound[0].Message != "file error" || errorsFound[1].Message != "record error" {
		t.Errorf("errors = %+v", errorsFound)
	}
	if len(warningsFound) != 2 || warningsFound[0].Message != "file warning" {
		t.Errorf("warnings = %+v", warningsFound)
	}
}

func TestToPreviewFileMapsRecords(t *testing.T) {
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
	if preview.FileName != "printout.pdf" || len(preview.Records) != 2 {
		t.Fatalf("preview = %+v", preview)
	}
	first := preview.Records[0]
	if first.ApartmentExternalID == nil || *first.ApartmentExternalID != "A-1" || first.MatchedOwner == nil || *first.MatchedOwner != "Jan Kowalski" {
		t.Errorf("first record mapping = %+v", first)
	}
	if first.Confirmations == nil || len(first.Confirmations) != 0 {
		t.Errorf("nil confirmations must become empty: %+v", first.Confirmations)
	}
	second := preview.Records[1]
	if second.ApartmentExternalID != nil || second.MatchedOwner != nil || len(second.Confirmations) != 1 {
		t.Errorf("second record mapping = %+v", second)
	}
}

func TestToUtilityDTOGroupsLinesAndReadings(t *testing.T) {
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
	if dto.ID != "us-1" || dto.PrintedOwner != "Kowalska Anna" || dto.TotalAmount != "49.96" {
		t.Errorf("document = %+v", dto.DocumentDTO)
	}
	if len(dto.Utilities) != 1 {
		t.Fatalf("utilities = %d", len(dto.Utilities))
	}
	utility := dto.Utilities[0]
	if utility.Name != "Ciepła woda" || len(utility.Lines) != 1 || len(utility.Meters) != 1 {
		t.Errorf("utility = %+v", utility)
	}
	if utility.Unit == nil || *utility.Unit != "m3" {
		t.Errorf("utility unit = %v, want m3 from the reading", utility.Unit)
	}
	if len(dto.OtherLines) != 1 || len(dto.OtherMeters) != 1 {
		t.Errorf("others = %d lines %d meters, want 1+1", len(dto.OtherLines), len(dto.OtherMeters))
	}
	if dto.OtherMeters[0].UtilityName != nil {
		t.Errorf("unmatched reading must have no utility name: %+v", dto.OtherMeters[0])
	}
	if utility.Meters[0].UtilityName == nil || *utility.Meters[0].UtilityName != "Ciepła woda" {
		t.Errorf("matched reading utility name = %+v", utility.Meters[0])
	}

	period := ToPeriodDTO("us-1", IsoToDate("2025-01-01"), when)
	if period.PeriodFrom != "2025-01-01" || period.PeriodTo != "2025-01-31" {
		t.Errorf("period = %+v", period)
	}
}

func TestToUtilityDTOUnitFromLineBrackets(t *testing.T) {
	settlement := StoredSettlement{ID: "us-2", PrintedOwner: "X"}
	lines := []StoredLine{{
		ID: "l1", Description: "Woda ZW (m³)", DateFrom: IsoToDate("2025-01-01"), DateTo: IsoToDate("2025-01-31"),
		Quantity: decimal.RequireFromString("1"), UnitPrice: decimal.RequireFromString("1"), Amount: decimal.RequireFromString("1"),
	}}
	codeSums := []CodeSums{{Code: "ZW"}}
	dto := ToUtilityDTO(settlement, lines, nil, codeSums, KindSums{})
	utility := dto.Utilities[0]
	if utility.Name != "Zimna woda" {
		t.Errorf("name = %q", utility.Name)
	}
	if utility.Unit == nil || *utility.Unit != "m³" {
		t.Errorf("unit from brackets = %v", utility.Unit)
	}
}

func TestToAnnualDTOAndWithoutOrigin(t *testing.T) {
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
	if dto.ID != "s1" || dto.TotalAmount != "1250" || dto.Origin == nil || dto.Origin.SourceFileName != "annual.pdf" {
		t.Fatalf("annual dto = %+v", dto)
	}
	if len(dto.Items) != 1 || dto.Items[0].ID != "i1" || dto.Items[0].Amount != "10" || dto.Items[0].Coefficient != "1.5" {
		t.Errorf("items = %+v", dto.Items)
	}
	if got := ToAnnualDTO(stored, nil); len(got.Items) != 0 {
		t.Errorf("empty items = %+v", got.Items)
	}

	withOrigin := ApartmentSettlementsDTO{
		Utility: &UtilitySettlementDTO{DocumentDTO: DocumentDTO{Origin: &OriginDTO{SourceFileName: "u.pdf"}}},
		Annual:  &dto,
	}
	hidden := withOrigin.WithoutOrigin()
	if hidden.Utility == nil || hidden.Utility.Origin != nil || hidden.Annual == nil || hidden.Annual.Origin != nil {
		t.Errorf("hidden = %+v", hidden)
	}
	if withOrigin.Utility.Origin == nil {
		t.Error("WithoutOrigin must not mutate the original")
	}
	empty := ApartmentSettlementsDTO{}.WithoutOrigin()
	if empty.Utility != nil || empty.Annual != nil {
		t.Errorf("empty = %+v", empty)
	}
}

func TestToleranceJSONStringAndRounding(t *testing.T) {
	if !IsWithinTolerance(decimal.RequireFromString("100.01"), decimal.RequireFromString("100.00"), AmountTolerance) {
		t.Error("at tolerance must pass")
	}
	if IsWithinTolerance(decimal.RequireFromString("100.02"), decimal.RequireFromString("100.00"), AmountTolerance) {
		t.Error("beyond tolerance must fail")
	}
	if !IsWithinTolerance(decimal.RequireFromString("99.995"), decimal.RequireFromString("100.00"), CrossChargesTolerance) {
		t.Error("below within tolerance must pass")
	}

	if got := JSONString("plain"); got != `"plain"` {
		t.Errorf("plain = %s", got)
	}
	escapes := JSONString("a\"b\\c\nd\te\bf\fg\rh\x01i\x1fj€")
	want := `"a\"b\\c\nd\te\bf\fg\rh\u0001i\u001fj€"`
	if escapes != want {
		t.Errorf("escapes = %s, want %s", escapes, want)
	}
	if got := JSONString(""); got != `""` {
		t.Errorf("empty = %s", got)
	}

	long := decimal.RequireFromString("123456789012345678901234567890.12345")
	rounded := roundSignificant(long)
	if rounded.NumDigits() > 20 {
		t.Errorf("rounded digits = %d, want at most 20 (%s)", rounded.NumDigits(), rounded)
	}
	short := decimal.RequireFromString("1.23")
	if got := roundSignificant(short); !got.Equal(short) {
		t.Errorf("short round = %s", got)
	}
}
