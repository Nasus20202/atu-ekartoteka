package apartments

// ApartmentOption is one of a user's own apartments, as needed to choose one
// and name it (findUserApartmentOptions).
type ApartmentOption struct {
	ID       string
	Address  *string
	Building *string
	Number   string
	Owner    *string
	HoaName  string
}

// HoaNameDto names an association.
type HoaNameDto struct {
	_    struct{} `description:"Association id and display name, embedded in apartment rows."`
	Name string   `json:"name" description:"Display name of the record (association, account or meter); never empty in a complete record." example:"Jan Kowalski" required:"true"`
}

// OptionDto is an apartment option as the browser receives it.
type OptionDto struct {
	_                     struct{}   `description:"Apartment option for pickers: id, address label and association id."`
	ID                    string     `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Address               *string    `json:"address" description:"Full postal address of the apartment, for example 'Lipowa 5/1'; never empty for a stored apartment." example:"Lipowa 5/1" required:"true"`
	Building              *string    `json:"building" description:"Building part of the address (street and building number, for example 'Lipowa 5'); never empty." example:"Lipowa 5" required:"true"`
	Number                string     `json:"number" description:"Apartment number part of the address (for example '5/1'); never empty." example:"5/1" required:"true"`
	Owner                 *string    `json:"owner" description:"Owner of the apartment as exported (name or external owner key); empty when unknown." example:"Jan Kowalski" required:"true"`
	HomeownersAssociation HoaNameDto `json:"homeownersAssociation" description:"The homeowners' association of the apartment; see the association schema for its fields." required:"true"`
}

// ToOptionDto maps an apartment option.
func ToOptionDto(option ApartmentOption) OptionDto {
	return OptionDto{
		ID: option.ID, Address: option.Address, Building: option.Building,
		Number: option.Number, Owner: option.Owner,
		HomeownersAssociation: HoaNameDto{Name: option.HoaName},
	}
}

// ToOptionDtos maps apartment options.
func ToOptionDtos(options []ApartmentOption) []OptionDto {
	dtos := make([]OptionDto, len(options))
	for i, option := range options {
		dtos[i] = ToOptionDto(option)
	}
	return dtos
}
