package charges

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/period"
)

// DashboardPeriods are the current and the previous month of the dashboard, as "YYYYMM".
type DashboardPeriods struct {
	CurrentPeriod  string
	PreviousPeriod string
}

// GetDashboardPeriods anchors the dashboard on the month of now (in the server's local zone) and the one before it.
func GetDashboardPeriods(now time.Time) DashboardPeriods {
	current := period.FromDate(now)
	previous := period.ToDate(current).AddDate(0, -1, 0)
	return DashboardPeriods{CurrentPeriod: current, PreviousPeriod: period.FromDate(previous)}
}

// PeriodTotal is the number of charge lines of a period and their total.
type PeriodTotal struct {
	Count int             `json:"count"`
	Total decimal.Decimal `json:"total"`
}

// TotalsByPeriod maps a "YYYYMM" period to its total; periods without charges are absent.
type TotalsByPeriod map[string]PeriodTotal

// Of returns the total stored for the period, or zero for a period without charges.
func (totals TotalsByPeriod) Of(period string) PeriodTotal {
	if total, found := totals[period]; found {
		return total
	}
	return PeriodTotal{Total: decimal.Zero}
}
