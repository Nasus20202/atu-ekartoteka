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
	_                     struct{}       `description:"Apartment without an assignee, with its association and address parts."`
	ID                    string         `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Number                string         `json:"number" description:"Apartment number part of the address (for example '5/1'); never empty." example:"5/1" required:"true"`
	Building              *string        `json:"building" description:"Building part of the address (street and building number, for example 'Lipowa 5'); never empty." example:"Lipowa 5" required:"true"`
	Owner                 *string        `json:"owner" description:"Owner of the apartment as exported (name or external owner key); empty when unknown." example:"Jan Kowalski" required:"true"`
	Email                 *string        `json:"email" description:"E-mail address of the account, normalised to lower case; the identity of the account." example:"jan.kowalski@example.pl" required:"true"`
	IsActive              bool           `json:"isActive" description:"True when the apartment is active and visible to its tenant; inactive apartments are hidden from tenants." example:"true" required:"true"`
	HomeownersAssociation HoaNameOnlyDto `json:"homeownersAssociation" description:"The homeowners' association of the apartment; see the association schema for its fields." required:"true"`
	HasTwinWithTenant     bool           `json:"hasTwinWithTenant" description:"True when an unassigned apartment shares its address with an apartment that already has a tenant account." example:"true" required:"true"`
}

// HoaNameOnlyDto names an association by id and name.
type HoaNameOnlyDto struct {
	_    struct{} `description:"Association display name only, embedded where the id is not needed."`
	ID   string   `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Name string   `json:"name" description:"Display name of the record (association, account or meter); never empty in a complete record." example:"Jan Kowalski" required:"true"`
}

// UnassignedHoaDto is one association of the unassigned list with its
// unassigned apartments.
type UnassignedHoaDto struct {
	_          struct{}                 `description:"Association of unassigned apartments: id, name and apartment count."`
	HoaID      string                   `json:"hoaId" description:"cuid2 identifier of the homeowners' association; on admin apartment endpoints it is part of the address and need not equal the apartment's association." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	HoaName    string                   `json:"hoaName" description:"Display name of the homeowners' association (for example 'Wspólnota Lipowa'); never empty." example:"Wspólnota Mieszkaniowa Lipowa" required:"true"`
	Apartments []UnassignedApartmentDto `json:"apartments" description:"Apartments assigned to the caller that have data for this view, ordered by address; empty when the caller has none." required:"true"`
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
