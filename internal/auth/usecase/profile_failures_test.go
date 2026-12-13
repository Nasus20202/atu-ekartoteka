package usecase_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/auth/usecase"
)

func TestUpdateProfileCancelledAndTruthyShapes(t *testing.T) {
	t.Parallel()
	e := newEnv(t, false)
	ctx := context.Background()
	id := e.addUser(t, "u@example.com", password, "TENANT", "CREDENTIALS", false)

	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	r := e.UpdateProfile(cancelled, id, changes(`{"name": "Anna"}`))
	assert.False(t, r.OK, "cancelled update = %+v, want failure", r)
	r2 := e.Register(cancelled, usecase.RegisterInput{Email: "x@example.com", Password: password})
	assert.False(t, r2.OK, "cancelled register = %+v, want failure", r2)

	// jsonTruthy shapes: null/false are ignored; a number is truthy but not
	// a string, so the password change is refused as an invalid password.
	for _, raw := range []string{`{"newPassword": null}`, `{"newPassword": false}`, `{"newPassword": 0}`} {
		r := e.UpdateProfile(ctx, id, changes(raw))
		assert.True(t, r.OK, "%s = %+v, want ok (no change)", raw, r)
	}
	r = e.UpdateProfile(ctx, id, changes(`{"newPassword": 12345678}`))
	assert.False(t, r.OK, "numeric password = %+v, want invalid", r)
}
