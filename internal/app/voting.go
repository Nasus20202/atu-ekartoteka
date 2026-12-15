package app

import (
	"context"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	authusecase "github.com/nasus20202/atu-ekartoteka/internal/auth/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/email"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	userstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
	votingstore "github.com/nasus20202/atu-ekartoteka/internal/voting/store"
	"github.com/nasus20202/atu-ekartoteka/internal/voting/usecase"
)

// newVotingService builds the voting flows on their stores.
func newVotingService(db *database.DB, shared Shared) *usecase.Service {
	return &usecase.Service{
		Votings:  votingstore.NewVotings(db),
		Accounts: accountAccess{users: userstore.NewUsers(db)},
		Mail:     email.NewService(email.ConfigFromEnv(), logging.New("voting.email")),
		Metrics:  shared.Metrics.Voting,
		Logger:   logging.New,
	}
}

// accountAccess reads the access fields of an account from the primary.
type accountAccess struct {
	users *userstore.Users
}

// FindAccess implements usecase.Accounts.
func (a accountAccess) FindAccess(ctx context.Context, userID string) (*auth.Access, error) {
	fields, err := authusecase.SessionFieldsOf(ctx, a.users, userID)
	if err != nil || fields == nil {
		return nil, err
	}
	return &auth.Access{Role: fields.Role, Status: fields.Status}, nil
}

// FindContact implements usecase.Accounts.
func (a accountAccess) FindContact(ctx context.Context, userID string) (*voting.AccountContact, error) {
	user, err := a.users.FindByID(ctx, userID)
	if err != nil || user == nil {
		return nil, err
	}
	return &voting.AccountContact{Email: user.Email, Name: user.Name}, nil
}
