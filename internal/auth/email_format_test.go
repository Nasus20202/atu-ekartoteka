package auth_test

import (
	"strings"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
)

func TestIsValidEmail(t *testing.T) {
	local64 := strings.Repeat("a", 64)
	local65 := strings.Repeat("a", 65)
	label63 := strings.Repeat("b", 63)
	accepted := []string{
		"jan@example.com", "jan.kowalski@example.com", "jan+tag@example.com", "a@b.pl", "a@b.co",
		"user@sub.example.co.uk", "user@example.museum", "user@example.technology", "o'neil@example.com",
		"a_b-c@example.com", "!#$%&'*+/=?^_`{|}~-@example.com", "1@2.pl", "jan@a-b.pl", "jan@xn--zlc-6na.pl",
		"żółć@gęślą.pl", "łódź@example.com", "jan@żółć.pl", "ĄĆĘŁŃÓŚŹŻ@ąćęłńóśźż.pl", "jan@example.xn--p1ai", "a@b.c1",
		"jan@b.中国", "用户@例子.广告", "e\u0301@x.pl",
		local64 + "@example.com", "a@" + label63 + ".pl",
	}
	rejected := []string{
		"", "a", "a@b", "a@b.c", "a@b.123", "a@b.c..d", "a@.b.pl", "a@b.pl.", "a@b..pl", "a..b@c.pl", ".a@b.pl", "a.@b.pl",
		"a@-b.pl", "a@b-.pl", "a@b.-pl", "a@b.pl-", "a b@c.pl", "\"a b\"@c.pl", "\"ab\"@c.pl", "a@b@c.pl", "@b.pl", "a@", "@",
		"user@[1.2.3.4]", "user@1.2.3.4", "user@[IPv6:::1]", "user@1.2.3.4.5", "a\u00a0b@c.pl", "a@b.pl\n", "a\tb@c.pl",
		"a\u200bb@c.pl", "a\u0000@b.pl", "a\u202e@b.pl", "a\ufeff@b.pl", "a@b\u3000.pl", "a@b_c.pl", "a@b c.pl", "a@b.p l",
		"a(b)@c.pl", "a,b@c.pl", "a;b@c.pl", "a<b>@c.pl", "a[b]@c.pl", "a\\b@c.pl", "a:b@c.pl", "a\"b@c.pl", "a@b.pl>", "a@b/c.pl",
		"a@b.😀", "😀@b.pl", "a@b.p!", "a@b!.pl",
		local65 + "@example.com", "a@" + label63 + "x.pl",
		"a@" + strings.Repeat("b", 64) + ".pl",
	}
	for _, v := range accepted {
		if !auth.IsValidEmail(v) {
			t.Errorf("IsValidEmail(%q) = false, want true", v)
		}
	}
	for _, v := range rejected {
		if auth.IsValidEmail(v) {
			t.Errorf("IsValidEmail(%q) = true, want false", v)
		}
	}
}

func TestIsValidEmailLengthLimits(t *testing.T) {
	rest := "@" + strings.Repeat("b", 63) + "." + strings.Repeat("b", 63) + "." + strings.Repeat("c", 60) // 187 bytes
	for _, c := range []struct {
		local int
		want  bool
	}{{64, true}, {65, false}} {
		if got := auth.IsValidEmail(strings.Repeat("a", c.local) + rest); got != c.want {
			t.Errorf("local part of %d bytes: got %v", c.local, got)
		}
	}
	// 64 + 190 = 254 total is the limit; 255 is over.
	domain := func(n int) string {
		return strings.Repeat("b", 63) + "." + strings.Repeat("b", 63) + "." + strings.Repeat("c", n)
	}
	at254 := strings.Repeat("a", 64) + "@" + domain(254-64-1-63-1-63-1)
	if len(at254) != 254 || !auth.IsValidEmail(at254) {
		t.Errorf("254 bytes: len %d valid %v", len(at254), auth.IsValidEmail(at254))
	}
	at255 := at254 + "c"
	if len(at255) != 255 || auth.IsValidEmail(at255) {
		t.Errorf("255 bytes: len %d valid %v", len(at255), auth.IsValidEmail(at255))
	}
}

func TestValidateCredentialsEmailFormat(t *testing.T) {
	for _, email := range []string{"a@b.c..d", "a@.b.pl", "a..b@c.pl", ".a@b.pl", "a@b", "a@-b.pl", "a@b.c", "a@b.123", "a b@c.pl", `"a b"@c.pl`} {
		if got := auth.ValidateCredentials(email, "Secret123"); got != auth.InvalidEmailMessage {
			t.Errorf("%q: got %q", email, got)
		}
	}
	if got := auth.ValidateCredentials(auth.NormalizeEmail("Jan.Żółć+Tag@Example.PL"), "Secret123"); got != "" {
		t.Errorf("normalised uppercase address rejected: %q", got)
	}
}
