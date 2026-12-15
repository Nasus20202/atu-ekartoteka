package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/auth/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/requestmemo"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
	userstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"
)

const testUserID = "user-1"

// countingUsers counts the session-field reads and returns the fields it holds.
type countingUsers struct {
	fields *userstore.SessionFields
	reads  int
}

func (c *countingUsers) FindSessionFields(_ context.Context, _ string) (*userstore.SessionFields, error) {
	c.reads++
	return c.fields, nil
}

func TestSessionFieldsOfReadsOncePerRequest(t *testing.T) {
	reader := &countingUsers{fields: &userstore.SessionFields{Role: users.RoleAdmin, Status: users.StatusApproved}}
	ctx := requestmemo.With(context.Background())

	for range 3 {
		fields, err := usecase.SessionFieldsOf(ctx, reader, testUserID)
		require.NoError(t, err)
		assert.Equal(t, reader.fields, fields)
	}
	assert.Equal(t, 1, reader.reads)
}

func TestSessionFieldsOfReadsAgainForANewRequest(t *testing.T) {
	reader := &countingUsers{fields: &userstore.SessionFields{Role: users.RoleTenant, Status: users.StatusApproved}}

	_, err := usecase.SessionFieldsOf(requestmemo.With(context.Background()), reader, testUserID)
	require.NoError(t, err)
	_, err = usecase.SessionFieldsOf(requestmemo.With(context.Background()), reader, testUserID)
	require.NoError(t, err)

	assert.Equal(t, 2, reader.reads)
}

func TestSessionFieldsOfSeesADemotionOnTheNextRequest(t *testing.T) {
	reader := &countingUsers{fields: &userstore.SessionFields{Role: users.RoleAdmin, Status: users.StatusApproved}}

	first, err := usecase.SessionFieldsOf(requestmemo.With(context.Background()), reader, testUserID)
	require.NoError(t, err)
	assert.Equal(t, users.RoleAdmin, first.Role)

	reader.fields = &userstore.SessionFields{Role: users.RoleTenant, Status: users.StatusApproved}
	second, err := usecase.SessionFieldsOf(requestmemo.With(context.Background()), reader, testUserID)
	require.NoError(t, err)
	assert.Equal(t, users.RoleTenant, second.Role)
}

func TestSessionFieldsOfDoesNotCacheErrors(t *testing.T) {
	failing := &failingUsers{}
	ctx := requestmemo.With(context.Background())

	_, err := usecase.SessionFieldsOf(ctx, failing, testUserID)
	require.Error(t, err)
	_, err = usecase.SessionFieldsOf(ctx, failing, testUserID)
	require.Error(t, err)

	assert.Equal(t, 2, failing.reads)
}

type failingUsers struct{ reads int }

func (f *failingUsers) FindSessionFields(_ context.Context, _ string) (*userstore.SessionFields, error) {
	f.reads++
	return nil, errors.New("database unavailable")
}
