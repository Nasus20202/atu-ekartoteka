package validate_test

import (
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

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
	got := validate.CheckOverlap([]settlements.StoredPeriod{{PeriodFrom: "2022-09-01", PeriodTo: "2022-12-31"}}, ctx)
	if len(got) != 1 || got[0].Severity != settlements.SeverityError || got[0].Kind != settlements.IssueOverlap || !strings.Contains(got[0].Message, "01.09.2022–31.12.2022") {
		t.Errorf("%v", got)
	}
}

func TestCheckMeterHistory(t *testing.T) {
	readings := record(t, st.UtilityPageOptions{}).Readings
	history := func(s settlements.StoredReading) []settlements.Issue {
		return validate.CheckMeterHistory(readings, []settlements.StoredReading{s}, flat, ctx)
	}
	if got := history(storedReading(nil)); len(got) != 0 {
		t.Errorf("continues: %v", got)
	}
	if got := history(storedReading(func(s *settlements.StoredReading) { s.EndDate, s.EndValue = "2021-09-30", dec.MustParse("99") })); len(got) != 0 {
		t.Errorf("gap: %v", got)
	}
	got := history(storedReading(func(s *settlements.StoredReading) { s.EndValue = dec.MustParse("105.4") }))
	if len(got) != 1 || got[0].Kind != settlements.IssueContinuity || got[0].Severity != settlements.SeverityWarning || !regexp.MustCompile(`105,5.*105,4`).MatchString(got[0].Message) {
		t.Errorf("start: %v", got)
	}
	got = history(storedReading(func(s *settlements.StoredReading) {
		s.StartDate, s.StartValue, s.EndDate = "2022-09-30", dec.MustParse("120"), "2022-12-31"
	}))
	if len(got) != 1 || got[0].Kind != settlements.IssueContinuity {
		t.Errorf("later: %v", got)
	}
	got = history(storedReading(func(s *settlements.StoredReading) { s.ExternalApartmentID = "TST01-2" }))
	if len(got) != 1 || got[0].Kind != settlements.IssueSerial || !strings.Contains(got[0].Message, "TST01-2") {
		t.Errorf("elsewhere: %v", got)
	}
}

func TestCheckOwnerPeriod(t *testing.T) {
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
		if got := validate.CheckOwnerPeriod(owner(ft[0], ft[1]), period, ctx); len(got) != 0 {
			t.Errorf("%v: %v", ft, got)
		}
	}
	for _, ft := range [][2]string{{"2022-06-01", ""}, {"", "2022-08-31"}} {
		got := validate.CheckOwnerPeriod(owner(ft[0], ft[1]), period, ctx)
		if len(got) != 1 || got[0].Kind != settlements.IssueOwnerPeriod || got[0].Severity != settlements.SeverityWarning {
			t.Errorf("%v: %v", ft, got)
		}
	}
	got := validate.CheckOwnerPeriod(owner("2022-06-01", ""), period, ctx)
	if !strings.HasSuffix(got[0].Message, "(od 01.06.2022 do —).") {
		t.Errorf("message: %q", got[0].Message)
	}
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
	got := conflicts(file("a.pdf", matched(t, st.UtilityPageOptions{}, "a1")), file("b.pdf", matched(t, st.UtilityPageOptions{}, "a1")))
	if len(got[0]) != 1 || got[0][0][0] != "duplicate" || !strings.Contains(got[0][0][1], "w pliku „b.pdf”") ||
		len(got[1]) != 1 || !strings.Contains(got[1][0][1], "w pliku „a.pdf”") {
		t.Errorf("duplicate: %v", got)
	}
	got = conflicts(file("a.pdf", matched(t, st.UtilityPageOptions{}, "a1"), matched(t, st.UtilityPageOptions{Owner: "Kowalska Anna D"}, "a1")))
	if len(got[0]) != 2 || got[0][0][0] != "duplicate" || got[0][1][0] != "duplicate" {
		t.Errorf("two names: %v", got)
	}
	got = conflicts(file("a.pdf", matched(t, st.UtilityPageOptions{}, "a1")), file("b.pdf", matched(t, st.UtilityPageOptions{Period: [2]string{"01/09/2022", "31/12/2022"}}, "a1")))
	if len(got[0]) != 1 || got[0][0][0] != "overlap" || !strings.Contains(got[0][0][1], "01.09.2022–31.12.2022") {
		t.Errorf("overlap: %v", got)
	}
	got = conflicts(
		file("a.pdf", matched(t, st.UtilityPageOptions{}, "a1"), matched(t, st.UtilityPageOptions{}, "a2")),
		file("b.pdf", matched(t, st.UtilityPageOptions{Period: [2]string{"01/10/2022", "31/12/2022"}}, "a1")),
		file("c.pdf", matched(t, st.UtilityPageOptions{}, ""), matched(t, st.UtilityPageOptions{Owner: "Nowak Jan"}, "")),
	)
	if !reflect.DeepEqual(got, [][][2]string{{}, {}, {}}) {
		t.Errorf("no conflicts: %v", got)
	}
	input := file("a.pdf", matched(t, st.UtilityPageOptions{}, "a1"), matched(t, st.UtilityPageOptions{}, "a1"))
	validate.AddBatchConflicts([]settlements.PreparedFile{input})
	if len(input.Records[0].Issues) != 0 {
		t.Error("the input was changed")
	}
}

func TestFindMissingConfirmations(t *testing.T) {
	m := matched(t, st.UtilityPageOptions{}, "a1")
	f := settlements.CheckedFile{FileName: "a.pdf", Records: []settlements.CheckedRecord{{
		MatchedRecord: *m, Key: "k1",
		Confirmations: []settlements.ConfirmationReason{settlements.ConfirmOwnerAnnotation, settlements.ConfirmReplace},
	}}}
	got := validate.FindMissingConfirmations(f, []settlements.Confirmation{{Key: "k1", Reason: settlements.ConfirmReplace}, {Key: "k2", Reason: settlements.ConfirmOwnerAnnotation}})
	want := "TST-1, Kowalska Anna, okres 01.05.2022–30.09.2022: wymaga potwierdzenia, że nazwa właściciela z pliku oznacza ten lokal."
	if len(got) != 1 || got[0].Kind != settlements.IssueConfirmation || got[0].Message != want || *got[0].ApartmentExternalID != "TST-1" {
		t.Errorf("%v", got)
	}
}
