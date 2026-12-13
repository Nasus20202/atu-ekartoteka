package settlements

import (
	"time"

	"github.com/shopspring/decimal"
)

// The stored rows the view mappers read; the store fills them.

// StoredSettlement is the row of a stored settlement of either kind.
type StoredSettlement struct {
	ID             string
	PeriodFrom     time.Time
	PeriodTo       time.Time
	IssuedOn       time.Time
	PrintedOwner   string
	SourceFileName string
	TotalAmount    decimal.Decimal
}

// StoredLine is a stored utility line.
type StoredLine struct {
	ID          string
	Kind        LineKind
	Description string
	DateFrom    time.Time
	DateTo      time.Time
	Quantity    decimal.Decimal
	UnitPrice   decimal.Decimal
	Amount      decimal.Decimal
}

// StoredMeterReading is a stored meter reading.
type StoredMeterReading struct {
	ID           string
	Device       string
	SerialNumber string
	Label        string
	Unit         string
	StartDate    time.Time
	StartValue   decimal.Decimal
	EndDate      time.Time
	EndValue     decimal.Decimal
	Consumption  decimal.Decimal
}

// StoredAnnualItem is a stored annual item.
type StoredAnnualItem struct {
	ID               string
	Title            string
	BasisDescription string
	PeriodFrom       time.Time
	PeriodTo         time.Time
	CommunityAmount  decimal.Decimal
	FlatBasis        decimal.Decimal
	CommunityBasis   decimal.Decimal
	Coefficient      decimal.Decimal
	Amount           decimal.Decimal
}

// CodeSums are the sums of one summary code, added up by the database.
type CodeSums struct {
	Code            string
	Consumption     decimal.Decimal
	AdvanceQuantity decimal.Decimal
	Difference      decimal.Decimal
	Amount          decimal.Decimal
}

// KindSums are the line amounts of each kind, added up by the database.
type KindSums struct {
	AdvanceAmount     decimal.Decimal
	ConsumptionAmount decimal.Decimal
}

// ToPeriodDTO maps a stored period.
func ToPeriodDTO(id string, from, to time.Time) PeriodDTO {
	return PeriodDTO{ID: id, PeriodFrom: DateToIso(from), PeriodTo: DateToIso(to)}
}

func toDocumentDTO(s StoredSettlement) DocumentDTO {
	return DocumentDTO{
		PeriodDTO:    ToPeriodDTO(s.ID, s.PeriodFrom, s.PeriodTo),
		Origin:       &OriginDTO{IssuedOn: DateToIso(s.IssuedOn), SourceFileName: s.SourceFileName},
		PrintedOwner: s.PrintedOwner,
		TotalAmount:  FormatDecimal(s.TotalAmount),
	}
}

func toLineDTO(l StoredLine) LineDTO {
	return LineDTO{
		ID: l.ID, Kind: l.Kind, Description: l.Description, DateFrom: DateToIso(l.DateFrom), DateTo: DateToIso(l.DateTo),
		Quantity: FormatDecimal(l.Quantity), UnitPrice: FormatDecimal(l.UnitPrice), Amount: FormatDecimal(l.Amount),
	}
}

// ToReadingDTO maps a stored reading of a settlement with the given summary
// codes.
func ToReadingDTO(r StoredMeterReading, codes []string) MeterReadingDTO {
	var name *string
	if code, ok := GroupByCode(r.Device, codes); ok {
		name = StringPtr(UtilityName(code))
	}
	return MeterReadingDTO{
		ID: r.ID, Device: r.Device, SerialNumber: r.SerialNumber, Label: r.Label, Unit: r.Unit,
		StartDate: DateToIso(r.StartDate), StartValue: FormatDecimal(r.StartValue),
		EndDate: DateToIso(r.EndDate), EndValue: FormatDecimal(r.EndValue), Consumption: FormatDecimal(r.Consumption),
		UtilityName: name,
	}
}

// ToUtilityDTO maps a stored utility settlement with its lines and readings
// in stored order, and the sums of its codes in the database's order.
func ToUtilityDTO(s StoredSettlement, lines []StoredLine, readings []StoredMeterReading, codeSums []CodeSums, kindSums KindSums) UtilitySettlementDTO {
	codes := make([]string, len(codeSums))
	for i, c := range codeSums {
		codes[i] = c.Code
	}
	units := make([]UnitReading, len(readings))
	for i, r := range readings {
		units[i] = UnitReading{Device: r.Device, Unit: r.Unit}
	}
	dto := UtilitySettlementDTO{
		DocumentDTO:       toDocumentDTO(s),
		AdvanceAmount:     FormatDecimal(kindSums.AdvanceAmount),
		ConsumptionAmount: FormatDecimal(kindSums.ConsumptionAmount),
		Utilities:         make([]UtilityDTO, len(codeSums)),
		OtherLines:        []LineDTO{},
		OtherMeters:       []MeterReadingDTO{},
	}
	for i, sums := range codeSums {
		u := UtilityDTO{
			Code: sums.Code, Name: UtilityName(sums.Code),
			Consumption: FormatDecimal(sums.Consumption), AdvanceQuantity: FormatDecimal(sums.AdvanceQuantity),
			Difference: FormatDecimal(sums.Difference), Amount: FormatDecimal(sums.Amount),
			Lines: []LineDTO{}, Meters: []MeterReadingDTO{},
		}
		var names []string
		for _, l := range lines {
			if InGroup(l.Description, codes, sums.Code) {
				u.Lines = append(u.Lines, toLineDTO(l))
				names = append(names, l.Description)
			}
		}
		if unit, ok := UtilityUnit(sums.Code, codes, units, names); ok {
			u.Unit = StringPtr(unit)
		}
		for _, r := range readings {
			if InGroup(r.Device, codes, sums.Code) {
				u.Meters = append(u.Meters, ToReadingDTO(r, codes))
			}
		}
		dto.Utilities[i] = u
	}
	for _, l := range lines {
		if _, ok := GroupByCode(l.Description, codes); !ok {
			dto.OtherLines = append(dto.OtherLines, toLineDTO(l))
		}
	}
	for _, r := range readings {
		if _, ok := GroupByCode(r.Device, codes); !ok {
			dto.OtherMeters = append(dto.OtherMeters, ToReadingDTO(r, codes))
		}
	}
	return dto
}

// ToAnnualDTO maps a stored annual settlement with its items in stored order.
func ToAnnualDTO(s StoredSettlement, items []StoredAnnualItem) AnnualSettlementDTO {
	dto := AnnualSettlementDTO{DocumentDTO: toDocumentDTO(s), Items: make([]AnnualItemDTO, len(items))}
	for k, i := range items {
		dto.Items[k] = AnnualItemDTO{
			ID: i.ID, Name: AnnualItemName(i.BasisDescription, i.Title), Title: i.Title, BasisDescription: i.BasisDescription,
			PeriodFrom: DateToIso(i.PeriodFrom), PeriodTo: DateToIso(i.PeriodTo),
			CommunityAmount: FormatDecimal(i.CommunityAmount), FlatBasis: FormatDecimal(i.FlatBasis), CommunityBasis: FormatDecimal(i.CommunityBasis),
			Coefficient: FormatDecimal(i.Coefficient), Amount: FormatDecimal(i.Amount),
		}
	}
	return dto
}
