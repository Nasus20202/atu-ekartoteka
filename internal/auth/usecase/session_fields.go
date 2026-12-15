package usecase

import (
	"context"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/requestmemo"
	userstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"
)

// sessionFieldsName keys the memoized account row of one user.
const sessionFieldsName = "session-fields:"

// SessionFieldsReader reads the session fields of an account.
type SessionFieldsReader interface {
	FindSessionFields(ctx context.Context, id string) (*userstore.SessionFields, error)
}

// SessionFieldsOf reads the role, status and forced password change of an
// account. A request reads the row once, and every check of that request
// reuses it; the next request reads it again, so a change takes effect on the
// next request.
func SessionFieldsOf(ctx context.Context, users SessionFieldsReader, userID string) (*userstore.SessionFields, error) {
	return requestmemo.Once(ctx, sessionFieldsName+userID, func() (*userstore.SessionFields, error) {
		return users.FindSessionFields(ctx, userID)
	})
}
