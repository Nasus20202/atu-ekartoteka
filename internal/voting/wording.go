package voting

import (
	"github.com/nasus20202/atu-ekartoteka/internal/shared/plural"
)

var (
	votingForms = plural.Forms{One: "głosowanie", Few: "głosowania", Many: "głosowań"}
	waitsForms  = plural.Forms{One: "czeka", Few: "czekają", Many: "czeka"}
	// After "dla", so in the genitive.
	forApartmentForms = plural.Forms{One: "lokalu", Few: "lokali", Many: "lokali"}
)

// VoteDeclaration is what an owner declares by ticking the box before the votes are cast.
const VoteDeclaration = "Oświadczam, że jestem właścicielem lokali wskazanych powyżej, że oddaję te głosy osobiście i że znam treść głosowania. Przyjmuję do wiadomości, że głosy są jawne dla administratora, a po potwierdzeniu nie można ich zmienić."

// DeclarationRequired is the message shown when the declaration is not ticked.
const DeclarationRequired = "Aby oddać głos, zaznacz oświadczenie o uprawnieniu do głosowania"

// AwaitingVotesSentence is "2 głosowania czekają na Twój głos".
func AwaitingVotesSentence(count int) string {
	return plural.FormatCount(count, votingForms) + " " + plural.Pluralize(count, waitsForms) + " na Twój głos"
}

// SavedVoteSentence is "Zapisaliśmy Twój głos dla 2 lokali.".
func SavedVoteSentence(apartments int) string {
	return "Zapisaliśmy Twój głos dla " + plural.FormatCount(apartments, forApartmentForms) + "."
}
