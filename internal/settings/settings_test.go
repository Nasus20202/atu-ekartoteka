package settings

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestParseYearsBack(t *testing.T) {
	for _, value := range []float64{0, 2, MaxTenantHistoryYearsBack} {
		if got := ParseYearsBack(value); !got.OK || got.Value != int(value) {
			t.Errorf("accepts %v: %+v", value, got)
		}
	}
	for _, value := range []any{-1.0, MaxTenantHistoryYearsBack + 1.0, 1.5, "2", nil, 2} {
		if got := ParseYearsBack(value); got.OK || got.Message != "" {
			t.Errorf("rejects %v: %+v", value, got)
		}
	}
}

func TestParsePrivacyPolicy(t *testing.T) {
	if got := ParsePrivacyPolicy("  # Polityka\n\nTekst.\n "); !got.OK || *got.Value != "# Polityka\n\nTekst." {
		t.Errorf("trims: %+v", got)
	}
	for _, empty := range []string{"", "   ", "\n\t", "\u00a0\u00a0"} {
		if got := ParsePrivacyPolicy(empty); !got.OK || got.Value != nil {
			t.Errorf("%q is no policy: %+v", empty, got)
		}
	}
	maximum := strings.Repeat("a", PrivacyPolicyMaxLength)
	if got := ParsePrivacyPolicy(maximum); !got.OK || *got.Value != maximum {
		t.Error("the maximum length is accepted")
	}
	if got := ParsePrivacyPolicy(maximum + "a"); got.OK || got.Message != PolicyTooLongMessage {
		t.Errorf("over the limit: %+v", got)
	}
	// Astral characters count as one rune each.
	if got := ParsePrivacyPolicy(strings.Repeat("😀", PrivacyPolicyMaxLength+1)); got.OK {
		t.Errorf("the limit counts runes: %+v", got)
	}
	if got := ParsePrivacyPolicy("Administrator: [[nazwa]]"); got.OK || got.Message != UnresolvedPlaceholdersMessage {
		t.Errorf("placeholder: %+v", got)
	}
	if got := ParsePrivacyPolicy("[link](https://x.pl) [a]"); !got.OK {
		t.Error("single brackets and links are fine")
	}
	for _, value := range []any{5.0, nil, map[string]any{}, []any{}} {
		if got := ParsePrivacyPolicy(value); got.OK || got.Message != "" {
			t.Errorf("rejects %v: %+v", value, got)
		}
	}
}

func TestParseUpdate(t *testing.T) {
	if got := ParseUpdate(json.RawMessage(`{"tenantHistoryYearsBack":1e400}`)); got.OK || got.Message != "" {
		t.Errorf("Infinity is not a whole number: %+v", got)
	}
	if got := ParseUpdate(json.RawMessage(`{"tenantHistoryYearsBack":1}`)); !got.OK || *got.Values.TenantHistoryYearsBack != 1 || got.Values.HasPrivacyPolicy {
		t.Errorf("years: %+v", got)
	}
	if got := ParseUpdate(json.RawMessage(`{"privacyPolicy":" Tekst "}`)); !got.OK || *got.Values.PrivacyPolicy != "Tekst" {
		t.Errorf("policy: %+v", got)
	}
	if got := ParseUpdate(json.RawMessage(`{"privacyPolicy":"   "}`)); !got.OK || !got.Values.HasPrivacyPolicy || got.Values.PrivacyPolicy != nil {
		t.Errorf("an empty policy is set to nil: %+v", got)
	}
	if got := ParseUpdate(json.RawMessage(`{"tenantHistoryYearsBack":3,"privacyPolicy":"x"}`)); !got.OK || *got.Values.TenantHistoryYearsBack != 3 || *got.Values.PrivacyPolicy != "x" {
		t.Errorf("both: %+v", got)
	}
	if got := ParseUpdate(json.RawMessage(`{"privacyPolicy":"[[x]]","tenantHistoryYearsBack":1e400}`)); got.OK || got.Message != UnresolvedPlaceholdersMessage {
		t.Errorf("an out-of-range number is decoded as Infinity, after the earlier failure: %+v", got)
	}
	for _, body := range []string{`{}`, `{"unknown":1}`, `{"toString":1}`, `{"tenantHistoryYearsBack":21}`, `{"privacyPolicy":5}`, `null`, `[]`, `"x"`, ``, `{`, `{} {}`} {
		if got := ParseUpdate(json.RawMessage(body)); got.OK || got.Message != "" {
			t.Errorf("rejects %s: %+v", body, got)
		}
	}
	if got := ParseUpdate(json.RawMessage(`{"privacyPolicy":"Nazwa: [[firma]]"}`)); got.OK || !strings.Contains(got.Message, "[[…]]") {
		t.Errorf("message of the failing setting: %+v", got)
	}
}
