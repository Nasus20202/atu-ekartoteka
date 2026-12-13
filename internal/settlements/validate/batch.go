package validate

import (
	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

// identity tells records of one apartment record apart; unmatched ones are
// told apart by their label and owner.
func identity(m *settlements.MatchedRecord) string {
	if m.Apartment != nil {
		return settlements.JSONArray(settlements.JSONString(string(m.Type)), settlements.JSONString(m.Apartment.ID))
	}
	return settlements.JSONArray(settlements.JSONString(string(m.Type)), settlements.JSONArray(
		settlements.JSONString(m.ApartmentLabel), settlements.JSONString(settlements.ComparableText(m.Header().PrintedOwner))))
}

func externalID(m *settlements.MatchedRecord) *string {
	if m.Apartment == nil {
		return nil
	}
	return settlements.StringPtr(m.Apartment.ExternalApartmentID)
}

// AddBatchConflicts reports what the selected files must not contain: one
// settlement twice, or two settlements of an apartment whose periods share
// days. It returns new files and records; the input is not changed.
func AddBatchConflicts(files []settlements.PreparedFile) []settlements.PreparedFile {
	type entry struct {
		fileName string
		matched  *settlements.MatchedRecord
		id       string
	}
	var entries []entry
	for _, f := range files {
		for _, m := range f.Records {
			entries = append(entries, entry{f.FileName, m, identity(m)})
		}
	}

	out := make([]settlements.PreparedFile, len(files))
	for i, f := range files {
		out[i] = f
		out[i].Records = make([]*settlements.MatchedRecord, len(f.Records))
		for k, m := range f.Records {
			h := m.Header()
			c := IssueContext{FileName: f.FileName, ApartmentExternalID: externalID(m), Subject: RecordSubject(m.ApartmentLabel, h)}
			id := identity(m)
			issues := append([]settlements.Issue{}, m.Issues...)
			for _, other := range entries {
				o := other.matched.Header()
				if other.matched == m || other.id != id || o.PeriodFrom > h.PeriodTo || o.PeriodTo < h.PeriodFrom {
					continue
				}
				if o.PeriodFrom == h.PeriodFrom && o.PeriodTo == h.PeriodTo {
					issues = append(issues, ErrorIssue(c, settlements.IssueDuplicate,
						"to samo rozliczenie jest w pliku „"+other.fileName+"”."))
				} else {
					issues = append(issues, ErrorIssue(c, settlements.IssueOverlap,
						"okres nakłada się na rozliczenie "+settlements.FormatSpan(o.PeriodFrom, o.PeriodTo)+" z pliku „"+other.fileName+"”."))
				}
			}
			copied := *m
			copied.Issues = issues
			out[i].Records[k] = &copied
		}
	}
	return out
}

var confirmationMessages = map[settlements.ConfirmationReason]string{
	settlements.ConfirmOwnerAnnotation: "wymaga potwierdzenia, że nazwa właściciela z pliku oznacza ten lokal.",
	settlements.ConfirmReplace:         "wymaga potwierdzenia zastąpienia zapisanego rozliczenia.",
}

// FindMissingConfirmations reports every confirmation a record needs and the
// admin did not give.
func FindMissingConfirmations(file settlements.CheckedFile, given []settlements.Confirmation) []settlements.Issue {
	issues := []settlements.Issue{}
	for i := range file.Records {
		r := &file.Records[i]
		for _, reason := range r.Confirmations {
			confirmed := false
			for _, g := range given {
				confirmed = confirmed || (g.Key == r.Key && g.Reason == reason)
			}
			if confirmed {
				continue
			}
			issues = append(issues, ErrorIssue(IssueContext{
				FileName:            file.FileName,
				ApartmentExternalID: externalID(&r.MatchedRecord),
				Subject:             RecordSubject(r.ApartmentLabel, r.Header()),
			}, settlements.IssueConfirmation, confirmationMessages[reason]))
		}
	}
	return issues
}
