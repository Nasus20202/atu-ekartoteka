package usecase_test

import (
	"context"
	"errors"
	"testing"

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
	ctx := context.Background()
	e := newEnv(t, false)
	if e.GoogleEnabled() {
		t.Fatal("google must start disabled")
	}
	existing := e.addUser(t, "flow@example.com", password, "TENANT", "CREDENTIALS", false)
	yes := true
	fake := &fakeGoogle{url: "https://accounts.google.com/authorize?x=1", identity: auth.GoogleIdentity{
		Email: "Flow@Example.com", EmailVerified: &yes, Name: strp("Flow User"),
	}}
	e.Google = fake
	if !e.GoogleEnabled() {
		t.Fatal("google must report enabled")
	}

	flow, address, err := e.StartGoogleSignIn(ctx, "/dashboard")
	if err != nil {
		t.Fatal(err)
	}
	if flow.State == "" || flow.Verifier == "" || flow.Nonce == "" || flow.CallbackPath != "/dashboard" {
		t.Errorf("flow = %+v", flow)
	}
	if address != fake.url {
		t.Errorf("address = %q", address)
	}

	if _, ok := e.FinishGoogleSignIn(ctx, flow, "wrong-state", "code-1"); ok {
		t.Error("state mismatch must be refused")
	}
	if _, ok := e.FinishGoogleSignIn(ctx, flow, flow.State, ""); ok {
		t.Error("empty code must be refused")
	}
	identity, ok := e.FinishGoogleSignIn(ctx, flow, flow.State, "code-1")
	if !ok || identity.UserID != existing {
		t.Errorf("finish = %+v %v", identity, ok)
	}
	if fake.verifier != flow.Verifier || fake.nonce != flow.Nonce {
		t.Errorf("exchange got verifier %q nonce %q", fake.verifier, fake.nonce)
	}
}

func TestGoogleFlowErrors(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t, false)
	fake := &fakeGoogle{urlErr: errors.New("discovery down")}
	e.Google = fake

	if _, _, err := e.StartGoogleSignIn(ctx, "/dashboard"); err == nil {
		t.Fatal("start must propagate the client error")
	}

	fake.urlErr = nil
	fake.exchangeErr = errors.New("bad code")
	flow, _, err := e.StartGoogleSignIn(ctx, "/dashboard")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := e.FinishGoogleSignIn(ctx, flow, flow.State, "code-1"); ok {
		t.Error("exchange failure must be refused")
	}
}

func strp(s string) *string { return &s }
