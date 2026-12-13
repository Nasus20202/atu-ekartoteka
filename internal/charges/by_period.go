package charges

import (
	"slices"
	"strings"
)

// ApartmentWithCharges is an apartment of the tenant with its charges in the history window.
type ApartmentWithCharges struct {
	ID       string
	Number   string
	Address  *string
	Building *string
	HoaName  string
	Charges  []Charge
}

// ApartmentPeriodData is the charges of one apartment in one period.
type ApartmentPeriodData struct {
	ApartmentID      string       `json:"apartmentId"`
	ApartmentNumber  string       `json:"apartmentNumber"`
	ApartmentAddress string       `json:"apartmentAddress"`
	HoaName          string       `json:"hoaName"`
	Charges          []DisplayDto `json:"charges"`
}

// SortedPeriods lists the periods from newest to oldest.
func SortedPeriods[T any](chargesByPeriod map[string]T) []string {
	periods := make([]string, 0, len(chargesByPeriod))
	for period := range chargesByPeriod {
		periods = append(periods, period)
	}
	slices.Sort(periods)
	slices.Reverse(periods)
	return periods
}

// ToActivePeriod converts the "YYYY-MM" month of an address to a "YYYYMM" period; nil without a month.
func ToActivePeriod(month string) *string {
	if month == "" {
		return nil
	}
	period := strings.Replace(month, "-", "", 1)
	return &period
}
