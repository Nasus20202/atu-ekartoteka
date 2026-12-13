package session

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

type flow struct {
	State    string `json:"state"`
	Verifier string `json:"verifier"`
	Path     string `json:"path,omitempty"`
}

func TestSealAndOpen(t *testing.T) {
	m, now := newManager(t, testSecret, plainURL)
	want := flow{State: "s", Verifier: "v", Path: "/dashboard?hoa=1"}
	token, err := m.Seal("google-sign-in", want, 10*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var got flow
	if err := m.Open("google-sign-in", token, &got); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Open = %+v, %v", got, err)
	}
	again, _ := m.Seal("google-sign-in", want, 10*time.Minute)
	if again == token {
		t.Error("two sealed values are identical")
	}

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
			if err := c.manager.Open(c.purpose, c.token, &out); !errors.Is(err, ErrInvalidToken) || out != (flow{}) {
				t.Errorf("Open = %+v, %v", out, err)
			}
		})
	}
	*now = testNow.Add(10*time.Minute - time.Second)
	if err := m.Open("google-sign-in", token, &got); err != nil {
		t.Errorf("the last second: %v", err)
	}
}

func TestSealChecksItsArguments(t *testing.T) {
	m, _ := newManager(t, testSecret, plainURL)
	for name, call := range map[string]func() (string, error){
		"no purpose":             func() (string, error) { return m.Seal("", "x", time.Minute) },
		"no lifetime":            func() (string, error) { return m.Seal("p", "x", 0) },
		"negative lifetime":      func() (string, error) { return m.Seal("p", "x", -time.Second) },
		"value that is not JSON": func() (string, error) { return m.Seal("p", make(chan int), time.Minute) },
	} {
		if token, err := call(); err == nil || token != "" {
			t.Errorf("%s: %q, %v", name, token, err)
		}
	}
	valid, _ := m.Seal("p", "x", time.Minute)
	var text string
	if err := m.Open("p", valid, text); err == nil || errors.Is(err, ErrInvalidToken) {
		t.Errorf("a target that is not a pointer: %v", err)
	}
	if err := m.Open("p", valid, &text); err != nil || text != "x" {
		t.Errorf("Open = %q, %v", text, err)
	}
	token, err := m.Seal("empty", struct{}{}, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Open("empty", token, &struct{}{}); err != nil {
		t.Errorf("a value that carries nothing: %v", err)
	}
}

func TestSealRejectsBadArgumentsAndValues(t *testing.T) {
	manager, err := New(Config{Secret: testSecret, PublicURL: plainURL})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Seal("", "x", time.Minute); err == nil {
		t.Error("empty purpose must fail")
	}
	if _, err := manager.Seal("purpose", "x", 0); err == nil {
		t.Error("non-positive ttl must fail")
	}
	if _, err := manager.Seal("purpose", make(chan int), time.Minute); err == nil {
		t.Error("an unmarshalable value must fail")
	}
}

func TestSignSessionWithBrokenKey(t *testing.T) {
	manager := &Manager{}
	if _, err := manager.signSession(Session{UserID: "u1"}); err == nil {
		t.Error("signing with an empty key must fail")
	}
	if singleJSONPayload("a.%%%$.c") {
		t.Error("undecodable payload must not read as one JSON document")
	}
	if singleJSONPayload("a.aGVsbG8.c") { // "hello", not an object
		t.Error("non-object payload must not read as one JSON document")
	}
}
