package httpx

import (
	"context"
	"net/http"
	"sync"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/requestmemo"
)

type sessionKey struct{}

// sessionState decodes the session at most once per request, when first asked.
type sessionState struct {
	once     sync.Once
	resolve  func() (Identity, bool)
	identity Identity
	ok       bool
}

func (s *sessionState) get() (Identity, bool) {
	s.once.Do(func() { s.identity, s.ok = s.resolve() })
	return s.identity, s.ok
}

// WithSessionResolver attaches the lazily resolved session to the request.
// The router does this for every request; page guards share the result.
func WithSessionResolver(r *http.Request, auth Authenticator) *http.Request {
	if _, exists := r.Context().Value(sessionKey{}).(*sessionState); exists {
		return r
	}
	state := &sessionState{}
	state.resolve = func() (Identity, bool) {
		identity, ok := auth.Authenticate(r)
		return identity, ok && identity.UserID != ""
	}
	ctx := requestmemo.With(context.WithValue(r.Context(), sessionKey{}, state))
	// With a session cookie present, resolve now so log lines from
	// handlers can carry user_id; cookieless requests stay lazy.
	if r.Header.Get("Cookie") != "" {
		if identity, ok := state.get(); ok {
			ctx = logging.WithUserID(ctx, identity.UserID)
		}
	}
	return r.WithContext(ctx)
}

// Session returns the signed-in caller of the request. On User and Admin
// routes it is always present; on Public routes it reports whether the
// caller happens to be signed in.
func Session(ctx context.Context) (Identity, bool) {
	state, exists := ctx.Value(sessionKey{}).(*sessionState)
	if !exists {
		return Identity{}, false
	}
	return state.get()
}

// WithIdentity returns a context that carries a signed-in caller, for tests
// of handlers and use cases.
func WithIdentity(ctx context.Context, identity Identity) context.Context {
	state := &sessionState{resolve: func() (Identity, bool) { return identity, true }}
	return context.WithValue(ctx, sessionKey{}, state)
}
