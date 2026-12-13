package validate_test

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	st "github.com/nasus20202/atu-ekartoteka/internal/settlements/settlementtest"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/validate"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/dec"
)

const flat = "TST01-1"

func storedReading(change func(*settlements.StoredReading)) settlements.StoredReading {
	s := settlements.StoredReading{
		SerialNumber: "7000001", ExternalApartmentID: flat,
		StartDate: "2021-12-31", StartValue: dec.MustParse("90"),
		EndDate: "2022-04-30", EndValue: dec.MustParse("105.5"),
	}
	if change != nil {
		change(&s)
	}
	return s
}

func TestCheckOverlap(t *testing.T) {
	t.Parallel()
	got := validate.CheckOverlap([]settlements.StoredPeriod{{PeriodFrom: "2022-09-01", PeriodTo: "2022-12-31"}}, ctx)
	assert.Equal(t, 1, len(got), "%v", got)
	assert.Equal(t, settlements.SeverityError, got[0].Severity, "%v", got)
	assert.Equal(t, settlements.IssueOverlap, got[0].Kind, "%v", got)
	assert.True(t, strings.Contains(got[0].Message, "01.09.2022–31.12.2022"), "%v", got)
}

func TestCheckMeterHistory(t *testing.T) {
	t.Parallel()
	readings := record(t, st.UtilityPageOptions{}).Readings
	history := func(s settlements.StoredReading) []settlements.Issue {
		return validate.CheckMeterHistory(readings, []settlements.StoredReading{s}, flat, ctx)
	}
	got := history(storedReading(nil))
	assert.Equal(t, 0, len(got), "continues: %v", got)
	got = history(storedReading(func(s *settlements.StoredReading) { s.EndDate, s.EndValue = "2021-09-30", dec.MustParse("99") }))
	assert.Equal(t, 0, len(got), "gap: %v", got)
	got = history(storedReading(func(s *settlements.StoredReading) { s.EndValue = dec.MustParse("105.4") }))
	assert.Equal(t, 1, len(got), "start: %v", got)
	assert.Equal(t, settlements.IssueContinuity, got[0].Kind, "start: %v", got)
	assert.Equal(t, settlements.SeverityWarning, got[0].Severity, "start: %v", got)
	assert.True(t, regexp.MustCompile(`105,5.*105,4`).MatchString(got[0].Message), "start: %v", got)
	got = history(storedReading(func(s *settlements.StoredReading) {
		s.StartDate, s.StartValue, s.EndDate = "2022-09-30", dec.MustParse("120"), "2022-12-31"
	}))
	assert.Equal(t, 1, len(got), "later: %v", got)
	assert.Equal(t, settlements.IssueContinuity, got[0].Kind, "later: %v", got)
	got = history(storedReading(func(s *settlements.StoredReading) { s.ExternalApartmentID = "TST01-2" }))
	assert.Equal(t, 1, len(got), "elsewhere: %v", got)
	assert.Equal(t, settlements.IssueSerial, got[0].Kind, "elsewhere: %v", got)
	assert.True(t, strings.Contains(got[0].Message, "TST01-2"), "elsewhere: %v", got)
}

func TestCheckOwnerPeriod(t *testing.T) {
	t.Parallel()
	period := settlements.StoredPeriod{PeriodFrom: "2022-05-01", PeriodTo: "2022-09-30"}
	owner := func(from, to string) settlements.ApartmentCandidate {
		var a settlements.ApartmentCandidate
		if from != "" {
			d, _ := time.Parse(time.DateOnly, from)
			a.ValidFrom = &d
		}
		if to != "" {
			d, _ := time.Parse(time.DateOnly, to)
			a.ValidTo = &d
		}
		return a
	}
	for _, ft := range [][2]string{{"", ""}, {"2022-05-01", "2022-09-30"}, {"2020-01-01", ""}} {
		got := validate.CheckOwnerPeriod(owner(ft[0], ft[1]), period, ctx)
		assert.Equal(t, 0, len(got), "%v: %v", ft, got)
	}
	for _, ft := range [][2]string{{"2022-06-01", ""}, {"", "2022-08-31"}} {
		got := validate.CheckOwnerPeriod(owner(ft[0], ft[1]), period, ctx)
		assert.Equal(t, 1, len(got), "%v: %v", ft, got)
		assert.Equal(t, settlements.IssueOwnerPeriod, got[0].Kind, "%v: %v", ft, got)
		assert.Equal(t, settlements.SeverityWarning, got[0].Severity, "%v: %v", ft, got)
	}
	got := validate.CheckOwnerPeriod(owner("2022-06-01", ""), period, ctx)
	assert.True(t, strings.HasSuffix(got[0].Message, "(od 01.06.2022 do —)."), "message: %q", got[0].Message)
}

