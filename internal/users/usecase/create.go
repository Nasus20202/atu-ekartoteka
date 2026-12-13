package usecase

import (
	"context"
	"encoding/json"
	"net/url"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/admin"
	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
	userstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"
)

// ListPage is one page of the admin user list.
type ListPage struct {
	Users      []users.Dto      `json:"users"`
	Pagination admin.Pagination `json:"pagination"`
}

// List parses the list query and returns one page of users as DTOs. The
// validation messages of the query parser are mapped to English here.
func (s *Service) List(ctx context.Context, params url.Values) sharedusecase.Result[ListPage] {
	parsed := admin.ParseUsersQuery(params)
	if parsed.Error != "" {
		return sharedusecase.Invalid[ListPage](listErrorMessage(parsed.Error))
	}
	query := parsed.Query
	sources, total, err := s.Users.ListAdminUsers(ctx, query)
	if err != nil {
		logging.FromContext(ctx, s.logger(moduleUsers)).Error("Users fetch error", zap.Error(err))
		return sharedusecase.Failed[ListPage](LoadFailedMessage)
	}
	page := ListPage{
		Users:      make([]users.Dto, len(sources)),
		Pagination: admin.ToPagination(query.Page, query.Limit, total),
	}
	for i, source := range sources {
		page.Users[i] = users.ToDto(source)
	}
	return sharedusecase.Ok(page)
}

func listErrorMessage(message string) string {
	switch message {
	case admin.InvalidRoleMessage:
		return InvalidRoleMessage
	case admin.InvalidStatus:
		return InvalidStatusMessage
	case admin.InvalidSortMessage:
		return InvalidSortingMessage
	default:
		return message
	}
}

// CreatedUser is an account an admin created.
type CreatedUser struct {
	ID        string       `json:"id"`
	Email     string       `json:"email"`
	Name      *string      `json:"name"`
	Role      users.Role   `json:"role"`
	Status    users.Status `json:"status"`
	CreatedAt isotime.Time `json:"createdAt"`
}

// CreateInput is what the browser sent. Email and password arrive as strings
// or not at all; name, role and status are checked here by type, because the
// order of the checks decides which message the admin sees.
type CreateInput struct {
	AdminID  string
	Email    string
	Password string
	Name     json.RawMessage
	Role     json.RawMessage
	Status   json.RawMessage
}

// Create creates an account with an admin-chosen temporary password, which
// the new account must change at its first sign-in.
func (s *Service) Create(ctx context.Context, in CreateInput) sharedusecase.Result[CreatedUser] {
	logger := s.logger(moduleUsers)
	email := auth.NormalizeEmail(in.Email)
	logging.FromContext(ctx, logger).Info("Admin creating new user", zap.Any("adminId", in.AdminID))

	if message := auth.ValidateCredentials(email, in.Password); message != "" {
		return sharedusecase.Invalid[CreatedUser](message)
	}
	role, message := enumField(in.Role, InvalidRoleMessage, string(users.RoleAdmin), string(users.RoleTenant))
	if message != "" {
		return sharedusecase.Invalid[CreatedUser](message)
	}
	status, message := enumField(in.Status, InvalidAccountStatus,
		string(users.StatusPending), string(users.StatusApproved), string(users.StatusRejected))
	if message != "" {
		return sharedusecase.Invalid[CreatedUser](message)
	}
	if !users.IsNameInputValid(in.Name) {
		return sharedusecase.Invalid[CreatedUser](users.InvalidNameMessage)
	}

	existing, err := s.Users.FindByEmail(ctx, email)
	if err != nil {
		logging.FromContext(ctx, logger).Error("Failed to create user", zap.Error(err))
		return sharedusecase.Failed[CreatedUser](CreateFailedMessage)
	}
	if existing != nil {
		logging.FromContext(ctx, logger).Warn("User creation failed: e-mail already in use", zap.Any("adminId", in.AdminID))
		return sharedusecase.Invalid[CreatedUser](auth.EmailTakenMessage)
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		logging.FromContext(ctx, logger).Error("Failed to create user", zap.Error(err))
		return sharedusecase.Failed[CreatedUser](CreateFailedMessage)
	}
	account := userstore.NewAccount{
		Email: email, PasswordHash: &hash,
		Role:               users.Role(roleOr(role, string(users.RoleTenant))),
		Status:             users.Status(roleOr(status, string(users.StatusPending))),
		MustChangePassword: true,
		AuthMethod:         users.AuthCredentials,
		Now:                s.now(),
	}
	if name, ok := rawString(in.Name); ok && name != "" {
		account.Name = &name
	}
	user, err := s.Users.Create(ctx, account)
	if err != nil {
		logging.FromContext(ctx, logger).Error("Failed to create user", zap.Error(err))
		return sharedusecase.Failed[CreatedUser](CreateFailedMessage)
	}
	if user == nil {
		logging.FromContext(ctx, logger).Warn("User creation failed: e-mail already in use", zap.Any("adminId", in.AdminID))
		return sharedusecase.Invalid[CreatedUser](auth.EmailTakenMessage)
	}
	logging.FromContext(ctx, logger).Info("Admin created user", zap.Any("adminId", in.AdminID), zap.Any("user_id", user.ID))
	return sharedusecase.Ok(CreatedUser{
		ID: user.ID, Email: user.Email, Name: user.Name,
		Role: user.Role, Status: user.Status, CreatedAt: isotime.Time(user.CreatedAt),
	})
}

// enumField reads an optional enum field: absent, null and empty mean "not
// sent"; any other value must be one of the choices.
func enumField(raw json.RawMessage, invalidMessage string, choices ...string) (string, string) {
	if rawAbsent(raw) {
		return "", ""
	}
	value, ok := rawString(raw)
	if !ok {
		return "", invalidMessage
	}
	for _, choice := range choices {
		if value == choice {
			return value, ""
		}
	}
	return "", invalidMessage
}

func roleOr(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
