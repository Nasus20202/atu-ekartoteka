package settlements

import (
	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
)

// The rows a parsed record is stored as (mutations/settlement-data.ts). Field
// order and JSON names follow the old objects, so the E2E seed receives the
// same JSON. Decimals serialise as their string; the values that fit the
// columns never need the exponential form.

// SettlementHeader is the row of the settlement itself.
type SettlementHeader struct {
	PeriodFrom     isotime.Time    `json:"periodFrom"`
	PeriodTo       isotime.Time    `json:"periodTo"`
	IssuedOn       isotime.Time    `json:"issuedOn"`
	PrintedOwner   string          `json:"printedOwner"`
	TotalAmount    decimal.Decimal `json:"totalAmount"`
	SourceFileName string          `json:"sourceFileName"`
}

// SummaryData is a stored summary row.
type SummaryData struct {
	UtilitySummaryRow
	LineNo int `json:"lineNo"`
}

// LineData is a stored utility line.
type LineData struct {
	Kind        LineKind        `json:"kind"`
	Description string          `json:"description"`
	DateFrom    isotime.Time    `json:"dateFrom"`
	DateTo      isotime.Time    `json:"dateTo"`
	Quantity    decimal.Decimal `json:"quantity"`
	UnitPrice   decimal.Decimal `json:"unitPrice"`
	Amount      decimal.Decimal `json:"amount"`
	LineNo      int             `json:"lineNo"`
}

// ReadingData is a stored meter reading.
type ReadingData struct {
	Device       string          `json:"device"`
	SerialNumber string          `json:"serialNumber"`
	Label        string          `json:"label"`
	Unit         string          `json:"unit"`
	StartDate    isotime.Time    `json:"startDate"`
	StartValue   decimal.Decimal `json:"startValue"`
	EndDate      isotime.Time    `json:"endDate"`
	EndValue     decimal.Decimal `json:"endValue"`
	Consumption  decimal.Decimal `json:"consumption"`
	LineNo       int             `json:"lineNo"`
}

// ItemData is a stored annual item.
type ItemData struct {
	Title            string          `json:"title"`
	BasisDescription string          `json:"basisDescription"`
	PeriodFrom       isotime.Time    `json:"periodFrom"`
	PeriodTo         isotime.Time    `json:"periodTo"`
	CommunityAmount  decimal.Decimal `json:"communityAmount"`
	FlatBasis        decimal.Decimal `json:"flatBasis"`
	CommunityBasis   decimal.Decimal `json:"communityBasis"`
	Coefficient      decimal.Decimal `json:"coefficient"`
	Amount           decimal.Decimal `json:"amount"`
	LineNo           int             `json:"lineNo"`
}

// UtilityData is a utility settlement with its rows.
type UtilityData struct {
	Header    SettlementHeader `json:"header"`
	Summaries []SummaryData    `json:"summaries"`
	Lines     []LineData       `json:"lines"`
	Readings  []ReadingData    `json:"readings"`
}

// AnnualData is an annual settlement with its items.
type AnnualData struct {
	Header SettlementHeader `json:"header"`
	Items  []ItemData       `json:"items"`
}

func day(iso string) isotime.Time { return isotime.Time(IsoToDate(iso)) }

func header(h Header, total decimal.Decimal, fileName string) SettlementHeader {
	return SettlementHeader{
		PeriodFrom:     day(h.PeriodFrom),
		PeriodTo:       day(h.PeriodTo),
		IssuedOn:       day(h.IssuedOn),
		PrintedOwner:   h.PrintedOwner,
		TotalAmount:    total,
		SourceFileName: fileName,
	}
}

// UtilityDataOf maps a parsed record to the rows to store, numbered from 1 in
// printed order.
func UtilityDataOf(r *ParsedUtilityRecord, fileName string) UtilityData {
	data := UtilityData{
		Header:    header(Header{r.PrintedOwner, r.PeriodFrom, r.PeriodTo, r.IssuedOn}, r.TotalAmount, fileName),
		Summaries: make([]SummaryData, len(r.Summaries)),
		Lines:     make([]LineData, len(r.Lines)),
		Readings:  make([]ReadingData, len(r.Readings)),
	}
	for i, s := range r.Summaries {
		data.Summaries[i] = SummaryData{s, i + 1}
	}
	for i, l := range r.Lines {
		data.Lines[i] = LineData{l.Kind, l.Description, day(l.DateFrom), day(l.DateTo), l.Quantity, l.UnitPrice, l.Amount, i + 1}
	}
	for i, m := range r.Readings {
		data.Readings[i] = ReadingData{m.Device, m.SerialNumber, m.Label, m.Unit, day(m.StartDate), m.StartValue,
			day(m.EndDate), m.EndValue, m.Consumption, i + 1}
	}
	return data
}

// AnnualDataOf maps a parsed record to the rows to store, numbered from 1 in
// printed order.
func AnnualDataOf(r *ParsedAnnualRecord, fileName string) AnnualData {
	data := AnnualData{
		Header: header(Header{r.PrintedOwner, r.PeriodFrom, r.PeriodTo, r.IssuedOn}, r.TotalAmount, fileName),
		Items:  make([]ItemData, len(r.Items)),
	}
	for k, i := range r.Items {
		data.Items[k] = ItemData{i.Title, i.BasisDescription, day(i.PeriodFrom), day(i.PeriodTo), i.CommunityAmount,
			i.FlatBasis, i.CommunityBasis, i.Coefficient, i.Amount, k + 1}
	}
	return data
}
