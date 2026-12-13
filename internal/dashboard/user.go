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
	apartments.SummaryDto
	HomeownersAssociation HoaNoticeDto                 `json:"homeownersAssociation"`
	ChargeNotifications   []apartments.NotificationDto `json:"chargeNotifications"`
	Payments              []payments.Dto               `json:"payments"`
}

// UserDto is the dashboard user: the account fields without the
// password hash, and its apartments.
type UserDto struct {
	ID                 string         `json:"id"`
	Email              string         `json:"email"`
	Name               *string        `json:"name"`
	Role               users.Role     `json:"role"`
	Status             users.Status   `json:"status"`
	EmailVerified      bool           `json:"emailVerified"`
	MustChangePassword bool           `json:"mustChangePassword"`
	CreatedAt          isotime.Time   `json:"createdAt"`
	UpdatedAt          isotime.Time   `json:"updatedAt"`
	Apartments         []ApartmentDto `json:"apartments"`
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
