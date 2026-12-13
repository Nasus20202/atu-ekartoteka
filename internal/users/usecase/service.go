// Package usecase holds the admin user flows: listing, creating accounts,
// changing status and the bulk invitation and assignment batches.
package usecase

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/admin"
	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/email"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
	userstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"
)

// English API messages (English; the SPA translates them).
const (
	InvalidRoleMessage        = "Invalid role"
	InvalidStatusMessage      = "Invalid status"
	InvalidAccountStatus      = "Invalid account status"
	InvalidSortingMessage     = "Invalid sorting"
	MissingFieldsMessage      = "Missing required fields"
	InvalidApartmentList      = "Invalid apartment list"
	UserNotFoundMessage       = "User not found"
	ApartmentsNotFoundMessage = "Some apartments were not found"
	ApartmentOccupiedMessage  = "Some apartments are already assigned to another user"
	NoApartmentsMessage       = "Select at least one apartment"
	CreateFailedMessage       = "Failed to create user"
	UpdateFailedMessage       = "Failed to update user"
	LoadFailedMessage         = "Failed to load users"
	BulkCreateFailedMessage   = "Failed to create accounts"
	BulkAssignFailedMessage   = "Failed to assign apartments"
	InvalidRequestBodyMessage = "Invalid request body"
)

const moduleUsers = "users"
const moduleBulkUsers = "users.bulk"

// Users is the account store.
type Users interface {
	FindByEmail(ctx context.Context, email string) (*users.User, error)
	FindByID(ctx context.Context, id string) (*users.User, error)
	Create(ctx context.Context, account userstore.NewAccount) (*users.User, error)
	CreateWithApartments(ctx context.Context, account userstore.NewAccount, apartmentIDs []string) (*users.User, error)
	ListAdminUsers(ctx context.Context, query admin.UsersQuery) ([]users.DtoSource, int64, error)
	UpdateStatus(ctx context.Context, userID string, status users.Status, apartmentIDs *[]string, now time.Time) (*users.User, []apartments.Apartment, error)
}

// Apartments is the apartment assignment store.
type Apartments interface {
	Availability(ctx context.Context, apartmentIDs []string, userID string) (apartments.Availability, error)
	ListUnassignedByIDs(ctx context.Context, apartmentIDs []string) ([]apartments.UnassignedApartment, error)
	AssignUnassigned(ctx context.Context, userID string, apartmentIDs []string, now time.Time) (int64, error)
}

// Mailer sends the account emails. A failure is a value, never a panic.
type Mailer interface {
	SendAccountApproved(ctx context.Context, to, name string) email.Result
	SendAccountActivation(ctx context.Context, to, tempPassword, name string) email.Result
}

// Metrics records the ekartoteka.auth counters.
type Metrics interface {
	RecordAccountStatusChange(ctx context.Context, status string)
	RecordInvites(ctx context.Context, counts telemetry.InviteCounts)
	RecordAssignments(ctx context.Context, counts telemetry.AssignmentCounts)
}

// Service runs the admin user flows.
type Service struct {
	Users      Users
	Apartments Apartments
	Mail       Mailer
	Metrics    Metrics
	Logger     func(module string) *zap.Logger
	Now        func() time.Time
}

func (s *Service) now() time.Time {
	now := time.Now
	if s.Now != nil {
		now = s.Now
	}
	return now().UTC().Truncate(time.Millisecond)
}

func (s *Service) logger(module string) *zap.Logger {
	if s.Logger == nil {
		return zap.NewNop()
	}
	return s.Logger(module)
}

func nameOrEmpty(name *string) string {
	if name == nil {
		return ""
	}
	return *name
}
