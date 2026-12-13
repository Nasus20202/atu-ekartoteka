package store

import "context"

// ListUnassignedApartments lists the unassigned apartments of the given HOAs whose
// email is in (assignable) or not in (creatable) the given emails.
func (s *Apartments) ListUnassignedApartments(ctx context.Context, hoaIDs, emails []string, assignable bool) ([]UnassignedApartmentRow, error) {
	if emails == nil {
		emails = []string{}
	}
	if hoaIDs == nil {
		hoaIDs = []string{}
	}
	rows, err := New(s.db.Reader(ctx)).ListUnassignedApartments(ctx, ListUnassignedApartmentsParams{
		HoaIds: hoaIDs, Assignable: assignable, Emails: emails,
	})
	if err != nil {
		return nil, err
	}
	list := make([]UnassignedApartmentRow, len(rows))
	for i, row := range rows {
		list[i] = UnassignedApartmentRow{
			ID: row.ID, Number: row.Number, Building: row.Building, Owner: row.Owner,
			Email: row.Email, IsActive: row.IsActive, HoaID: row.HoaID, HoaName: row.HoaName,
		}
	}
	return list, nil
}

// UnassignedApartmentRow is one unassigned apartment with its association.
type UnassignedApartmentRow = struct {
	ID       string
	Number   string
	Building *string
	Owner    *string
	Email    *string
	IsActive bool
	HoaID    string
	HoaName  string
}

// HoaIDsWithUnassigned returns one page of HOA ids that have unassigned
// apartments in the mode, ordered by name, with their total count.
func (s *Apartments) HoaIDsWithUnassigned(ctx context.Context, emails []string, assignable bool, limit, offset int64) ([]string, int64, error) {
	if emails == nil {
		emails = []string{}
	}
	q := New(s.db.Reader(ctx))
	ids, err := q.ListHoaIDsWithUnassigned(ctx, ListHoaIDsWithUnassignedParams{
		Assignable: assignable, Emails: emails,
		PageLimit: limit, PageOffset: offset,
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := q.CountHoasWithUnassigned(ctx, CountHoasWithUnassignedParams{
		Assignable: assignable, Emails: emails,
	})
	if ids == nil {
		ids = []string{}
	}
	return ids, total, err
}

// AssignedAddressKeysOf lists the address keys of the assigned apartments of
// the given HOAs.
func (s *Apartments) AssignedAddressKeysOf(ctx context.Context, hoaIDs []string) ([]AssignedAddressKey, error) {
	if hoaIDs == nil {
		hoaIDs = []string{}
	}
	rows, err := New(s.db.Writer()).ListAssignedAddressKeys(ctx, hoaIDs)
	if err != nil {
		return nil, err
	}
	list := make([]AssignedAddressKey, len(rows))
	for i, row := range rows {
		list[i] = AssignedAddressKey{
			HoaID: row.HomeownersAssociationId, Building: row.Building, Number: row.Number,
		}
	}
	return list, nil
}

// AssignedAddressKey is an occupied address of an association.
type AssignedAddressKey = struct {
	HoaID    string
	Building *string
	Number   string
}
