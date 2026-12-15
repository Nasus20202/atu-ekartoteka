package settlements

import "github.com/nasus20202/atu-ekartoteka/internal/apartments"

// What the settlement views show. Dates are "YYYY-MM-DD" and decimal values
// are strings; amounts are positive when to pay and negative when overpaid.

// PeriodDTO is a stored settlement period.
type PeriodDTO struct {
	_          struct{} `description:"Stored-period range (periodFrom/periodTo) replaced by an import."`
	ID         string   `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	PeriodFrom string   `json:"periodFrom" example:"2025-01-01" required:"true" description:"First day of the settlement period, as YYYY-MM-DD."`
	PeriodTo   string   `json:"periodTo" example:"2025-01-01" required:"true" description:"Last day of the settlement period, as YYYY-MM-DD."`
}

// OriginDTO is where a record came from.
type OriginDTO struct {
	_              struct{} `description:"Provenance of a stored settlement: source file name and the printed owner."`
	IssuedOn       string   `json:"issuedOn" example:"2025-01-01" required:"true" description:"Date the source document was issued, as YYYY-MM-DD."`
	SourceFileName string   `json:"sourceFileName" description:"Name of the printout file this settlement was parsed from, for example 'rozliczenie-2025.pdf'." example:"rozliczenie-2025.pdf" required:"true"`
}

// DocumentDTO is what both settlement views show. Origin is nil for tenants.
type DocumentDTO struct {
	PeriodDTO
	Origin       *OriginDTO `json:"origin" required:"true" description:"Where the settlement document came from: the source file and its issue date; null when it was not read from a file."`
	PrintedOwner string     `json:"printedOwner" description:"Owner name printed on the settlement document; matched against apartment owners during import." example:"Jan Kowalski" required:"true"`
	TotalAmount  string     `json:"totalAmount" description:"Total amount in PLN as a decimal string; positive is charged, except on payment summaries where positive means paid by the tenant." example:"1250.00" required:"true"`
}

// LineDTO is a stored utility line.
type LineDTO struct {
	_           struct{} `description:"One charge line of a utility settlement: kind, description, period dates, quantity, unit price and amount in PLN."`
	ID          string   `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Kind        LineKind `json:"kind" enum:"ADVANCE,CONSUMPTION" required:"true" description:"Kind of the settlement line, for example an advance or a consumption line." example:"ADVANCE"`
	Description string   `json:"description" example:"Woda zimna i ciepła" required:"true" description:"Description of the settlement line as printed, for example the utility name."`
	DateFrom    string   `json:"dateFrom" example:"2025-01-01" required:"true" description:"First day of the line's period, as YYYY-MM-DD."`
	DateTo      string   `json:"dateTo" example:"2025-01-01" required:"true" description:"Last day of the line's period, as YYYY-MM-DD."`
	Quantity    string   `json:"quantity" description:"Quantity of the charge in its unit (for example m², m³ or a flat month); a decimal string." example:"52.40" required:"true"`
	UnitPrice   string   `json:"unitPrice" description:"Price per unit in PLN as a decimal string; positive is charged to the apartment." example:"4.85" required:"true"`
	Amount      string   `json:"amount" description:"Amount of this settlement line in PLN as a decimal string; positive means charged to the apartment." example:"150.40" required:"true"`
}

