package usecase_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/auth/usecase"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

func changes(body string) usecase.ProfileChanges {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(body), &fields); err != nil {
		panic(err)
	}
	return usecase.ProfileChanges{Name: fields["name"], CurrentPassword: fields["currentPassword"], NewPassword: fields["newPassword"]}
}

func TestUpdateProfileRefusals(t *testing.T) {
	cases := []struct{ name, body, message string }{
		{"name not a string", `{"name": 5}`, "Invalid name"},
		{"short new password", `{"newPassword": "short"}`, auth.PasswordTooShortMessage},
		{"new password not a string", `{"newPassword": 12345678}`, "Incorrect password"},
		{"no current password", `{"newPassword": "NewPassword1!"}`, "Current password is required to change the password"},
		{"current password not a string", `{"newPassword": "NewPassword1!", "currentPassword": 1}`, "Current password is required to change the password"},
		{"wrong current password", `{"newPassword": "NewPassword1!", "currentPassword": "wrong"}`, "Current password is incorrect"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t, false)
			id := e.addUser(t, "u@example.com", password, "TENANT", "CREDENTIALS", false)
			r := e.UpdateProfile(context.Background(), id, changes(c.body))
			if r.OK || r.Code != sharedusecase.CodeInvalid || r.Message != c.message {
				t.Errorf("result = %+v", r)
			}
			e.assertLogsOmit(t, "wrong", "NewPassword1!")
		})
	}
}

func TestUpdateProfile(t *testing.T) {
	e := newEnv(t, false)
	ctx := context.Background()
	id := e.addUser(t, "u@example.com", password, "TENANT", "CREDENTIALS", false)

	if r := e.UpdateProfile(ctx, "nobody", changes(`{"name": "A"}`)); r.Code != sharedusecase.CodeNotFound {
		t.Errorf("unknown user = %+v", r)
	}
	r := e.UpdateProfile(ctx, id, changes(`{"name": "Anna"}`))
	if !r.OK || r.Data.Name == nil || *r.Data.Name != "Anna" || r.Data.Email != "u@example.com" {
		t.Fatalf("name = %+v", r)
	}
	// Nothing is changed when the new password is empty or missing.
	if r := e.UpdateProfile(ctx, id, changes(`{"newPassword": ""}`)); !r.OK || *r.Data.Name != "Anna" {
		t.Errorf("empty password = %+v", r)
	}
	if r := e.UpdateProfile(ctx, id, changes(`{"name": ""}`)); !r.OK || r.Data.Name != nil {
		t.Errorf("an empty name must be stored as null: %+v", r)
	}
	r = e.UpdateProfile(ctx, id, changes(`{"newPassword": "NewPassword1!", "currentPassword": "`+password+`"}`))
	if !r.OK || r.Data.MustChangePassword {
		t.Fatalf("password = %+v", r)
	}
	if _, ok, _ := e.Login(ctx, usecase.LoginInput{Email: "u@example.com", Password: "NewPassword1!"}); !ok {
		t.Error("the new password does not sign in")
	}
	encoded, _ := json.Marshal(r.Data)
	var body map[string]any
	_ = json.Unmarshal(encoded, &body)
	if _, leaked := body["password"]; leaked {
		t.Error("the answer carries the password")
	}
}

func TestForcedPasswordChange(t *testing.T) {
	e := newEnv(t, false)
	ctx := context.Background()
	id := e.addUser(t, "u@example.com", password, "TENANT", "CREDENTIALS", true)
	google := e.addUser(t, "g@example.com", "", "TENANT", "GOOGLE", false)

	// The flag in the database lets the user skip the current password.
	r := e.UpdateProfile(ctx, id, changes(`{"newPassword": "NewPassword1!"}`))
	if !r.OK || r.Data.MustChangePassword {
		t.Fatalf("forced change = %+v", r)
	}
	// Once cleared, the current password is required again (a stale session
	// token claiming the flag does not matter: only the database is read).
	if r := e.UpdateProfile(ctx, id, changes(`{"newPassword": "Another1!"}`)); r.OK {
		t.Error("a second change skipped the current password")
	}
	if r := e.UpdateProfile(ctx, google, changes(`{"newPassword": "NewPassword1!"}`)); r.Message != "A Google account cannot change its password. Use Google sign-in." {
		t.Errorf("google = %+v", r)
	}
}
