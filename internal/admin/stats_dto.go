package admin

// AssociationStatsDto holds the counts and data dates of one homeowners association.
type AssociationStatsDto struct {
	_                  struct{} `description:"Per-association slice of the database statistics, sized by the association's data."`
	ID                 string   `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Name               string   `json:"name" description:"Display name of the record (association, account or meter); never empty in a complete record." example:"Jan Kowalski" required:"true"`
	Apartments         int      `json:"apartments" description:"Apartments assigned to the caller that have data for this view, ordered by address; empty when the caller has none." example:"3" required:"true"`
	Charges            int      `json:"charges" description:"Charges of the apartment grouped by period (YYYYMM), oldest first; empty when the apartment has no charges." example:"3" required:"true"`
	Notifications      int      `json:"notifications" description:"Dashboard notifications derived from the association's data, newest first; empty when there is nothing to notify about." example:"3" required:"true"`
	Payments           int      `json:"payments" description:"Payments of the apartment, oldest first; empty when the apartment has no payments." example:"3" required:"true"`
	UtilitySettlements int      `json:"utilitySettlements" description:"Number of stored utility settlement documents; a count, never negative." example:"3" required:"true"`
	AnnualSettlements  int      `json:"annualSettlements" description:"Number of stored annual settlement documents; a count, never negative." example:"3" required:"true"`
	// LastChargePeriod is the first day (UTC) of the newest charge period, null without charges.
	LastChargePeriod      *string `json:"lastChargePeriod" description:"Last charge period (YYYYMM, Europe/Warsaw) stored for the association; null when it has no charges." example:"202412" required:"true"`
	ApartmentsDataDate    *string `json:"apartmentsDataDate" description:"Date (UTC ISO date-time) of the last apartments import for the association; null when apartments were never imported." example:"2025-01-15T10:30:00.000Z" required:"true"`
	ChargesDataDate       *string `json:"chargesDataDate" description:"Date (UTC ISO date-time) of the last charges import for the association; null when charges were never imported." example:"2025-01-15T10:30:00.000Z" required:"true"`
	NotificationsDataDate *string `json:"notificationsDataDate" description:"Date (UTC ISO date-time) of the last notifications import for the association; null when never imported." example:"2025-01-15T10:30:00.000Z" required:"true"`
}

// DataTypeStatsDto holds the totals of one data type. Dates are ISO strings, null when the type has none.
type DataTypeStatsDto struct {
	_             struct{} `description:"Rows and last-change date of one data type in the statistics."`
	Count         int      `json:"count" description:"Number of records in the group; a count, never negative." example:"3" required:"true"`
	RangeFrom     *string  `json:"rangeFrom" description:"Start of the data range as a UTC ISO date-time; null when the group holds no data." example:"2025-01-01T00:00:00.000Z" required:"true"`
	RangeTo       *string  `json:"rangeTo" description:"End of the data range as a UTC ISO date-time; null when the group holds no data." example:"2025-12-31T00:00:00.000Z" required:"true"`
	LastChangedAt *string  `json:"lastChangedAt" description:"Date-time (UTC ISO 8601) of the last change to the group; null when nothing was ever recorded." example:"2025-01-15T10:30:00.000Z" required:"true"`
}

// ApartmentStatsDto adds the active apartments to the totals.
type ApartmentStatsDto struct {
	_ struct{} `description:"Apartment counts of an association in the statistics (all, active, assigned)."`
	DataTypeStatsDto
	Active int `json:"active" description:"Number of active apartments in the group; a count, never negative." example:"3" required:"true"`
}

// DatabaseStatsDto is the summary of every data type.
type DatabaseStatsDto struct {
	Hoa                DataTypeStatsDto  `json:"hoa" required:"true" description:"Row count and last-change date of the homeowners' associations."`
	Apartments         ApartmentStatsDto `json:"apartments" required:"true" description:"Row count and last-change date of the apartments, with the active and assigned breakdown."`
	Users              DataTypeStatsDto  `json:"users" required:"true" description:"Row count and last-change date of the user accounts."`
	Charges            DataTypeStatsDto  `json:"charges" required:"true" description:"Row count and last-change date of the stored charges."`
	Notifications      DataTypeStatsDto  `json:"notifications" required:"true" description:"Row count and last-change date of the stored charge notifications."`
	Payments           DataTypeStatsDto  `json:"payments" required:"true" description:"Row count and last-change date of the stored payment records."`
	UtilitySettlements DataTypeStatsDto  `json:"utilitySettlements" required:"true" description:"Row count and last-change date of the utility settlement documents."`
	MeterReadings      DataTypeStatsDto  `json:"meterReadings" required:"true" description:"Row count and last-change date of the stored meter readings."`
	AnnualSettlements  DataTypeStatsDto  `json:"annualSettlements" required:"true" description:"Row count and last-change date of the annual settlement documents."`
}

// StatsDto is the response of GET /api/admin/stats. Associations is present only when the
// request carries the associations query parameter.
type StatsDto struct {
	_ struct{} `description:"Database statistics: entity row counts, last-change dates and per-association breakdowns."`
	DatabaseStatsDto
	Associations *[]AssociationStatsDto `json:"associations,omitempty" description:"Homeowners' associations covered by the statistics, one entry per association; empty when none exist."`
}

// Query parameter that asks the stats endpoint for the per-association totals, and the
// only value of it that includes them.
const (
	AssociationsQueryParam = "associations"
	AssociationsQueryValue = "true"
)
