package apartments

// Occupant is what the assignment rules need to know about an apartment.
type Occupant struct {
	UserID *string
}

// IsAssignableTo reports whether the admin's assignment list offers the apartment for the user:
// free apartments plus those already held by the user being edited.
func IsAssignableTo(apartment Occupant, userID string) bool {
	return apartment.UserID == nil || *apartment.UserID == userID
}

// Availability counts the apartments of a list that exist and those held by someone other than the user.
type Availability struct {
	Found            int
	OccupiedByOthers int
}

// UnassignedApartment is an unassigned apartment with an email on file, as
// the bulk account flows group them by that email.
type UnassignedApartment struct {
	ID    string
	Email *string
	Owner *string
}

// CountAvailability is countApartmentAvailability over already loaded apartments:
// every listed apartment is found, and it is occupied by others when held by another user.
func CountAvailability(apartments []Occupant, userID string) Availability {
	availability := Availability{Found: len(apartments)}
	for _, apartment := range apartments {
		if apartment.UserID != nil && *apartment.UserID != userID {
			availability.OccupiedByOthers++
		}
	}
	return availability
}
