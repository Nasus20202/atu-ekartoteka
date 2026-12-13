package usecase

import (
	"bytes"
	"context"
	"encoding/json"
	"unicode/utf8"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
	userstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"
)

const (
	currentPasswordRequiredMessage = "Current password is required to change the password"
	currentPasswordWrongMessage    = "Current password is incorrect"
	invalidPasswordMessage         = "Incorrect password"
	profileNotFoundMessage         = "User not found"
	updateFailedMessage            = "Failed to update the profile"

	changeName     = "name"
	changePassword = "password"
)

// ProfileChanges are the values as the browser sent them; an absent field is
// empty. They are checked by type here, because the order of the checks
// decides which message the user sees.
type ProfileChanges struct {
	Name            json.RawMessage
	CurrentPassword json.RawMessage
	NewPassword     json.RawMessage
}

// UpdateProfile changes the name and, with the current password (or a forced
// change pending in the database), the password.
func (s *Service) UpdateProfile(ctx context.Context, userID string, changes ProfileChanges) usecase.Result[users.Dto] {
	logger := s.Logger(moduleProfile)
	requested := []string{}
	if len(changes.Name) > 0 {
		requested = append(requested, changeName)
	}
	if jsonTruthy(changes.NewPassword) {
		requested = append(requested, changePassword)
	}
	logging.FromContext(ctx, logger).Info("Profile update requested", zap.Any("user_id", userID), zap.Any("changes", requested))

	if !users.IsNameInputValid(changes.Name) {
		return usecase.Invalid[users.Dto](users.InvalidNameMessage)
	}
	failed := func(err error) usecase.Result[users.Dto] {
		logging.FromContext(ctx, logger).Error(updateFailedMessage, zap.Error(err))
		return usecase.Failed[users.Dto](updateFailedMessage)
	}
	user, err := s.Users.FindByID(ctx, userID)
	if err != nil {
		return failed(err)
	}
	if user == nil {
		return usecase.NotFound[users.Dto](profileNotFoundMessage)
	}
	hash, message, err := s.newPasswordHash(ctx, user, changes)
	if err != nil {
		return failed(err)
	}
	if message != "" {
		return usecase.Invalid[users.Dto](message)
	}

	change := userstore.ProfileChange{PasswordHash: hash, Now: s.now()}
	if len(changes.Name) > 0 {
		change.SetName = true
		var name string
		if json.Unmarshal(changes.Name, &name) == nil && name != "" {
			change.Name = &name
		}
	}
	updated, err := s.Users.UpdateProfile(ctx, userID, change)
	if err == nil && updated == nil {
		return usecase.NotFound[users.Dto](profileNotFoundMessage)
	}
	if err != nil {
		return failed(err)
	}
	logging.FromContext(ctx, logger).Info("Profile updated successfully", zap.Any("user_id", userID), zap.Any("changes", requested))
	return usecase.Ok(users.ToDto(users.DtoSource{
		ID: updated.ID, Email: updated.Email, Name: updated.Name, Role: updated.Role, Status: updated.Status,
		EmailVerified: updated.EmailVerified, MustChangePassword: updated.MustChangePassword,
		CreatedAt: updated.CreatedAt, UpdatedAt: updated.UpdatedAt,
	}))
}

// newPasswordHash returns the hash of the new password, nil when the password
// does not change, or the message of a refused change.
func (s *Service) newPasswordHash(ctx context.Context, user *users.User, changes ProfileChanges) (*string, string, error) {
	if !jsonTruthy(changes.NewPassword) {
		return nil, "", nil
	}
	newPassword, isString := jsonString(changes.NewPassword)
	if isString && utf8.RuneCountInString(newPassword) < auth.MinPasswordLength {
		return nil, auth.PasswordTooShortMessage, nil
	}
	if !isString {
		return nil, invalidPasswordMessage, nil
	}
	// The database value is authoritative: a stale token must not relax the
	// current password check.
	if !user.MustChangePassword {
		if user.AuthMethod != nil && *user.AuthMethod == users.AuthGoogle {
			return nil, googlePasswordMessage, nil
		}
		current, currentIsString := jsonString(changes.CurrentPassword)
		if !currentIsString || current == "" {
			return nil, currentPasswordRequiredMessage, nil
		}
		if user.Password == nil || !auth.ComparePassword(*user.Password, current) {
			logging.FromContext(ctx, s.Logger(moduleProfile)).Warn("Failed password change attempt: incorrect current password", zap.Any("user_id", user.ID))
			return nil, currentPasswordWrongMessage, nil
		}
	}
	hash, err := auth.HashPassword(newPassword)
	if err != nil {
		return nil, "", err
	}
	return &hash, "", nil
}

// jsonString decodes a JSON string; false for any other value.
func jsonString(raw json.RawMessage) (string, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '"' {
		return "", false
	}
	var value string
	return value, json.Unmarshal(trimmed, &value) == nil
}

// jsonTruthy reports whether a JSON value is present and neither null,
// false, zero nor an empty string; an absent one is false.
func jsonTruthy(raw json.RawMessage) bool {
	var value any
	if len(bytes.TrimSpace(raw)) == 0 || json.Unmarshal(raw, &value) != nil {
		return false
	}
	switch v := value.(type) {
	case nil:
		return false
	case bool:
		return v
	case float64:
		return v != 0
	case string:
		return v != ""
	default:
		return true
	}
}
