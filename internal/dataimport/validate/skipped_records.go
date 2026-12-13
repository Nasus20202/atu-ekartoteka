package validate

import (
	"strings"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/parse"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/plural"
)

var (
	notificationForms = plural.Forms{One: "powiadomienie", Few: "powiadomienia", Many: "powiadomień"}
	paymentForms      = plural.Forms{One: "wpłatę", Few: "wpłaty", Many: "wpłat"}
)

// RecordRef is the owner and apartment of a file row.
type RecordRef struct {
	OwnerID     string
	ApartmentID string
}

// SkippedRecordSources are the rows of each kind; nil means none.
type SkippedRecordSources struct {
	Charges       []RecordRef
	Notifications []RecordRef
	Payments      []RecordRef
}

type skippedGroup struct {
	RecordRef
	counts [3]int
}

func describeReason(ownerID string) string {
	if parse.IsOwnerID(ownerID) {
		return "brak właściciela w lok.txt i w bazie"
	}
	return "identyfikator nie oznacza właściciela (W), lokal nie jest importowany"
}

// SkippedRecordWarnings gives one warning per owner#apartment whose rows had
// no imported apartment, in the order they first appear.
func SkippedRecordWarnings(apartmentMap map[string]string, sources SkippedRecordSources) []dataimport.ImportWarning {
	kinds := []struct {
		refs  []RecordRef
		forms plural.Forms
	}{
		{sources.Charges, plural.Charge},
		{sources.Notifications, notificationForms},
		{sources.Payments, paymentForms},
	}
	groups := []*skippedGroup{}
	index := map[string]*skippedGroup{}

	for kind, source := range kinds {
		for _, ref := range source.refs {
			key := dataimport.ApartmentKey(ref.OwnerID, ref.ApartmentID)
			if _, imported := apartmentMap[key]; imported {
				continue
			}
			group := index[key]
			if group == nil {
				group = &skippedGroup{RecordRef: ref}
				index[key] = group
				groups = append(groups, group)
			}
			group.counts[kind]++
		}
	}

	warnings := []dataimport.ImportWarning{}
	for _, group := range groups {
		parts := []string{}
		for kind, source := range kinds {
			if group.counts[kind] > 0 {
				parts = append(parts, plural.FormatCount(group.counts[kind], source.forms))
			}
		}
		warnings = append(warnings, dataimport.ImportWarning{
			Kind:                dataimport.WarningSkippedRecords,
			ApartmentExternalID: group.ApartmentID,
			Message:             "Pominięto " + strings.Join(parts, ", ") + " dla " + group.OwnerID + ": " + describeReason(group.OwnerID),
		})
	}
	return warnings
}
