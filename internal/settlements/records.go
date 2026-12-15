package settlements

import "github.com/shopspring/decimal"

// Dates are calendar days as "YYYY-MM-DD"; amounts are positive when to pay
// and negative when overpaid.

// LineKind is the column a utility line was printed under.
type LineKind string

// Line kinds, as the database enum UtilitySettlementLineKind.
const (
	LineAdvance     LineKind = "ADVANCE"
	LineConsumption LineKind = "CONSUMPTION"
)

// UtilityLine is one priced line of a service.
type UtilityLine struct {
	Kind        LineKind        `json:"kind" enum:"ADVANCE,CONSUMPTION"`
	Description string          `json:"description"`
	DateFrom    string          `json:"dateFrom"`
	DateTo      string          `json:"dateTo"`
	Quantity    decimal.Decimal `json:"quantity"`
	UnitPrice   decimal.Decimal `json:"unitPrice"`
	Amount      decimal.Decimal `json:"amount"`
}

// UtilitySummaryRow is one row of the summary of a utility code.
type UtilitySummaryRow struct {
	Code            string          `json:"code"`
	Consumption     decimal.Decimal `json:"consumption"`
	AdvanceQuantity decimal.Decimal `json:"advanceQuantity"`
	Difference      decimal.Decimal `json:"difference"`
	Amount          decimal.Decimal `json:"amount"`
}

// MeterRow is one printed meter reading.
type MeterRow struct {
	Device       string          `json:"device"`
	SerialNumber string          `json:"serialNumber"`
	Label        string          `json:"label"`
	Unit         string          `json:"unit"`
	StartDate    string          `json:"startDate"`
	StartValue   decimal.Decimal `json:"startValue"`
	EndDate      string          `json:"endDate"`
	EndValue     decimal.Decimal `json:"endValue"`
	Consumption  decimal.Decimal `json:"consumption"`
}

// UtilityPageTotal is the printed total of one page next to the sum of that
// page's summary amounts.
type UtilityPageTotal struct {
	Page       int             `json:"page"`
	Total      decimal.Decimal `json:"total"`
	SummarySum decimal.Decimal `json:"summarySum"`
}

// ParsedUtilityRecord is one utility settlement of an apartment, owner and
// period as printed.
type ParsedUtilityRecord struct {
	ApartmentExternalID string              `json:"apartmentExternalId"`
	PrintedOwner        string              `json:"printedOwner"`
	PeriodFrom          string              `json:"periodFrom"`
	PeriodTo            string              `json:"periodTo"`
	IssuedOn            string              `json:"issuedOn"`
	TotalAmount         decimal.Decimal     `json:"totalAmount"`
	Lines               []UtilityLine       `json:"lines"`
	Summaries           []UtilitySummaryRow `json:"summaries"`
	Readings            []MeterRow          `json:"readings"`
	PageTotals          []UtilityPageTotal  `json:"pageTotals"`
}

// AnnualItem is one cost item of an annual settlement.
type AnnualItem struct {
	Page             int             `json:"page"`
	Title            string          `json:"title"`
	BasisDescription string          `json:"basisDescription"`
	PeriodFrom       string          `json:"periodFrom"`
	PeriodTo         string          `json:"periodTo"`
	CommunityAmount  decimal.Decimal `json:"communityAmount"`
	FlatBasis        decimal.Decimal `json:"flatBasis"`
	CommunityBasis   decimal.Decimal `json:"communityBasis"`
	Coefficient      decimal.Decimal `json:"coefficient"`
	Amount           decimal.Decimal `json:"amount"`
}

// AnnualApartmentTotal is the printed apartment total next to the sum of the
// items listed above it.
type AnnualApartmentTotal struct {
	Page    int             `json:"page"`
	Total   decimal.Decimal `json:"total"`
	ItemSum decimal.Decimal `json:"itemSum"`
}

// ApartmentAddress is the printed address of an annual record.
type ApartmentAddress struct {
	Street   string `json:"street"`
	Building string `json:"building"`
	Number   string `json:"number"`
}

// ParsedAnnualRecord is one annual settlement of an apartment, owner and
// period as printed.
type ParsedAnnualRecord struct {
	Address ApartmentAddress `json:"address"`
	// ApartmentLabel is the apartment as printed, e.g. "Lipowa 5 / 2".
	ApartmentLabel  string                 `json:"apartmentLabel"`
	PrintedOwner    string                 `json:"printedOwner"`
	PeriodFrom      string                 `json:"periodFrom"`
	PeriodTo        string                 `json:"periodTo"`
	IssuedOn        string                 `json:"issuedOn"`
	TotalAmount     decimal.Decimal        `json:"totalAmount"`
	Items           []AnnualItem           `json:"items"`
	ApartmentTotals []AnnualApartmentTotal `json:"apartmentTotals"`
}

// AnnualOwnerTotal is the printed total of an owner next to the sum of that
// owner's apartment totals.
type AnnualOwnerTotal struct {
	Page         int             `json:"page"`
	PrintedOwner string          `json:"printedOwner"`
	Total        decimal.Decimal `json:"total"`
	ApartmentSum decimal.Decimal `json:"apartmentSum"`
}
