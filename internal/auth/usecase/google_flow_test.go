package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
)

type fakeGoogle struct {
	url         string
	urlErr      error
	identity    auth.GoogleIdentity
	exchangeErr error
	verifier    string
	nonce       string
}

func (f *fakeGoogle) AuthCodeURL(context.Context, string, string, string) (string, error) {
	return f.url, f.urlErr
}

func (f *fakeGoogle) Exchange(_ context.Context, _, verifier, nonce string) (auth.GoogleIdentity, error) {
	f.verifier = verifier
	f.nonce = nonce
	return f.identity, f.exchangeErr
}

func TestGoogleFlowStartAndFinish(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	e := newEnv(t, false)
	require.False(t, e.GoogleEnabled(), "google must start disabled")
	existing := e.addUser(t, "flow@example.com", password, "TENANT", "CREDENTIALS", false)
	yes := true
	fake := &fakeGoogle{url: "https://accounts.google.com/authorize?x=1", identity: auth.GoogleIdentity{
		Email: "Flow@Example.com", EmailVerified: &yes, Name: strp("Flow User"),
	}}
	e.Google = fake
	require.True(t, e.GoogleEnabled(), "google must report enabled")

	flow, address, err := e.StartGoogleSignIn(ctx, "/dashboard")
	require.NoError(t, err)
	assert.NotEqual(t, "", flow.State, "flow = %+v", flow)
	assert.NotEqual(t, "", flow.Verifier, "flow = %+v", flow)
	assert.NotEqual(t, "", flow.Nonce, "flow = %+v", flow)
	assert.Equal(t, "/dashboard", flow.CallbackPath, "flow = %+v", flow)
	assert.Equal(t, fake.url, address, "address = %q", address)

	_, ok := e.FinishGoogleSignIn(ctx, flow, "wrong-state", "code-1")
	assert.False(t, ok, "state mismatch must be refused")
	_, ok = e.FinishGoogleSignIn(ctx, flow, flow.State, "")
	assert.False(t, ok, "empty code must be refused")
	identity, ok := e.FinishGoogleSignIn(ctx, flow, flow.State, "code-1")
	assert.True(t, ok, "finish = %+v %v", identity, ok)
	assert.Equal(t, existing, identity.UserID, "finish = %+v %v", identity, ok)
	assert.Equal(t, flow.Verifier, fake.verifier, "exchange got verifier %q nonce %q", fake.verifier, fake.nonce)
	assert.Equal(t, flow.Nonce, fake.nonce, "exchange got verifier %q nonce %q", fake.verifier, fake.nonce)
}

func TestGoogleFlowErrors(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	e := newEnv(t, false)
	fake := &fakeGoogle{urlErr: errors.New("discovery down")}
	e.Google = fake

	_, _, err := e.StartGoogleSignIn(ctx, "/dashboard")
	require.NotNil(t, err, "start must propagate the client error")

	fake.urlErr = nil
	fake.exchangeErr = errors.New("bad code")
	flow, _, err := e.StartGoogleSignIn(ctx, "/dashboard")
	require.NoError(t, err)
	_, ok := e.FinishGoogleSignIn(ctx, flow, flow.State, "code-1")
	assert.False(t, ok, "exchange failure must be refused")
}

func strp(s string) *string { return &s }
