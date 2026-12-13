package gateway

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

const testClientID = "client-id"

type fakeIssuer struct {
	server *httptest.Server
	key    *rsa.PrivateKey
	kid    string
	claims map[string]any
	header map[string]any
	jwks   int
	tamper bool
}

func newFakeIssuer(t *testing.T) *fakeIssuer {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048) // nosemgrep: go.lang.security.audit.crypto.use_of_weak_rsa_key.use-of-weak-rsa-key -- throwaway test issuer key
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeIssuer{key: key, kid: "k1"}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{
			"issuer": f.server.URL, "authorization_endpoint": f.server.URL + "/authorize",
			"token_endpoint": f.server.URL + "/token", "jwks_uri": f.server.URL + "/jwks",
		})
	})
	mux.HandleFunc("GET /jwks", func(w http.ResponseWriter, _ *http.Request) {
		f.jwks++
		e := big.NewInt(int64(key.E)).Bytes()
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
			"kty": "RSA", "kid": f.kid, "use": "sig", "alg": "RS256",
			"n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()), "e": base64.RawURLEncoding.EncodeToString(e),
		}}})
	})
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		user, secret, hasBasic := r.BasicAuth()
		if !hasBasic {
			user, secret = r.FormValue("client_id"), r.FormValue("client_secret")
		}
		if user != testClientID || secret != "secret" || r.FormValue("code") != "the-code" || r.FormValue("code_verifier") != "verifier" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		token := f.sign()
		if f.tamper {
			parts := strings.Split(token, ".")
			token = parts[0] + "." + base64.RawURLEncoding.EncodeToString([]byte(`{"email":"evil@example.com"}`)) + "." + parts[2]
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"access_token": "test-access", "token_type": "Bearer", "id_token": token})
	})
	f.server = httptest.NewServer(mux)
	t.Cleanup(f.server.Close)
	f.reset()
	return f
}

func (f *fakeIssuer) reset() {
	now := time.Now().Unix()
	f.header = map[string]any{"alg": "RS256", "kid": "k1"}
	f.claims = map[string]any{
		"iss": f.server.URL, "aud": testClientID, "exp": now + 300, "iat": now,
		"nonce": "nonce", "email": "anna@example.com", "email_verified": true, "name": "Anna",
	}
}

func (f *fakeIssuer) sign() string {
	encode := func(v any) string {
		raw, _ := json.Marshal(v)
		return base64.RawURLEncoding.EncodeToString(raw)
	}
	input := encode(f.header) + "." + encode(f.claims)
	digest := sha256.Sum256([]byte(input))
	signature, _ := rsa.SignPKCS1v15(rand.Reader, f.key, crypto.SHA256, digest[:])
	return input + "." + base64.RawURLEncoding.EncodeToString(signature)
}

func newTestGoogle(f *fakeIssuer) *Google {
	return NewGoogle(GoogleConfig{
		ClientID: testClientID, ClientSecret: "secret", IssuerURL: f.server.URL,
		RedirectURL: "http://localhost:3000/api/auth/callback/google",
	}, nil)
}

func TestGoogleAuthCodeURL(t *testing.T) {
	f := newFakeIssuer(t)
	address, err := newTestGoogle(f).AuthCodeURL(context.Background(), "st", "ch", "no")
	if err != nil {
		t.Fatal(err)
	}
	parsed, _ := url.Parse(address)
	query := parsed.Query()
	if parsed.Path != "/authorize" || query.Get("client_id") != testClientID || query.Get("state") != "st" ||
		query.Get("code_challenge") != "ch" || query.Get("code_challenge_method") != "S256" || query.Get("nonce") != "no" ||
		query.Get("scope") != "openid email profile" || query.Get("redirect_uri") != "http://localhost:3000/api/auth/callback/google" {
		t.Errorf("address = %s", address)
	}
}

func TestGoogleExchange(t *testing.T) {
	f := newFakeIssuer(t)
	g := newTestGoogle(f)
	identity, err := g.Exchange(context.Background(), "the-code", "verifier", "nonce")
	if err != nil {
		t.Fatal(err)
	}
	if identity.Email != "anna@example.com" || identity.Name == nil || *identity.Name != "Anna" || identity.EmailVerified == nil || !*identity.EmailVerified {
		t.Errorf("identity = %+v", identity)
	}
	if _, err := g.Exchange(context.Background(), "other-code", "verifier", "nonce"); err == nil {
		t.Error("a refused exchange was accepted")
	}
}

func TestGoogleRefusesBadTokens(t *testing.T) {
	cases := map[string]func(f *fakeIssuer){
		"another issuer":    func(f *fakeIssuer) { f.claims["iss"] = "https://evil.example" },
		"another audience":  func(f *fakeIssuer) { f.claims["aud"] = "someone-else" },
		"several audiences": func(f *fakeIssuer) { f.claims["aud"] = []string{testClientID, "x"} },
		"expired":           func(f *fakeIssuer) { f.claims["exp"] = time.Now().Add(-time.Hour).Unix() },
		"from the future":   func(f *fakeIssuer) { f.claims["iat"] = time.Now().Add(time.Hour).Unix() },
		"another nonce":     func(f *fakeIssuer) { f.claims["nonce"] = "replayed" },
		"no nonce":          func(f *fakeIssuer) { delete(f.claims, "nonce") },
		"no email":          func(f *fakeIssuer) { delete(f.claims, "email") },
		"alg none":          func(f *fakeIssuer) { f.header["alg"] = "none" },
		"HS256":             func(f *fakeIssuer) { f.header["alg"] = "HS256" },
		"unknown key":       func(f *fakeIssuer) { f.header["kid"] = "k9" },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFakeIssuer(t)
			change(f)
			if _, err := newTestGoogle(f).Exchange(context.Background(), "the-code", "verifier", "nonce"); err == nil {
				t.Error("the token was accepted")
			}
		})
	}

	f := newFakeIssuer(t)
	f.tamper = true
	if _, err := newTestGoogle(f).Exchange(context.Background(), "the-code", "verifier", "nonce"); err == nil {
		t.Error("a tampered payload was accepted")
	}
}

func TestGoogleUnverifiedEmailAndKeyRotation(t *testing.T) {
	f := newFakeIssuer(t)
	g := newTestGoogle(f)
	f.claims["email_verified"] = false
	identity, err := g.Exchange(context.Background(), "the-code", "verifier", "nonce")
	if err != nil || identity.EmailVerified == nil || *identity.EmailVerified {
		t.Fatalf("identity = %+v %v", identity, err)
	}

	// A new key id makes the client read the key set once more.
	f.reset()
	f.kid, f.header["kid"] = "k2", "k2"
	if _, err := g.Exchange(context.Background(), "the-code", "verifier", "nonce"); err != nil || f.jwks != 2 {
		t.Errorf("after rotation: %v, key set read %d times", err, f.jwks)
	}
}
