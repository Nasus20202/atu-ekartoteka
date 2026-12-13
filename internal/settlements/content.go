// Package settlements holds the settlement domain model and import rules.
package settlements

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// JSONString is JSON.stringify of a string: only quotes, backslashes and
// control characters are escaped.
func JSONString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 0x20 || r == utf8.RuneError {
				fmt.Fprintf(&b, `\u%04x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

// JSONArray joins already serialised values into a JSON array.
func JSONArray(values ...string) string { return "[" + strings.Join(values, ",") + "]" }

func stringArray(values ...string) string {
	quoted := make([]string, len(values))
	for i, v := range values {
		quoted[i] = JSONString(v)
	}
	return JSONArray(quoted...)
}

// sortedEntries serialises each entry and sorts them: their order carries no
// meaning.
func sortedEntries(entries [][]string) string {
	raw := make([]string, len(entries))
	for i, entry := range entries {
		raw[i] = stringArray(entry...)
	}
	slices.SortStableFunc(raw, strings.Compare)
	out := make([]string, len(raw))
	for i, entry := range raw {
		out[i] = JSONString(entry)
	}
	return JSONArray(out...)
}

func contentHeader(owner, from, to string, total string) string {
	return stringArray(owner, from, to, total)
}

// CanonicalUtilityContent is the stored values of a utility record in a
// comparable form. The issue date and the file name are left out: a reprint
// of the same settlement changes nothing.
func CanonicalUtilityContent(c UtilityContent) string {
	lines := make([][]string, len(c.Lines))
	for i, l := range c.Lines {
		lines[i] = []string{string(l.Kind), l.Description, l.DateFrom, l.DateTo,
			FormatDecimal(l.Quantity), FormatDecimal(l.UnitPrice), FormatDecimal(l.Amount)}
	}
	summaries := make([][]string, len(c.Summaries))
	for i, s := range c.Summaries {
		summaries[i] = []string{s.Code, FormatDecimal(s.Consumption), FormatDecimal(s.AdvanceQuantity),
			FormatDecimal(s.Difference), FormatDecimal(s.Amount)}
	}
	readings := make([][]string, len(c.Readings))
	for i, r := range c.Readings {
		readings[i] = []string{r.Device, r.SerialNumber, r.Label, r.Unit, r.StartDate,
			FormatDecimal(r.StartValue), r.EndDate, FormatDecimal(r.EndValue), FormatDecimal(r.Consumption)}
	}
	return JSONArray(
		contentHeader(c.PrintedOwner, c.PeriodFrom, c.PeriodTo, FormatDecimal(c.TotalAmount)),
		sortedEntries(lines), sortedEntries(summaries), sortedEntries(readings))
}

// CanonicalAnnualContent is the stored values of an annual record in a
// comparable form.
func CanonicalAnnualContent(c AnnualContent) string {
	items := make([][]string, len(c.Items))
	for k, i := range c.Items {
		items[k] = []string{i.Title, i.BasisDescription, i.PeriodFrom, i.PeriodTo,
			FormatDecimal(i.CommunityAmount), FormatDecimal(i.FlatBasis), FormatDecimal(i.CommunityBasis),
			FormatDecimal(i.Coefficient), FormatDecimal(i.Amount)}
	}
	return JSONArray(
		contentHeader(c.PrintedOwner, c.PeriodFrom, c.PeriodTo, FormatDecimal(c.TotalAmount)),
		sortedEntries(items))
}

// UtilityContentOf is the comparable content of a parsed record.
func UtilityContentOf(r *ParsedUtilityRecord) UtilityContent {
	return UtilityContent{r.PrintedOwner, r.PeriodFrom, r.PeriodTo, r.TotalAmount, r.Lines, r.Summaries, r.Readings}
}

// AnnualContentOf is the comparable content of a parsed record.
func AnnualContentOf(r *ParsedAnnualRecord) AnnualContent {
	return AnnualContent{r.PrintedOwner, r.PeriodFrom, r.PeriodTo, r.TotalAmount, r.Items}
}

// CanonicalContent is the comparable content of a parsed record of either
// kind.
func CanonicalContent(r SettlementRecord) string {
	if r.Utility != nil {
		return CanonicalUtilityContent(UtilityContentOf(r.Utility))
	}
	return CanonicalAnnualContent(AnnualContentOf(r.Annual))
}

// RecordKey binds an admin's confirmation to what was previewed: another
// apartment, period or content gives another key.
func RecordKey(m *MatchedRecord) string {
	target := m.ApartmentLabel
	if m.Apartment != nil {
		target = m.Apartment.ID
	}
	sum := sha256.Sum256([]byte(stringArray(string(m.Type), target, CanonicalContent(m.SettlementRecord))))
	return hex.EncodeToString(sum[:])
}

// ReplacedPeriodsOf lists the periods the files cover, for each kind of
// settlement and homeowners association, in the order first seen. Records
// without an apartment name no association.
func ReplacedPeriodsOf(files []PreparedFile) []ReplacedPeriods {
	var scopes []ReplacedPeriods
	for _, file := range files {
		for _, m := range file.Records {
			if m.Apartment == nil {
				continue
			}
			hoa := m.Apartment.HomeownersAssociationID
			at := slices.IndexFunc(scopes, func(s ReplacedPeriods) bool {
				return s.Type == m.Type && s.HomeownersAssociationID == hoa
			})
			if at == -1 {
				scopes = append(scopes, ReplacedPeriods{Type: m.Type, HomeownersAssociationID: hoa, Periods: []StoredPeriod{}})
				at = len(scopes) - 1
			}
			h := m.Header()
			p := StoredPeriod{PeriodFrom: h.PeriodFrom, PeriodTo: h.PeriodTo}
			if !slices.Contains(scopes[at].Periods, p) {
				scopes[at].Periods = append(scopes[at].Periods, p)
			}
		}
	}
	if scopes == nil {
		return []ReplacedPeriods{}
	}
	return scopes
}
