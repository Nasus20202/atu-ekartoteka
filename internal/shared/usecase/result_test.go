package usecase

import "testing"

func TestResults(t *testing.T) {
	if r := Ok(5); !r.OK || r.Data != 5 {
		t.Fatalf("Ok = %+v", r)
	}
	cases := []struct {
		got  Result[int]
		code Code
	}{
		{Invalid[int]("m"), CodeInvalid},
		{NotFound[int]("m"), CodeNotFound},
		{Failed[int]("m"), CodeFailed},
	}
	for _, c := range cases {
		if c.got.OK || c.got.Code != c.code || c.got.Message != "m" {
			t.Errorf("got %+v, want code %q", c.got, c.code)
		}
	}
	if r := Failure[string](NotFound[int]("x")); r.OK || r.Code != CodeNotFound || r.Message != "x" {
		t.Errorf("Failure = %+v", r)
	}
}
