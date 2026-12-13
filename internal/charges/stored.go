package charges

// StoredCharge is a stored charge with the legacy keys of its apartment.
type StoredCharge struct {
	Charge
	ExternalOwnerID     string
	ExternalApartmentID string
}
