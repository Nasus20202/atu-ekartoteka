package usecase

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

func rawJSON(value string) json.RawMessage { return json.RawMessage(value) }

func TestCreateDefaultsAndName(t *testing.T) {
	ctx := context.Background()
	fake := &fakeUsers{byEmail: map[string]*users.User{}}
	svc := newService(fake, &fakeApartments{}, &fakeMailer{}, &fakeMetrics{})

	result := svc.Create(ctx, CreateInput{
		AdminID: "admin", Email: " Anna@Example.com ", Password: "password123",
		Name: rawJSON(`""`),
	})
	if !result.OK {
		t.Fatalf("create: %+v", result)
	}
	if got := result.Data; got.Email != "anna@example.com" || got.Name != nil ||
		got.Role != users.RoleTenant || got.Status != users.StatusPending || got.CreatedAt != isotime.Time(testNow) {
		t.Errorf("created = %+v", got)
	}
	account := fake.created[0]
	if !account.MustChangePassword || account.EmailVerified || account.AuthMethod != users.AuthCredentials {
		t.Errorf("account = %+v, want temporary password, unverified, credentials", account)
	}
	if account.PasswordHash == nil || *account.PasswordHash == "password123" {
		t.Errorf("password must be hashed, got %v", account.PasswordHash)
	}

	name := "Jan Kowalski"
	result = svc.Create(ctx, CreateInput{
		AdminID: "admin", Email: "jan@example.com", Password: "password123",
		Name: rawJSON(`"Jan Kowalski"`), Role: rawJSON(`"ADMIN"`), Status: rawJSON(`"APPROVED"`),
	})
	if !result.OK || result.Data.Name == nil || *result.Data.Name != name ||
		result.Data.Role != users.RoleAdmin || result.Data.Status != users.StatusApproved {
		t.Fatalf("create admin: %+v", result)
	}
}

func TestCreateValidationOrder(t *testing.T) {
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
		if result.OK || result.Code != "invalid" || result.Message != tc.want {
			t.Errorf("%s: got %+v, want invalid %q", tc.name, result, tc.want)
		}
	}
	if len(fake.created) != 0 {
		t.Errorf("nothing may be created, got %d accounts", len(fake.created))
	}
}