// MeterReadingDTO is a stored meter reading. UtilityName is the name of the
// metered utility, or nil when the device names none.
type MeterReadingDTO struct {
	_            struct{} `description:"One meter reading pair of a settlement: device, serial number, start/end dates and values, consumption in the meter unit."`
	ID           string   `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Device       string   `json:"device" example:"Wodomierz główny" required:"true" description:"Name of the meter device the reading belongs to, as printed on the settlement."`
	SerialNumber string   `json:"serialNumber" description:"Serial number of the meter as printed on the settlement; empty when the printout shows none." example:"2025-0042" required:"true"`
	Label        string   `json:"label" description:"Human-readable label (address or meter name) shown in lists and pickers; never empty." example:"Wodomierz główny" required:"true"`
	Unit         string   `json:"unit" description:"Unit of the quantity (for example m², m³, kWh or 'szt.'); empty when the charge is flat." example:"m³" required:"true"`
	StartDate    string   `json:"startDate" example:"2025-01-15T10:30:00.000Z" required:"true" description:"Date of the start reading as an ISO date-time in UTC."`
	StartValue   string   `json:"startValue" description:"Meter value at the start reading, in the meter's unit; a decimal string, null when unread." example:"120.50" required:"true"`
	EndDate      string   `json:"endDate" example:"2025-01-15T10:30:00.000Z" required:"true" description:"Date of the end reading as an ISO date-time in UTC."`
	EndValue     string   `json:"endValue" description:"Meter value at the end reading, in the meter's unit; a decimal string, null when unread." example:"134.80" required:"true"`
	Consumption  string   `json:"consumption" description:"Consumption between the start and end reading, in the meter's unit (for example m³ or kWh); a decimal string, never negative for a valid reading pair." example:"14.30" required:"true"`
	UtilityName  *string  `json:"utilityName" description:"Name of the utility (for example cold water or heating) as printed on the settlement." example:"Woda zimna" required:"true"`
}

// MeterOptionDTO is a meter of the readings filter.
type MeterOptionDTO struct {
	_      struct{} `description:"Meter device option for the readings picker of an apartment."`
	Device string   `json:"device" example:"Wodomierz główny" required:"true" description:"Name of the meter device, as printed on the settlement."`
	Label  string   `json:"label" description:"Human-readable label (address or meter name) shown in lists and pickers; never empty." example:"Wodomierz główny" required:"true"`
}

// UtilityDTO is one utility of a settlement.
type UtilityDTO struct {
	_               struct{}          `description:"Utility settlement lines of one document, grouped by utility kind."`
	Code            string            `json:"code" example:"cold_water" required:"true" description:"Machine code of the utility, for example cold_water or heating."`
	Name            string            `json:"name" description:"Display name of the record (association, account or meter); never empty in a complete record." example:"Jan Kowalski" required:"true"`
	Unit            *string           `json:"unit" description:"Unit of the quantity (for example m², m³, kWh or 'szt.'); empty when the charge is flat." example:"m³" required:"true"`
	Consumption     string            `json:"consumption" description:"Consumption between the start and end reading, in the meter's unit (for example m³ or kWh); a decimal string, never negative for a valid reading pair." example:"14.30" required:"true"`
	AdvanceQuantity string            `json:"advanceQuantity" description:"Advance quantity (for example metered units) in the unit printed on the settlement; a decimal string." example:"10.00" required:"true"`
	Difference      string            `json:"difference" description:"Difference between two compared amounts in PLN as a decimal string; positive means the first amount is larger." example:"12.30" required:"true"`
	Amount          string            `json:"amount" description:"Amount in PLN as a decimal string; on a settlement line it is the amount charged for that line (positive means charged to the apartment)." example:"150.40" required:"true"`
	Lines           []LineDTO         `json:"lines" required:"true" description:"Settlement lines of the utility, in printout order; empty when there are none."`
	Meters          []MeterReadingDTO `json:"meters" required:"true" description:"Meters of the utility with their readings; empty when the utility has none."`
}

// UtilitySettlementDTO is a utility settlement. OtherLines and OtherMeters
// belong to no utility.
type UtilitySettlementDTO struct {
	_ struct{} `description:"Utility settlement document of an apartment: header, origin, lines, readings and totals in PLN."`
	DocumentDTO
	AdvanceAmount     string            `json:"advanceAmount" description:"Advance payment amount in PLN (decimal string) shown on the utility settlement printout." example:"200.00" required:"true"`
	ConsumptionAmount string            `json:"consumptionAmount" description:"Cost of the consumed quantity in PLN as a decimal string; positive is charged to the apartment." example:"69.55" required:"true"`
	Utilities         []UtilityDTO      `json:"utilities" description:"Utility settlement lines grouped by utility kind; empty when the document has none." required:"true"`
	OtherLines        []LineDTO         `json:"otherLines" description:"Remaining settlement lines not shown individually, in printout order; empty when there are none." required:"true"`
	OtherMeters       []MeterReadingDTO `json:"otherMeters" description:"Meters other than the selected one, with their readings; empty when the apartment has one meter." required:"true"`
}

// AnnualItemDTO is a stored annual item.
type AnnualItemDTO struct {
	_                struct{} `description:"One line item of an annual settlement printout: basis text, amounts in PLN and the printed line number."`
	ID               string   `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Name             string   `json:"name" description:"Display name of the record (association, account or meter); never empty in a complete record." example:"Jan Kowalski" required:"true"`
	Title            string   `json:"title" description:"Title of the voting or of the settlement line item; never empty in a complete record." example:"Zaliczka na media" required:"true"`
	BasisDescription string   `json:"basisDescription" description:"Text printed on the annual settlement describing the basis of the charge (for example the area or share used)." example:"Powierzchnia 52,40 m²" required:"true"`
	PeriodFrom       string   `json:"periodFrom" example:"2025-01-01" required:"true" description:"First day of the period the annual item covers, as YYYY-MM-DD."`
	PeriodTo         string   `json:"periodTo" example:"2025-01-01" required:"true" description:"Last day of the period the annual item covers, as YYYY-MM-DD."`
	CommunityAmount  string   `json:"communityAmount" description:"Share of the community (HOA) charge in PLN as a decimal string; positive is charged to the apartment." example:"320.50" required:"true"`
	FlatBasis        string   `json:"flatBasis" description:"Flat basis value (for example apartment area in m²) printed on the annual settlement; a decimal string." example:"52.40" required:"true"`
	CommunityBasis   string   `json:"communityBasis" description:"Basis value (for example m² or share) on which the community amount was calculated; a decimal string." example:"52.40" required:"true"`
	Coefficient      string   `json:"coefficient" description:"Coefficient printed on the annual settlement that scales the basis to the amount; a decimal string." example:"0.85" required:"true"`
	Amount           string   `json:"amount" description:"Amount charged to the apartment for this annual item in PLN as a decimal string; positive means charged." example:"150.40" required:"true"`
}

