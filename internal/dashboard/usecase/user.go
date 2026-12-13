package usecase

import (
	"context"
	"time"

	apartmentsstore "github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/dashboard"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

// DashboardUser returns the caller with its apartments, charge notifications
// and derived payments in the history window.
func (s *Service) DashboardUser(ctx context.Context, userID string, now time.Time) sharedusecase.Result[dashboard.UserDto] {
	contextDto, err := s.contextOf(ctx, userID, now)
	if err != nil {
		return failed[dashboard.UserDto](ctx, s, err)
	}
	var user *users.User
	var list []apartmentsstore.TenantApartment
	var notifications []charges.Notification
	var paymentList []payments.Payment
	// The four reads are independent; derive needs their results together.
	err = sharedusecase.RunAll(ctx,
		func(ctx context.Context) error { found, err := s.Users.FindByID(ctx, userID); user = found; return err },
		func(ctx context.Context) error {
			rows, err := s.Apartments.ListUserApartments(ctx, userID)
			list = rows
			return err
		},
		func(ctx context.Context) error {
			rows, err := s.Apartments.ListUserChargeNotifications(ctx, userID)
			notifications = rows
			return err
		},
		func(ctx context.Context) error {
			rows, err := s.Payments.ListUserPayments(ctx, userID, contextDto.StartYear)
			paymentList = rows
			return err
		},
	)
	if err != nil {
		return failed[dashboard.UserDto](ctx, s, err)
	}
	if user == nil {
		return sharedusecase.NotFound[dashboard.UserDto](userNotFoundMessage)
	}
	paymentList, err = s.derive(ctx, apartmentIDs(list), paymentList, contextDto.CutoffPeriod)
	if err != nil {
		return failed[dashboard.UserDto](ctx, s, err)
	}
	byPayment := groupPayments(paymentList)
	byNotification := groupNotifications(notifications)
	apartmentDtos := make([]dashboard.ApartmentDto, len(list))
	for i, tenant := range list {
		apartmentDtos[i] = dashboard.ToApartmentDto(
			tenant.Apartment, tenant.Hoa,
			byNotification[tenant.Apartment.ID], byPayment[tenant.Apartment.ID],
		)
	}
	return sharedusecase.Ok(dashboard.ToUserDto(*user, apartmentDtos))
}
