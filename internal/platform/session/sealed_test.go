package session

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type flow struct {
	State    string `json:"state"`
	Verifier string `json:"verifier"`
	Path     string `json:"path,omitempty"`
}

func TestSealAndOpen(t *testing.T) {
	t.Parallel()
	m, now := newManager(t, testSecret, plainURL)
	want := flow{State: "s", Verifier: "v", Path: "/dashboard?hoa=1"}
	token, err := m.Seal("google-sign-in", want, 10*time.Minute)
	require.NoError(t, err)
	var got flow
	err = m.Open("google-sign-in", token, &got)
	require.NoError(t, err, "Open = %+v, %v", got, err)
	require.Equal(t, want, got, "Open = %+v, %v", got, err)
	again, _ := m.Seal("google-sign-in", want, 10*time.Minute)
	assert.NotEqual(t, token, again, "two sealed values are identical")

	other, _ := newManager(t, "another-secret-with-at-least-32-bytes!!", plainURL)
	_, session, _ := signIn(t, m, Identity{UserID: "user-1"})
	flipped := []byte(token)
	flipped[10] ^= 1
	unknown, _ := m.Seal("google-sign-in", map[string]string{"state": "s", "extra": "x"}, time.Minute)
	wrongType, _ := m.Seal("google-sign-in", map[string]int{"state": 5}, time.Minute)
	cases := []struct {
		name    string
		manager *Manager
		purpose string
		token   string
		after   time.Duration
	}{
		{"another purpose", m, "password-reset", token, 0},
		{"purpose differing in case", m, "Google-sign-in", token, 0},
		{"empty purpose", m, "", token, 0},
		{"the session purpose", m, "session", token, 0},
		{"a session token", m, "google-sign-in", session, 0},
		{"a session token under the session purpose", m, "session", session, 0},
		{"another secret", other, "google-sign-in", token, 0},
		{"tampered", m, "google-sign-in", string(flipped), 0},
		{"truncated", m, "google-sign-in", token[:len(token)-2], 0},
		{"empty", m, "google-sign-in", "", 0},
		{"garbage", m, "google-sign-in", "garbage", 0},
		{"at expiry", m, "google-sign-in", token, 10 * time.Minute},
		{"long expired", m, "google-sign-in", token, 24 * time.Hour},
		{"unknown field", m, "google-sign-in", unknown, 0},
		{"field of the wrong type", m, "google-sign-in", wrongType, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			*now = testNow.Add(c.after)
			defer func() { *now = testNow }()
			var out flow
			err := c.manager.Open(c.purpose, c.token, &out)
			assert.True(t, errors.Is(err, ErrInvalidToken), "Open = %+v, %v", out, err)
			assert.Equal(t, (flow{}), out, "Open = %+v, %v", out, err)
		})
	}
	*now = testNow.Add(10*time.Minute - time.Second)
	err = m.Open("google-sign-in", token, &got)
	assert.NoError(t, err, "the last second: %v", err)
}

func TestSealChecksItsArguments(t *testing.T) {
	t.Parallel()
	m, _ := newManager(t, testSecret, plainURL)
	for name, call := range map[string]func() (string, error){
		"no purpose":             func() (string, error) { return m.Seal("", "x", time.Minute) },
		"no lifetime":            func() (string, error) { return m.Seal("p", "x", 0) },
		"negative lifetime":      func() (string, error) { return m.Seal("p", "x", -time.Second) },
		"value that is not JSON": func() (string, error) { return m.Seal("p", make(chan int), time.Minute) },
	} {
		token, err := call()
		assert.NotNil(t, err, "%s: %q, %v", name, token, err)
		assert.Equal(t, "", token, "%s: %q, %v", name, token, err)
	}
	valid, _ := m.Seal("p", "x", time.Minute)
	var text string
	err := m.Open("p", valid, text)
	assert.NotNil(t, err, "a target that is not a pointer: %v", err)
	assert.False(t, errors.Is(err, ErrInvalidToken), "a target that is not a pointer: %v", err)
	err = m.Open("p", valid, &text)
	assert.NoError(t, err, "Open = %q, %v", text, err)
	assert.Equal(t, "x", text, "Open = %q, %v", text, err)
	token, err := m.Seal("empty", struct{}{}, time.Minute)
	require.NoError(t, err)
	err = m.Open("empty", token, &struct{}{})
	assert.NoError(t, err, "a value that carries nothing: %v", err)
}

func TestSealRejectsBadArgumentsAndValues(t *testing.T) {
	t.Parallel()
	manager, err := New(Config{Secret: testSecret, PublicURL: plainURL})
	require.NoError(t, err)
	_, err = manager.Seal("", "x", time.Minute)
	assert.NotNil(t, err, "empty purpose must fail")
	_, err = manager.Seal("purpose", "x", 0)
	assert.NotNil(t, err, "non-positive ttl must fail")
	_, err = manager.Seal("purpose", make(chan int), time.Minute)
	assert.NotNil(t, err, "an unmarshalable value must fail")
}

func TestSignSessionWithBrokenKey(t *testing.T) {
	t.Parallel()
	manager := &Manager{}
	_, err := manager.signSession(Session{UserID: "u1"})
	assert.NotNil(t, err, "signing with an empty key must fail")
	assert.False(t, singleJSONPayload("a.%%%$.c"), "undecodable payload must not read as one JSON document")
	assert.False(t, singleJSONPayload("a.aGVsbG8.c"), "non-object payload must not read as one JSON document") // "hello", not an object
}
