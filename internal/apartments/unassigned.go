package apartments

// UnassignedRow is an unassigned apartment with its association, as the
// unassigned list selects it.
type UnassignedRow struct {
	ID       string
	Number   string
	Building *string
	Owner    *string
	Email    *string
	IsActive bool
	HoaID    string
	HoaName  string
}

// AddressKey is the address of an apartment that already has a user.
type AddressKey struct {
	HoaID    string
	Building *string
	Number   string
}

// UnassignedApartmentDto is one unassigned apartment of the admin list.
type UnassignedApartmentDto struct {
	ID                    string         `json:"id"`
	Number                string         `json:"number"`
	Building              *string        `json:"building"`
	Owner                 *string        `json:"owner"`
	Email                 *string        `json:"email"`
	IsActive              bool           `json:"isActive"`
	HomeownersAssociation HoaNameOnlyDto `json:"homeownersAssociation"`
	HasTwinWithTenant     bool           `json:"hasTwinWithTenant"`
}

// HoaNameOnlyDto names an association by id and name.
type HoaNameOnlyDto struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// UnassignedHoaDto is one association of the unassigned list with its
// unassigned apartments.
type UnassignedHoaDto struct {
	HoaID      string                   `json:"hoaId"`
	HoaName    string                   `json:"hoaName"`
	Apartments []UnassignedApartmentDto `json:"apartments"`
}

// addressKeyOf is the "hoaId__building__number" key of an address; a missing
// building counts as empty.
func addressKeyOf(hoaID string, building *string, number string) string {
	name := ""
	if building != nil {
		name = *building
	}
	return hoaID + "__" + name + "__" + number
}

// BuildUnassignedGroups tags every row whose address an assigned apartment
// already holds, then groups the rows by association in the order given.
func BuildUnassignedGroups(rows []UnassignedRow, assigned []AddressKey) []UnassignedHoaDto {
	occupied := make(map[string]bool, len(assigned))
	for _, key := range assigned {
		occupied[addressKeyOf(key.HoaID, key.Building, key.Number)] = true
	}
	groups := []UnassignedHoaDto{}
	indexByHoa := map[string]int{}
	for _, row := range rows {
		index, seen := indexByHoa[row.HoaID]
		if !seen {
			index = len(groups)
			indexByHoa[row.HoaID] = index
			groups = append(groups, UnassignedHoaDto{
				HoaID: row.HoaID, HoaName: row.HoaName, Apartments: []UnassignedApartmentDto{},
			})
		}
		groups[index].Apartments = append(groups[index].Apartments, UnassignedApartmentDto{
			ID: row.ID, Number: row.Number, Building: row.Building, Owner: row.Owner,
			Email: row.Email, IsActive: row.IsActive,
			HomeownersAssociation: HoaNameOnlyDto{ID: row.HoaID, Name: row.HoaName},
			HasTwinWithTenant:     occupied[addressKeyOf(row.HoaID, row.Building, row.Number)],
		})
	}
	return groups
}
