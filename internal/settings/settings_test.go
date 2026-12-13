package settings

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseYearsBack(t *testing.T) {
	t.Parallel()
	for _, value := range []float64{0, 2, MaxTenantHistoryYearsBack} {
		got := ParseYearsBack(value)
		assert.True(t, got.OK, "accepts %v: %+v", value, got)
		assert.Equal(t, int(value), got.Value, "accepts %v: %+v", value, got)
	}
	for _, value := range []any{-1.0, MaxTenantHistoryYearsBack + 1.0, 1.5, "2", nil, 2} {
		got := ParseYearsBack(value)
		assert.False(t, got.OK, "rejects %v: %+v", value, got)
		assert.Equal(t, "", got.Message, "rejects %v: %+v", value, got)
	}
}

func TestParsePrivacyPolicy(t *testing.T) {
	t.Parallel()
	got := ParsePrivacyPolicy("  # Polityka\n\nTekst.\n ")
	assert.True(t, got.OK, "trims: %+v", got)
	assert.Equal(t, "# Polityka\n\nTekst.", *got.Value, "trims: %+v", got)
	for _, empty := range []string{"", "   ", "\n\t", "\u00a0\u00a0"} {
		got := ParsePrivacyPolicy(empty)
		assert.True(t, got.OK, "%q is no policy: %+v", empty, got)
		assert.Nil(t, got.Value, "%q is no policy: %+v", empty, got)
	}
	maximum := strings.Repeat("a", PrivacyPolicyMaxLength)
	got = ParsePrivacyPolicy(maximum)
	assert.True(t, got.OK, "the maximum length is accepted")
	assert.Equal(t, maximum, *got.Value, "the maximum length is accepted")
	got = ParsePrivacyPolicy(maximum + "a")
	assert.False(t, got.OK, "over the limit: %+v", got)
	assert.Equal(t, PolicyTooLongMessage, got.Message, "over the limit: %+v", got)
	// Astral characters count as one rune each.
	got = ParsePrivacyPolicy(strings.Repeat("😀", PrivacyPolicyMaxLength+1))
	assert.False(t, got.OK, "the limit counts runes: %+v", got)
	got = ParsePrivacyPolicy("Administrator: [[nazwa]]")
	assert.False(t, got.OK, "placeholder: %+v", got)
	assert.Equal(t, UnresolvedPlaceholdersMessage, got.Message, "placeholder: %+v", got)
	got = ParsePrivacyPolicy("[link](https://x.pl) [a]")
	assert.True(t, got.OK, "single brackets and links are fine")
	for _, value := range []any{5.0, nil, map[string]any{}, []any{}} {
		got := ParsePrivacyPolicy(value)
		assert.False(t, got.OK, "rejects %v: %+v", value, got)
		assert.Equal(t, "", got.Message, "rejects %v: %+v", value, got)
	}
}

func TestParseUpdate(t *testing.T) {
	t.Parallel()
	got := ParseUpdate(json.RawMessage(`{"tenantHistoryYearsBack":1e400}`))
	assert.False(t, got.OK, "Infinity is not a whole number: %+v", got)
	assert.Equal(t, "", got.Message, "Infinity is not a whole number: %+v", got)
	got = ParseUpdate(json.RawMessage(`{"tenantHistoryYearsBack":1}`))
	assert.True(t, got.OK, "years: %+v", got)
	assert.Equal(t, 1, *got.Values.TenantHistoryYearsBack, "years: %+v", got)
	assert.False(t, got.Values.HasPrivacyPolicy, "years: %+v", got)
	got = ParseUpdate(json.RawMessage(`{"privacyPolicy":" Tekst "}`))
	assert.True(t, got.OK, "policy: %+v", got)
	assert.Equal(t, "Tekst", *got.Values.PrivacyPolicy, "policy: %+v", got)
	got = ParseUpdate(json.RawMessage(`{"privacyPolicy":"   "}`))
	assert.True(t, got.OK, "an empty policy is set to nil: %+v", got)
	assert.True(t, got.Values.HasPrivacyPolicy, "an empty policy is set to nil: %+v", got)
	assert.Nil(t, got.Values.PrivacyPolicy, "an empty policy is set to nil: %+v", got)
	got = ParseUpdate(json.RawMessage(`{"tenantHistoryYearsBack":3,"privacyPolicy":"x"}`))
	assert.True(t, got.OK, "both: %+v", got)
	assert.Equal(t, 3, *got.Values.TenantHistoryYearsBack, "both: %+v", got)
	assert.Equal(t, "x", *got.Values.PrivacyPolicy, "both: %+v", got)
	got = ParseUpdate(json.RawMessage(`{"privacyPolicy":"[[x]]","tenantHistoryYearsBack":1e400}`))
	assert.False(t, got.OK, "an out-of-range number is decoded as Infinity, after the earlier failure: %+v", got)
	assert.Equal(t, UnresolvedPlaceholdersMessage, got.Message, "an out-of-range number is decoded as Infinity, after the earlier failure: %+v", got)
	for _, body := range []string{`{}`, `{"unknown":1}`, `{"toString":1}`, `{"tenantHistoryYearsBack":21}`, `{"privacyPolicy":5}`, `null`, `[]`, `"x"`, ``, `{`, `{} {}`} {
		got := ParseUpdate(json.RawMessage(body))
		assert.False(t, got.OK, "rejects %s: %+v", body, got)
		assert.Equal(t, "", got.Message, "rejects %s: %+v", body, got)
	}
	got = ParseUpdate(json.RawMessage(`{"privacyPolicy":"Nazwa: [[firma]]"}`))
	assert.False(t, got.OK, "message of the failing setting: %+v", got)
	assert.True(t, strings.Contains(got.Message, "[[…]]"), "message of the failing setting: %+v", got)
}
