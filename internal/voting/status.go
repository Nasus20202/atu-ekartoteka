package voting

import "time"

// StatusLabels are the Polish names of the statuses.
var StatusLabels = map[Status]string{
	StatusDraft:    "Wersja robocza",
	StatusActive:   "Aktywne",
	StatusClosed:   "Zakończone",
	StatusArchived: "Zarchiwizowane",
}

var transitions = map[Status][]Status{
	StatusDraft:    {StatusActive},
	StatusActive:   {StatusClosed, StatusArchived},
	StatusClosed:   {StatusArchived},
	StatusArchived: {},
}

// TenantVisibleStatuses are the statuses tenants can see.
var TenantVisibleStatuses = []Status{StatusActive, StatusClosed}

// IsStatus reports whether the value names a status.
func IsStatus(value string) bool {
	_, ok := transitions[Status(value)]
	return ok
}

// NextStatuses lists the statuses a voting may move to.
func NextStatuses(status Status) []Status { return transitions[status] }

// CanTransition reports whether a voting may move from one status to another.
func CanTransition(from, to Status) bool {
	for _, next := range transitions[from] {
		if next == to {
			return true
		}
	}
	return false
}

// IsEditable reports whether a voting can change: only a draft, because ballots exist only after publication.
func IsEditable(status Status) bool { return status == StatusDraft }

// IsTenantVisible reports whether tenants can see a voting in this status.
func IsTenantVisible(status Status) bool {
	return status == StatusActive || status == StatusClosed
}

// IsOpen reports whether a ballot is accepted: the voting is active and its deadline has not passed.
func IsOpen(status Status, endsAt *time.Time, now time.Time) bool {
	return status == StatusActive && (endsAt == nil || endsAt.UnixMilli() > now.UnixMilli())
}