func matched(t *testing.T, o st.UtilityPageOptions, apartmentID string) *settlements.MatchedRecord {
	r := record(t, o)
	m := &settlements.MatchedRecord{
		SettlementRecord: settlements.SettlementRecord{Type: settlements.DocumentUtility, Utility: r},
		ApartmentLabel:   "TST-1",
	}
	if apartmentID != "" {
		m.Apartment = &settlements.ApartmentCandidate{ID: apartmentID, ExternalApartmentID: "TST-1"}
	}
	return m
}

func file(name string, records ...*settlements.MatchedRecord) settlements.PreparedFile {
	utility := settlements.DocumentUtility
	return settlements.PreparedFile{FileName: name, DocumentType: &utility, Records: records}
}

func conflicts(files ...settlements.PreparedFile) [][][2]string {
	out := [][][2]string{}
	for _, f := range validate.AddBatchConflicts(files) {
		list := [][2]string{}
		for _, r := range f.Records {
			for _, i := range r.Issues {
				list = append(list, [2]string{string(i.Kind), i.Message})
			}
		}
		out = append(out, list)
	}
	return out
}

func TestAddBatchConflicts(t *testing.T) {
	t.Parallel()
	got := conflicts(file("a.pdf", matched(t, st.UtilityPageOptions{}, "a1")), file("b.pdf", matched(t, st.UtilityPageOptions{}, "a1")))
	assert.Equal(t, 1, len(got[0]), "duplicate: %v", got)
	assert.Equal(t, "duplicate", got[0][0][0], "duplicate: %v", got)
	assert.True(t, strings.Contains(got[0][0][1], "w pliku „b.pdf”"), "duplicate: %v", got)
	assert.Equal(t, 1, len(got[1]), "duplicate: %v", got)
	assert.True(t, strings.Contains(got[1][0][1], "w pliku „a.pdf”"), "duplicate: %v", got)
	got = conflicts(file("a.pdf", matched(t, st.UtilityPageOptions{}, "a1"), matched(t, st.UtilityPageOptions{Owner: "Kowalska Anna D"}, "a1")))
	assert.Equal(t, 2, len(got[0]), "two names: %v", got)
	assert.Equal(t, "duplicate", got[0][0][0], "two names: %v", got)
	assert.Equal(t, "duplicate", got[0][1][0], "two names: %v", got)
	got = conflicts(file("a.pdf", matched(t, st.UtilityPageOptions{}, "a1")), file("b.pdf", matched(t, st.UtilityPageOptions{Period: [2]string{"01/09/2022", "31/12/2022"}}, "a1")))
	assert.Equal(t, 1, len(got[0]), "overlap: %v", got)
	assert.Equal(t, "overlap", got[0][0][0], "overlap: %v", got)
	assert.True(t, strings.Contains(got[0][0][1], "01.09.2022–31.12.2022"), "overlap: %v", got)
	got = conflicts(
		file("a.pdf", matched(t, st.UtilityPageOptions{}, "a1"), matched(t, st.UtilityPageOptions{}, "a2")),
		file("b.pdf", matched(t, st.UtilityPageOptions{Period: [2]string{"01/10/2022", "31/12/2022"}}, "a1")),
		file("c.pdf", matched(t, st.UtilityPageOptions{}, ""), matched(t, st.UtilityPageOptions{Owner: "Nowak Jan"}, "")),
	)
	assert.Equal(t, [][][2]string{{}, {}, {}}, got, "no conflicts: %v", got)
	input := file("a.pdf", matched(t, st.UtilityPageOptions{}, "a1"), matched(t, st.UtilityPageOptions{}, "a1"))
	validate.AddBatchConflicts([]settlements.PreparedFile{input})
	assert.Equal(t, 0, len(input.Records[0].Issues), "the input was changed")
}

func TestFindMissingConfirmations(t *testing.T) {
	t.Parallel()
	m := matched(t, st.UtilityPageOptions{}, "a1")
	f := settlements.CheckedFile{FileName: "a.pdf", Records: []settlements.CheckedRecord{{
		MatchedRecord: *m, Key: "k1",
		Confirmations: []settlements.ConfirmationReason{settlements.ConfirmOwnerAnnotation, settlements.ConfirmReplace},
	}}}
	got := validate.FindMissingConfirmations(f, []settlements.Confirmation{{Key: "k1", Reason: settlements.ConfirmReplace}, {Key: "k2", Reason: settlements.ConfirmOwnerAnnotation}})
	want := "TST-1, Kowalska Anna, okres 01.05.2022–30.09.2022: wymaga potwierdzenia, że nazwa właściciela z pliku oznacza ten lokal."
	assert.Equal(t, 1, len(got), "%v", got)
	assert.Equal(t, settlements.IssueConfirmation, got[0].Kind, "%v", got)
	assert.Equal(t, want, got[0].Message, "%v", got)
	assert.Equal(t, "TST-1", *got[0].ApartmentExternalID, "%v", got)
}
