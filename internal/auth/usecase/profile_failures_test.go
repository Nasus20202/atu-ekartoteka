package usecase_test

import (
	"context"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/auth/usecase"
)

func TestUpdateProfileCancelledAndTruthyShapes(t *testing.T) {
	e := newEnv(t, false)
	ctx := context.Background()
	id := e.addUser(t, "u@example.com", password, "TENANT", "CREDENTIALS", false)

	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if r := e.UpdateProfile(cancelled, id, changes(`{"name": "Anna"}`)); r.OK {
		t.Errorf("cancelled update = %+v, want failure", r)
	}
	if r := e.Register(cancelled, usecase.RegisterInput{Email: "x@example.com", Password: password}); r.OK {
		t.Errorf("cancelled register = %+v, want failure", r)
	}

	// jsonTruthy shapes: null/false are ignored; a number is truthy but not
	// a string, so the password change is refused as an invalid password.
	for _, raw := range []string{`{"newPassword": null}`, `{"newPassword": false}`, `{"newPassword": 0}`} {
		if r := e.UpdateProfile(ctx, id, changes(raw)); !r.OK {
			t.Errorf("%s = %+v, want ok (no change)", raw, r)
		}
	}
	if r := e.UpdateProfile(ctx, id, changes(`{"newPassword": 12345678}`)); r.OK {
		t.Errorf("numeric password = %+v, want invalid", r)
	}
}
