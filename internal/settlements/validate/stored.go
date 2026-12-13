package validate

import (
	"strings"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

// CheckOverlap reports the other stored periods of the apartment that share
// days with the record.
func CheckOverlap(overlapping []settlements.StoredPeriod, c IssueContext) []settlements.Issue {
	issues := []settlements.Issue{}
	for _, p := range overlapping {
		issues = append(issues, ErrorIssue(c, settlements.IssueOverlap,
			"okres nakłada się na zapisane rozliczenie "+settlements.FormatSpan(p.PeriodFrom, p.PeriodTo)+"."))
	}
	return issues
}

// CheckMeterHistory warns when a meter does not end where it starts next
// time, or is stored for another apartment.
func CheckMeterHistory(readings []settlements.MeterRow, stored []settlements.StoredReading, externalApartmentID string, c IssueContext) []settlements.Issue {
	issues := []settlements.Issue{}
	for _, reading := range readings {
		gap := func(date, here, there string) settlements.Issue {
			return WarningIssue(c, settlements.IssueContinuity,
				"licznik "+reading.SerialNumber+": odczyt z "+settlements.FormatDay(date)+" w pliku "+here+", w zapisanym rozliczeniu "+there+".")
		}
		var elsewhere *settlements.StoredReading
		for i, s := range stored {
			if s.SerialNumber != reading.SerialNumber {
				continue
			}
			if s.EndDate == reading.StartDate && !s.EndValue.Equal(reading.StartValue) {
				issues = append(issues, gap(reading.StartDate, q(reading.StartValue), q(s.EndValue)))
			}
			if s.StartDate == reading.EndDate && !s.StartValue.Equal(reading.EndValue) {
				issues = append(issues, gap(reading.EndDate, q(reading.EndValue), q(s.StartValue)))
			}
			if elsewhere == nil && s.ExternalApartmentID != externalApartmentID {
				elsewhere = &stored[i]
			}
		}
		if elsewhere != nil {
			issues = append(issues, WarningIssue(c, settlements.IssueSerial,
				"licznik "+reading.SerialNumber+" jest zapisany dla lokalu "+elsewhere.ExternalApartmentID+"."))
		}
	}
	return issues
}

// CheckOwnerPeriod warns when the period reaches outside the dates of the
// apartment's owner.
func CheckOwnerPeriod(apartment settlements.ApartmentCandidate, period settlements.StoredPeriod, c IssueContext) []settlements.Issue {
	from, to := "", ""
	if apartment.ValidFrom != nil {
		from = settlements.DateToIso(*apartment.ValidFrom)
	}
	if apartment.ValidTo != nil {
		to = settlements.DateToIso(*apartment.ValidTo)
	}
	outside := (from != "" && strings.Compare(period.PeriodFrom, from) < 0) ||
		(to != "" && strings.Compare(period.PeriodTo, to) > 0)
	if !outside {
		return []settlements.Issue{}
	}
	shown := func(day string) string {
		if day == "" {
			return "—"
		}
		return settlements.FormatDay(day)
	}
	return []settlements.Issue{WarningIssue(c, settlements.IssueOwnerPeriod,
		"okres wykracza poza daty właściciela (od "+shown(from)+" do "+shown(to)+").")}
}