// AnnualSettlementDTO is an annual settlement.
type AnnualSettlementDTO struct {
	_ struct{} `description:"Annual settlement document of an apartment: header, origin and line items."`
	DocumentDTO
	Items []AnnualItemDTO `json:"items" description:"Line items of the annual settlement, in printout order; empty when the document has no items." required:"true"`
}

// ApartmentSettlementsDTO is one apartment's settlements: the periods and the
// two selected records. Readings are those of every listed utility period,
// as ReadingsQuery asks; ReadingMeters every meter with a reading in them.
type ApartmentSettlementsDTO struct {
	_              struct{}              `description:"Admin view of one apartment's settlements with the selected period, year and readings."`
	UtilityPeriods []PeriodDTO           `json:"utilityPeriods" description:"Periods (YYYYMM, Europe/Warsaw) for which a utility settlement exists; empty when none." required:"true"`
	Utility        *UtilitySettlementDTO `json:"utility" description:"Utility settlements of the apartment by period; see UtilitySettlement." required:"true"`
	Readings       []MeterReadingDTO     `json:"readings" description:"Meter readings in the selected order; empty when the apartment has no readings for the meter." required:"true"`
	ReadingMeters  []MeterOptionDTO      `json:"readingMeters" description:"Meters that have readings for the apartment, for the meter picker; empty when there are none." required:"true"`
	ReadingsQuery  ReadingsQuery         `json:"readingsQuery" required:"true" description:"The meter, period and sort the readings are shown with; see ReadingsQuery."`
	AnnualPeriods  []PeriodDTO           `json:"annualPeriods" description:"Settlement periods (YYYYMM, Europe/Warsaw) for which an annual settlement exists; empty when none." required:"true"`
	Annual         *AnnualSettlementDTO  `json:"annual" description:"Annual settlements of the apartment, grouped by settlement year; empty when none were imported." required:"true"`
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
	_           struct{} `description:"The apartment the settlement views open on for the caller; null when the caller has none."`
	ApartmentID *string  `json:"apartmentId" description:"cuid2 identifier of the apartment this record belongs to; always the caller's own apartment on tenant endpoints." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
}

// TenantSettlementsDTO is one apartment of the caller and its settlements:
// the options to choose from, the chosen one and its data.
type TenantSettlementsDTO struct {
	_          struct{}                `description:"Settlements of one apartment for the tenant view: utility and annual documents plus meter readings."`
	Apartments []apartments.OptionDto  `json:"apartments" description:"Apartments assigned to the caller that have data for this view, ordered by address; empty when the caller has none." required:"true"`
	Apartment  apartments.OptionDto    `json:"apartment" required:"true" description:"The apartment the settlements belong to, with its association."`
	Data       ApartmentSettlementsDTO `json:"data" required:"true" description:"The settlements of the apartment: its periods and the selected documents."`
}
