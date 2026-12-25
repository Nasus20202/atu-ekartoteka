// Package store holds the SQL of the user accounts.
package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/cuid"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

const (
	uniqueViolation      = "23505"
	serializationFailure = "40001"
)

// Users runs the account queries. Reads that decide access or follow a write
// of the same caller use the primary.
type Users struct {
	db *database.DB
}

// NewUsers creates the account store.
func NewUsers(db *database.DB) *Users {
	return &Users{db: db}
}

// SessionFields are what a session check needs: the access rule and the
// forced password change flag.
type SessionFields struct {
	Role               users.Role
	Status             users.Status
	MustChangePassword bool
	TotpStatus         users.TotpStatus
}

// NewAccount is the input of an account insert. The email must be normalised.
type NewAccount struct {
	Email              string
	PasswordHash       *string
	Name               *string
	Role               users.Role
	Status             users.Status
	EmailVerified      bool
	MustChangePassword bool
	AuthMethod         users.AuthMethod
	Now                time.Time
}

// ProfileChange says which profile fields change. A nil PasswordHash keeps
// the password; a set one also clears the forced change flag.
type ProfileChange struct {
	SetName      bool
	Name         *string
	PasswordHash *string
	Now          time.Time
}

// FindByEmail returns the account with this normalised email, or nil.
func (s *Users) FindByEmail(ctx context.Context, email string) (*users.User, error) {
	return one(New(s.db.Writer()).FindUserByEmail(ctx, email))
}

// FindByID returns the account, or nil when it no longer exists.
func (s *Users) FindByID(ctx context.Context, id string) (*users.User, error) {
	return one(New(s.db.Writer()).FindUserByID(ctx, id))
}

// FindSessionFields returns the session fields, or nil for a deleted account.
func (s *Users) FindSessionFields(ctx context.Context, id string) (*SessionFields, error) {
	row, err := New(s.db.Writer()).FindUserSessionFields(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &SessionFields{
		Role: users.Role(row.Role), Status: users.Status(row.Status), MustChangePassword: row.MustChangePassword,
		TotpStatus: users.TotpStatus(row.TotpStatus),
	}, nil
}

// Create inserts an account. It returns nil when the email is already taken,
// so a lost race is not an error.
func (s *Users) Create(ctx context.Context, account NewAccount) (*users.User, error) {
	user, err := one(New(s.db.Writer()).InsertUser(ctx, insertParams(account)))
	if isPgError(err, uniqueViolation) {
		return nil, nil
	}
	return user, err
}

// CreateFirstAdmin inserts the account only when no admin exists. The check
// and the insert run in one serializable transaction, so two concurrent setup
// requests cannot both create an admin. It returns nil when one exists.
func (s *Users) CreateFirstAdmin(ctx context.Context, account NewAccount) (*users.User, error) {
	var created *users.User
	err := s.db.InTx(ctx, func(ctx context.Context, tx database.Querier) error {
		queries := New(tx)
		if _, err := queries.FindAnyAdminID(ctx); !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		user, err := one(queries.InsertUser(ctx, insertParams(account)))
		created = user
		return err
	}, database.Serializable())
	if isPgError(err, serializationFailure) || isPgError(err, uniqueViolation) {
		return nil, nil
	}
	return created, err
}

// UpdateProfile changes the profile and returns the updated account.
func (s *Users) UpdateProfile(ctx context.Context, id string, change ProfileChange) (*users.User, error) {
	return one(New(s.db.Writer()).UpdateUserProfile(ctx, UpdateUserProfileParams{
		SetName: change.SetName, Name: change.Name,
		SetPassword: change.PasswordHash != nil, Password: change.PasswordHash,
		Now: change.Now, ID: id,
	}))
}

// AdminRecipient is an admin to notify.
type AdminRecipient struct {
	Email string
	Name  *string
}

// FindAdminEmails lists every admin account, whatever its status.
func (s *Users) FindAdminEmails(ctx context.Context) ([]AdminRecipient, error) {
	rows, err := New(s.db.Writer()).FindAdminEmails(ctx)
	if err != nil {
		return nil, err
	}
	recipients := make([]AdminRecipient, len(rows))
	for i, row := range rows {
		recipients[i] = AdminRecipient(row)
	}
	return recipients, nil
}

// DefaultApartmentID returns the first of the user's apartments by address,
// number and id.
func (s *Users) DefaultApartmentID(ctx context.Context, userID string) (string, bool, error) {
	id, err := New(s.db.Writer()).FindDefaultApartmentID(ctx, &userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	return id, err == nil, err
}

func insertParams(account NewAccount) InsertUserParams {
	method := AuthMethod(account.AuthMethod)
	return InsertUserParams{
		ID: cuid.New(), Email: account.Email, Password: account.PasswordHash, Name: account.Name,
		Role: UserRole(account.Role), Status: AccountStatus(account.Status),
		EmailVerified: account.EmailVerified, MustChangePassword: account.MustChangePassword,
		AuthMethod: &method, Now: account.Now,
	}
}

func one(row User, err error) (*users.User, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	user := toUser(row)
	return &user, nil
}

func toUser(row User) users.User {
	var method *users.AuthMethod
	if row.AuthMethod != nil {
		m := users.AuthMethod(*row.AuthMethod)
		method = &m
	}
	return users.User{
		ID: row.ID, Email: row.Email, Password: row.Password, Name: row.Name,
		Role: users.Role(row.Role), Status: users.Status(row.Status),
		EmailVerified: row.EmailVerified, MustChangePassword: row.MustChangePassword,
		AuthMethod: method, TotpStatus: users.TotpStatus(row.TotpStatus), TotpSecret: row.TotpSecret,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

func isPgError(err error, code string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code
}

// ListAllUserEmails lists the email of every account.
func (s *Users) ListAllUserEmails(ctx context.Context) ([]string, error) {
	rows, err := New(s.db.Writer()).ListAllUserEmails(ctx)
	if err != nil {
		return nil, err
	}
	return rows, nil
}
