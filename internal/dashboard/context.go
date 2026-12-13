// Package dashboard holds the DTOs of the tenant dashboard, charges and
// payments endpoints.
package dashboard

// ContextDto is the shared dashboard context, computed from the request clock.
type ContextDto struct {
	UserID         string `json:"userId"`
	StartYear      int    `json:"startYear"`
	CurrentPeriod  string `json:"currentPeriod"`
	PreviousPeriod string `json:"previousPeriod"`
	CutoffPeriod   string `json:"cutoffPeriod"`
}
