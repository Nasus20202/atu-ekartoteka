package auth

// IsApprovedStatus is the allowlist check for account access: only an approved
// account may read tenant data, so a new status is never access by omission.
// The empty status stands for a missing one.
func IsApprovedStatus(status AccountStatus) bool {
	return status == StatusApproved
}

// IsApprovedAccount reports an account with an approved status.
func IsApprovedAccount(user *Access) bool {
	return user != nil && IsApprovedStatus(user.Status)
}

// IsAdminRole reports the admin role.
func IsAdminRole(role UserRole) bool {
	return role == RoleAdmin
}

// IsApprovedAdmin reports an approved account with the admin role.
func IsApprovedAdmin(user *Access) bool {
	return IsApprovedAccount(user) && IsAdminRole(user.Role)
}
