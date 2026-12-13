package settlements

import "github.com/nasus20202/atu-ekartoteka/internal/apartments"

// What the settlement views show. Dates are "YYYY-MM-DD" and decimal values
// are strings; amounts are positive when to pay and negative when overpaid.

// PeriodDTO is a stored settlement period.
type PeriodDTO struct {
	ID         string `json:"id"`
	PeriodFrom string `json:"periodFrom"`
	PeriodTo   string `json:"periodTo"`
}

// OriginDTO is where a record came from.
type OriginDTO struct {
	IssuedOn       string `json:"issuedOn"`
	SourceFileName string `json:"sourceFileName"`
}

// DocumentDTO is what both settlement views show. Origin is nil for tenants.
type DocumentDTO struct {
	PeriodDTO
	Origin       *OriginDTO `json:"origin"`
	PrintedOwner string     `json:"printedOwner"`
	TotalAmount  string     `json:"totalAmount"`
}

// LineDTO is a stored utility line.
type LineDTO struct {
	ID          string   `json:"id"`
	Kind        LineKind `json:"kind"`
	Description string   `json:"description"`
	DateFrom    string   `json:"dateFrom"`
	DateTo      string   `json:"dateTo"`
	Quantity    string   `json:"quantity"`
	UnitPrice   string   `json:"unitPrice"`
	Amount      string   `json:"amount"`
}

// MeterReadingDTO is a stored meter reading. UtilityName is the name of the
// metered utility, or nil when the device names none.
type MeterReadingDTO struct {
	ID           string  `json:"id"`
	Device       string  `json:"device"`
	SerialNumber string  `json:"serialNumber"`
	Label        string  `json:"label"`
	Unit         string  `json:"unit"`
	StartDate    string  `json:"startDate"`
	StartValue   string  `json:"startValue"`
	EndDate      string  `json:"endDate"`
	EndValue     string  `json:"endValue"`
	Consumption  string  `json:"consumption"`
	UtilityName  *string `json:"utilityName"`
}

// MeterOptionDTO is a meter of the readings filter.
type MeterOptionDTO struct {
	Device string `json:"device"`
	Label  string `json:"label"`
}

// UtilityDTO is one utility of a settlement.
type UtilityDTO struct {
	Code            string            `json:"code"`
	Name            string            `json:"name"`
	Unit            *string           `json:"unit"`
	Consumption     string            `json:"consumption"`
	AdvanceQuantity string            `json:"advanceQuantity"`
	Difference      string            `json:"difference"`
	Amount          string            `json:"amount"`
	Lines           []LineDTO         `json:"lines"`
	Meters          []MeterReadingDTO `json:"meters"`
}

// UtilitySettlementDTO is a utility settlement. OtherLines and OtherMeters
// belong to no utility.
type UtilitySettlementDTO struct {
	DocumentDTO
	AdvanceAmount     string            `json:"advanceAmount"`
	ConsumptionAmount string            `json:"consumptionAmount"`
	Utilities         []UtilityDTO      `json:"utilities"`
	OtherLines        []LineDTO         `json:"otherLines"`
	OtherMeters       []MeterReadingDTO `json:"otherMeters"`
}

// AnnualItemDTO is a stored annual item.
type AnnualItemDTO struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Title            string `json:"title"`
	BasisDescription string `json:"basisDescription"`
	PeriodFrom       string `json:"periodFrom"`
	PeriodTo         string `json:"periodTo"`
	CommunityAmount  string `json:"communityAmount"`
	FlatBasis        string `json:"flatBasis"`
	CommunityBasis   string `json:"communityBasis"`
	Coefficient      string `json:"coefficient"`
	Amount           string `json:"amount"`
}

// AnnualSettlementDTO is an annual settlement.
type AnnualSettlementDTO struct {
	DocumentDTO
	Items []AnnualItemDTO `json:"items"`
}

// ApartmentSettlementsDTO is one apartment's settlements: the periods and the
// two selected records. Readings are those of every listed utility period,
// as ReadingsQuery asks; ReadingMeters every meter with a reading in them.
type ApartmentSettlementsDTO struct {
	UtilityPeriods []PeriodDTO           `json:"utilityPeriods"`
	Utility        *UtilitySettlementDTO `json:"utility"`
	Readings       []MeterReadingDTO     `json:"readings"`
	ReadingMeters  []MeterOptionDTO      `json:"readingMeters"`
	ReadingsQuery  ReadingsQuery         `json:"readingsQuery"`
	AnnualPeriods  []PeriodDTO           `json:"annualPeriods"`
	Annual         *AnnualSettlementDTO  `json:"annual"`
}

// WithoutOrigin hides where the records came from, as tenants see them.
func (d ApartmentSettlementsDTO) WithoutOrigin() ApartmentSettlementsDTO {
	if d.Utility != nil {
		utility := *d.Utility
		utility.Origin = nil
		d.Utility = &utility
	}
	if d.Annual != nil {
		annual := *d.Annual
		annual.Origin = nil
		d.Annual = &annual
	}
	return d
}

// Selection is what the settlement views ask for: the selected records and
// how the readings table is narrowed and ordered. A nil id selects the
// newest record of its kind.
type Selection struct {
	UtilityID *string
	AnnualID  *string
	Readings  ReadingsQuery
}

// DefaultApartmentDTO is the first apartment option of the caller.
type DefaultApartmentDTO struct {
	ApartmentID *string `json:"apartmentId"`
}

// TenantSettlementsDTO is one apartment of the caller and its settlements:
// the options to choose from, the chosen one and its data.
type TenantSettlementsDTO struct {
	Apartments []apartments.OptionDto  `json:"apartments"`
	Apartment  apartments.OptionDto    `json:"apartment"`
	Data       ApartmentSettlementsDTO `json:"data"`
}
