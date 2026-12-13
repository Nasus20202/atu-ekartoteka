package usecase

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

func rawJSON(value string) json.RawMessage { return json.RawMessage(value) }

func TestCreateDefaultsAndName(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	fake := &fakeUsers{byEmail: map[string]*users.User{}}
	svc := newService(fake, &fakeApartments{}, &fakeMailer{}, &fakeMetrics{})

	result := svc.Create(ctx, CreateInput{
		AdminID: "admin", Email: " Anna@Example.com ", Password: "password123",
		Name: rawJSON(`""`),
	})
	require.True(t, result.OK, "create: %+v", result)
	got := result.Data
	assert.Equal(t, "anna@example.com", got.Email, "created = %+v", got)
	assert.Nil(t, got.Name, "created = %+v", got)
	assert.Equal(t, users.RoleTenant, got.Role, "created = %+v", got)
	assert.Equal(t, users.StatusPending, got.Status, "created = %+v", got)
	assert.Equal(t, isotime.Time(testNow), got.CreatedAt, "created = %+v", got)
	account := fake.created[0]
	assert.True(t, account.MustChangePassword, "account = %+v, want temporary password, unverified, credentials", account)
	assert.False(t, account.EmailVerified, "account = %+v, want temporary password, unverified, credentials", account)
	assert.Equal(t, users.AuthCredentials, account.AuthMethod, "account = %+v, want temporary password, unverified, credentials", account)
	assert.NotNil(t, account.PasswordHash, "password must be hashed, got %v", account.PasswordHash)
	assert.NotEqual(t, "password123", *account.PasswordHash, "password must be hashed, got %v", account.PasswordHash)

	name := "Jan Kowalski"
	result = svc.Create(ctx, CreateInput{
		AdminID: "admin", Email: "jan@example.com", Password: "password123",
		Name: rawJSON(`"Jan Kowalski"`), Role: rawJSON(`"ADMIN"`), Status: rawJSON(`"APPROVED"`),
	})
	require.True(t, result.OK, "create admin: %+v", result)
	require.NotNil(t, result.Data.Name, "create admin: %+v", result)
	require.Equal(t, name, *result.Data.Name, "create admin: %+v", result)
	require.Equal(t, users.RoleAdmin, result.Data.Role, "create admin: %+v", result)
	require.Equal(t, users.StatusApproved, result.Data.Status, "create admin: %+v", result)
}

func TestCreateValidationOrder(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	existing := &users.User{ID: "u1", Email: "taken@example.com"}
	fake := &fakeUsers{byEmail: map[string]*users.User{"taken@example.com": existing}}
	svc := newService(fake, &fakeApartments{}, &fakeMailer{}, &fakeMetrics{})

	cases := []struct {
		name string
		in   CreateInput
		want string
	}{
		{"credentials first", CreateInput{Role: rawJSON(`"BOSS"`)}, auth.CredentialsRequiredMessage},
		{"short password", CreateInput{Email: "a@example.com", Password: "short"}, auth.PasswordTooShortMessage},
		{"bad email", CreateInput{Email: "nope", Password: "password123"}, auth.InvalidEmailMessage},
		{"bad role", CreateInput{Email: "a@example.com", Password: "password123", Role: rawJSON(`"BOSS"`)}, InvalidRoleMessage},
		{"role not a string", CreateInput{Email: "a@example.com", Password: "password123", Role: rawJSON(`3`)}, InvalidRoleMessage},
		{"bad status", CreateInput{Email: "a@example.com", Password: "password123", Status: rawJSON(`"MAYBE"`)}, InvalidAccountStatus},
		{"bad name", CreateInput{Email: "a@example.com", Password: "password123", Name: rawJSON(`7`)}, users.InvalidNameMessage},
		{"taken", CreateInput{Email: "Taken@Example.com", Password: "password123"}, auth.EmailTakenMessage},
	}
	for _, tc := range cases {
		result := svc.Create(ctx, tc.in)
		assert.False(t, result.OK, "%s: got %+v, want invalid %q", tc.name, result, tc.want)
		assert.EqualValues(t, "invalid", result.Code, "%s: got %+v, want invalid %q", tc.name, result, tc.want)
		assert.Equal(t, tc.want, result.Message, "%s: got %+v, want invalid %q", tc.name, result, tc.want)
	}
	assert.Equal(t, 0, len(fake.created), "nothing may be created, got %d accounts", len(fake.created))
}
