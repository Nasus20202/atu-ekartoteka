package usecase_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	t.Parallel()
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
			assert.False(t, r.OK, "result = %+v", r)
			assert.Equal(t, sharedusecase.CodeInvalid, r.Code, "result = %+v", r)
			assert.Equal(t, c.message, r.Message, "result = %+v", r)
			e.assertLogsOmit(t, "wrong", "NewPassword1!")
		})
	}
}

func TestUpdateProfile(t *testing.T) {
	t.Parallel()
	e := newEnv(t, false)
	ctx := context.Background()
	id := e.addUser(t, "u@example.com", password, "TENANT", "CREDENTIALS", false)

	r := e.UpdateProfile(ctx, "nobody", changes(`{"name": "A"}`))
	assert.Equal(t, sharedusecase.CodeNotFound, r.Code, "unknown user = %+v", r)
	r = e.UpdateProfile(ctx, id, changes(`{"name": "Anna"}`))
	require.True(t, r.OK, "name = %+v", r)
	require.NotNil(t, r.Data.Name, "name = %+v", r)
	require.Equal(t, "Anna", *r.Data.Name, "name = %+v", r)
	require.Equal(t, "u@example.com", r.Data.Email, "name = %+v", r)
	// Nothing is changed when the new password is empty or missing.
	r = e.UpdateProfile(ctx, id, changes(`{"newPassword": ""}`))
	assert.True(t, r.OK, "empty password = %+v", r)
	assert.Equal(t, "Anna", *r.Data.Name, "empty password = %+v", r)
	r = e.UpdateProfile(ctx, id, changes(`{"name": ""}`))
	assert.True(t, r.OK, "an empty name must be stored as null: %+v", r)
	assert.Nil(t, r.Data.Name, "an empty name must be stored as null: %+v", r)
	r = e.UpdateProfile(ctx, id, changes(`{"newPassword": "NewPassword1!", "currentPassword": "`+password+`"}`))
	require.True(t, r.OK, "password = %+v", r)
	require.False(t, r.Data.MustChangePassword, "password = %+v", r)
	_, result, _ := e.Login(ctx, usecase.LoginInput{Email: "u@example.com", Password: "NewPassword1!"})
	assert.Equal(t, usecase.LoginSuccess, result, "the new password does not sign in")
	encoded, _ := json.Marshal(r.Data)
	var body map[string]any
	_ = json.Unmarshal(encoded, &body)
	_, leaked := body["password"]
	assert.False(t, leaked, "the answer carries the password")
}

func TestForcedPasswordChange(t *testing.T) {
	t.Parallel()
	e := newEnv(t, false)
	ctx := context.Background()
	id := e.addUser(t, "u@example.com", password, "TENANT", "CREDENTIALS", true)
	google := e.addUser(t, "g@example.com", "", "TENANT", "GOOGLE", false)

	// The flag in the database lets the user skip the current password.
	r := e.UpdateProfile(ctx, id, changes(`{"newPassword": "NewPassword1!"}`))
	require.True(t, r.OK, "forced change = %+v", r)
	require.False(t, r.Data.MustChangePassword, "forced change = %+v", r)
	// Once cleared, the current password is required again (a stale session
	// token claiming the flag does not matter: only the database is read).
	r = e.UpdateProfile(ctx, id, changes(`{"newPassword": "Another1!"}`))
	assert.False(t, r.OK, "a second change skipped the current password")
	r = e.UpdateProfile(ctx, google, changes(`{"newPassword": "NewPassword1!"}`))
	assert.Equal(t, "A Google account cannot change its password. Use Google sign-in.", r.Message, "google = %+v", r)
}
