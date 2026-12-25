// Package users holds the user model, its DTOs and the name input rule.
package users

import (
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
)

// Role is the role of an account.
type Role = auth.UserRole

// Roles.
const (
	RoleAdmin  = auth.RoleAdmin
	RoleTenant = auth.RoleTenant
)

// Status is the approval status of an account.
type Status = auth.AccountStatus

// Account statuses.
const (
	StatusPending  = auth.StatusPending
	StatusApproved = auth.StatusApproved
	StatusRejected = auth.StatusRejected
)

// AuthMethod is how an account signs in.
type AuthMethod string

// Sign-in methods.
const (
	AuthCredentials AuthMethod = "CREDENTIALS"
	AuthGoogle      AuthMethod = "GOOGLE"
)

// TotpStatus is the 2FA enrollment state of an account.
type TotpStatus string

// 2FA enrollment states.
const (
	TotpDisabled TotpStatus = "DISABLED"
	TotpPending  TotpStatus = "PENDING"
	TotpEnabled  TotpStatus = "ENABLED"
)

// User is an account. The password hash is not part of the DTOs.
type User struct {
	ID                 string
	Email              string
	Password           *string
	Name               *string
	Role               Role
	Status             Status
	EmailVerified      bool
	MustChangePassword bool
	AuthMethod         *AuthMethod
	TotpStatus         TotpStatus
	TotpSecret         *string
	CreatedAt          time.Time
	UpdatedAt          time.Time
}
