package voting

// IDResult is the id of a created or changed voting.
type IDResult struct {
	ID string `json:"id"`
}

// StatusResult is the new status of a voting.
type StatusResult struct {
	Status Status `json:"status"`
}

// NotifyResult counts the sent and failed notifications.
type NotifyResult struct {
	Sent   int `json:"sent"`
	Failed int `json:"failed"`
}
