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
	Name string `json:"name"`
}

// OptionDto is an apartment option as the browser receives it.
type OptionDto struct {
	ID                    string     `json:"id"`
	Address               *string    `json:"address"`
	Building              *string    `json:"building"`
	Number                string     `json:"number"`
	Owner                 *string    `json:"owner"`
	HomeownersAssociation HoaNameDto `json:"homeownersAssociation"`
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
