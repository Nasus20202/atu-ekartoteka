package dashboard

import (
	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

// ApartmentDto is an apartment of the dashboard user, with its
// notifications and derived payments.
type ApartmentDto struct {
	_ struct{} `description:"One apartment of the tenant dashboard with its association, charge notifications and payments."`
	apartments.SummaryDto
	HomeownersAssociation HoaNoticeDto                 `json:"homeownersAssociation" description:"The homeowners' association of the apartment; see the association schema for its fields." required:"true"`
	ChargeNotifications   []apartments.NotificationDto `json:"chargeNotifications" description:"Charge notifications shown on the dashboard for the apartment, newest first; empty when there is nothing to notify about." required:"true"`
	Payments              []payments.Dto               `json:"payments" description:"Payments of the apartment, oldest first; empty when the apartment has no payments." required:"true"`
}

// UserDto is the dashboard user: the account fields without the
// password hash, and its apartments.
type UserDto struct {
	_                  struct{}       `description:"Tenant dashboard view: the caller's account with apartments, charge notifications and payments."`
	ID                 string         `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Email              string         `json:"email" description:"E-mail address of the account, normalised to lower case; the identity of the account." example:"jan.kowalski@example.pl" required:"true"`
	Name               *string        `json:"name" description:"Display name of the record (association, account or meter); never empty in a complete record." example:"Jan Kowalski" required:"true"`
	Role               users.Role     `json:"role" example:"TENANT" enum:"ADMIN,TENANT" required:"true" description:"Role of the signed-in account: ADMIN or TENANT."`
	Status             users.Status   `json:"status" example:"APPROVED" enum:"PENDING,APPROVED,REJECTED" required:"true" description:"Approval status of the signed-in account: PENDING, APPROVED or REJECTED."`
	EmailVerified      bool           `json:"emailVerified" description:"True when the account's e-mail address has been confirmed through the verification link." example:"true" required:"true"`
	MustChangePassword bool           `json:"mustChangePassword" description:"True when the account must set a new password at next sign-in (initial or forced change); authorization always re-reads this from the database." example:"true" required:"true"`
	CreatedAt          isotime.Time   `json:"createdAt" description:"Creation date-time of the record in UTC (ISO 8601 with milliseconds); never null." example:"2025-01-15T10:30:00.000Z" required:"true"`
	UpdatedAt          isotime.Time   `json:"updatedAt" description:"Date-time (UTC ISO 8601) of the last change to the record; never null." example:"2025-01-15T10:30:00.000Z" required:"true"`
	Apartments         []ApartmentDto `json:"apartments" description:"Apartments assigned to the caller that have data for this view, ordered by address; empty when the caller has none." required:"true"`
}

// ToApartmentDto maps one dashboard apartment.
func ToApartmentDto(
	apartment apartments.Apartment,
	association hoa.HomeownersAssociation,
	notifications []charges.Notification,
	paymentList []payments.Payment,
) ApartmentDto {
	notificationDtos := make([]apartments.NotificationDto, len(notifications))
	for i, notification := range notifications {
		notificationDtos[i] = apartments.ToNotificationDto(notification)
	}
	paymentDtos := make([]payments.Dto, len(paymentList))
	for i, payment := range paymentList {
		paymentDtos[i] = payments.ToPdfDto(payment)
	}
	return ApartmentDto{
		SummaryDto:            apartments.ToSummaryDto(apartment),
		HomeownersAssociation: ToHoaNoticeDto(association),
		ChargeNotifications:   notificationDtos,
		Payments:              paymentDtos,
	}
}

// ToUserDto maps the dashboard user.
func ToUserDto(user users.User, list []ApartmentDto) UserDto {
	return UserDto{
		ID: user.ID, Email: user.Email, Name: user.Name, Role: user.Role, Status: user.Status,
		EmailVerified: user.EmailVerified, MustChangePassword: user.MustChangePassword,
		CreatedAt: isotime.Time(user.CreatedAt), UpdatedAt: isotime.Time(user.UpdatedAt),
		Apartments: list,
	}
}
