package users

// IsAccountStatus reports whether the value names an account status.
func IsAccountStatus(value string) bool {
	switch Status(value) {
	case StatusPending, StatusApproved, StatusRejected:
		return true
	}
	return false
}
