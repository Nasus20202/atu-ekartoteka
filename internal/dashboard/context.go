// Package dashboard holds the DTOs of the tenant dashboard, charges and
// payments endpoints.
package dashboard

// ContextDto is the shared dashboard context, computed from the request clock.
type ContextDto struct {
	_              struct{} `description:"Dashboard context of the caller: user id, the visible year window and the current, previous and cutoff periods."`
	UserID         string   `json:"userId" description:"cuid2 identifier of the user account; on tenant endpoints always the caller's own id." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	StartYear      int      `json:"startYear" description:"First year (for example 2025) shown in the tenant's history window." example:"2025" required:"true"`
	CurrentPeriod  string   `json:"currentPeriod" description:"Current settlement period in YYYYMM format (Europe/Warsaw), for example '202501'." example:"202501" required:"true"`
	PreviousPeriod string   `json:"previousPeriod" description:"Previous accounting period in YYYYMM format (Europe/Warsaw), relative to the current period." example:"202412" required:"true"`
	CutoffPeriod   string   `json:"cutoffPeriod" description:"Last period (YYYYMM, Europe/Warsaw) included in the stored data; charges after it are not shown." example:"202412" required:"true"`
}
