package admin

// AssociationStatsDto holds the counts and data dates of one homeowners association.
type AssociationStatsDto struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	Apartments         int    `json:"apartments"`
	Charges            int    `json:"charges"`
	Notifications      int    `json:"notifications"`
	Payments           int    `json:"payments"`
	UtilitySettlements int    `json:"utilitySettlements"`
	AnnualSettlements  int    `json:"annualSettlements"`
	// LastChargePeriod is the first day (UTC) of the newest charge period, null without charges.
	LastChargePeriod      *string `json:"lastChargePeriod"`
	ApartmentsDataDate    *string `json:"apartmentsDataDate"`
	ChargesDataDate       *string `json:"chargesDataDate"`
	NotificationsDataDate *string `json:"notificationsDataDate"`
}

// DataTypeStatsDto holds the totals of one data type. Dates are ISO strings, null when the type has none.
type DataTypeStatsDto struct {
	Count         int     `json:"count"`
	RangeFrom     *string `json:"rangeFrom"`
	RangeTo       *string `json:"rangeTo"`
	LastChangedAt *string `json:"lastChangedAt"`
}

// ApartmentStatsDto adds the active apartments to the totals.
type ApartmentStatsDto struct {
	DataTypeStatsDto
	Active int `json:"active"`
}

// DatabaseStatsDto is the summary of every data type.
type DatabaseStatsDto struct {
	Hoa                DataTypeStatsDto  `json:"hoa"`
	Apartments         ApartmentStatsDto `json:"apartments"`
	Users              DataTypeStatsDto  `json:"users"`
	Charges            DataTypeStatsDto  `json:"charges"`
	Notifications      DataTypeStatsDto  `json:"notifications"`
	Payments           DataTypeStatsDto  `json:"payments"`
	UtilitySettlements DataTypeStatsDto  `json:"utilitySettlements"`
	MeterReadings      DataTypeStatsDto  `json:"meterReadings"`
	AnnualSettlements  DataTypeStatsDto  `json:"annualSettlements"`
}

// StatsDto is the response of GET /api/admin/stats. Associations is present only when the
// request carries the associations query parameter.
type StatsDto struct {
	DatabaseStatsDto
	Associations *[]AssociationStatsDto `json:"associations,omitempty"`
}

// Query parameter that asks the stats endpoint for the per-association totals, and the
// only value of it that includes them.
const (
	AssociationsQueryParam = "associations"
	AssociationsQueryValue = "true"
)
