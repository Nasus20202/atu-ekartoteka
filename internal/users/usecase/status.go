package usecase

import (
	"context"
	"encoding/json"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

// StatusResult is the updated user of a status change.
type StatusResult struct {
	_    struct{}  `description:"Result of a status change: the updated account record."`
	User users.Dto `json:"user" description:"The account this section describes; see the user schema for its fields." required:"true"`
}

// StatusInput is what the browser sent; the fields are checked here by type,
// because the order of the checks decides which message the admin sees.
type StatusInput struct {
	AdminID      string
	UserID       json.RawMessage
	Status       json.RawMessage
	ApartmentIDs json.RawMessage
}

// UpdateStatus approves, rejects or reinstates an account and, when
// apartmentIds was sent, replaces its apartment assignments.
func (s *Service) UpdateStatus(ctx context.Context, in StatusInput) sharedusecase.Result[StatusResult] {
	logger := s.logger(moduleUsers)
	userID, userIsString := rawString(in.UserID)
	statusValue, statusIsString := rawString(in.Status)
	logging.FromContext(ctx, logger).Info("Admin attempting to update user status", zap.Any("adminId", in.AdminID), zap.Any("user_id", userID), zap.Any("status", statusValue))

	if !userIsString || userID == "" || rawAbsent(in.Status) {
		return sharedusecase.Invalid[StatusResult](MissingFieldsMessage)
	}
	var apartmentIDs *[]string
	if len(in.ApartmentIDs) > 0 {
		ids, ok := rawArrayOfStrings(in.ApartmentIDs)
		if !ok {
			return sharedusecase.Invalid[StatusResult](InvalidApartmentList)
		}
		// A repeated ID would make the count of existing apartments differ
		// from the list length.
		deduped := dedupeStrings(ids)
		apartmentIDs = &deduped
	}
	if !statusIsString || !users.IsAccountStatus(statusValue) {
		return sharedusecase.Invalid[StatusResult](InvalidStatusMessage)
	}
	status := users.Status(statusValue)

	user, err := s.Users.FindByID(ctx, userID)
	if err != nil {
		logging.FromContext(ctx, logger).Error("User update error", zap.Error(err))
		return sharedusecase.Failed[StatusResult](UpdateFailedMessage)
	}
	if user == nil {
		return sharedusecase.NotFound[StatusResult](UserNotFoundMessage)
	}

	if auth.IsApprovedStatus(status) && apartmentIDs != nil && len(*apartmentIDs) > 0 {
		availability, err := s.Apartments.Availability(ctx, *apartmentIDs, userID)
		if err != nil {
			logging.FromContext(ctx, logger).Error("User update error", zap.Error(err))
			return sharedusecase.Failed[StatusResult](UpdateFailedMessage)
		}
		if availability.Found != len(*apartmentIDs) {
			return sharedusecase.NotFound[StatusResult](ApartmentsNotFoundMessage)
		}
		if availability.OccupiedByOthers > 0 {
			return sharedusecase.Invalid[StatusResult](ApartmentOccupiedMessage)
		}
	}

	updated, owned, err := s.Users.UpdateStatus(ctx, userID, status, apartmentIDs, s.now())
	if err != nil {
		logging.FromContext(ctx, logger).Error("User update error", zap.Error(err))
		return sharedusecase.Failed[StatusResult](UpdateFailedMessage)
	}
	if updated == nil {
		return sharedusecase.NotFound[StatusResult](UserNotFoundMessage)
	}
	if s.Metrics != nil {
		s.Metrics.RecordAccountStatusChange(ctx, string(status))
	}
	logging.FromContext(ctx, logger).Info("User status updated", zap.Any("adminId", in.AdminID), zap.Any("user_id", userID), zap.String("status", string(status)), zap.Int("apartmentCount", len(owned)))

	// Notify only when the account was just approved, and never an admin:
	// the assignment flow sends no email to admin assignees either.
	if auth.IsApprovedStatus(status) && !auth.IsApprovedStatus(user.Status) && !auth.IsAdminRole(updated.Role) {
		s.notifyApproved(ctx, updated)
	}

	source := users.DtoSource{
		ID: updated.ID, Email: updated.Email, Name: updated.Name,
		Role: updated.Role, Status: updated.Status,
		EmailVerified: updated.EmailVerified, MustChangePassword: updated.MustChangePassword,
		CreatedAt: updated.CreatedAt, UpdatedAt: updated.UpdatedAt,
		Apartments: owned,
	}
	return sharedusecase.Ok(StatusResult{User: users.ToDto(source)})
}

// notifyApproved sends the approval email; a failure is only logged, so it
// never breaks the approval.
func (s *Service) notifyApproved(ctx context.Context, user *users.User) {
	logger := s.logger(moduleUsers)
	result := s.Mail.SendAccountApproved(ctx, user.Email, nameOrEmpty(user.Name))
	if result.OK {
		logging.FromContext(ctx, logger).Info("Account approved notification sent", zap.Any("user_id", user.ID))
		return
	}
	logging.FromContext(ctx, logger).Error("Failed to send account approved notification", zap.Any("user_id", user.ID), zap.String("reason", string(result.Reason)))
}
