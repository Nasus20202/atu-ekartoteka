package store

import (
	"context"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
)

// Availability counts the apartments of the ids that exist and those held by
// someone other than the user.
func (s *Apartments) Availability(ctx context.Context, apartmentIDs []string, userID string) (apartments.Availability, error) {
	row, err := New(s.db.Writer()).CountApartmentAvailability(ctx, CountApartmentAvailabilityParams{
		ApartmentIds: apartmentIDs, UserID: &userID,
	})
	if err != nil {
		return apartments.Availability{}, err
	}
	return apartments.Availability{Found: int(row.Found), OccupiedByOthers: int(row.OccupiedByOthers)}, nil
}

// ListUnassignedByIDs lists the still unassigned apartments among the ids that
// have an email on file, for the bulk account flows.
func (s *Apartments) ListUnassignedByIDs(ctx context.Context, apartmentIDs []string) ([]apartments.UnassignedApartment, error) {
	rows, err := New(s.db.Writer()).ListUnassignedApartmentsByIDs(ctx, apartmentIDs)
	if err != nil {
		return nil, err
	}
	list := make([]apartments.UnassignedApartment, len(rows))
	for i, row := range rows {
		list[i] = apartments.UnassignedApartment{ID: row.ID, Email: row.Email, Owner: row.Owner}
	}
	return list, nil
}

// AssignUnassigned assigns the still unassigned apartments among the ids to
// the user and returns how many changed.
func (s *Apartments) AssignUnassigned(ctx context.Context, userID string, apartmentIDs []string, now time.Time) (int64, error) {
	return New(s.db.Writer()).AssignUnassignedApartments(ctx, AssignUnassignedApartmentsParams{
		UserID: &userID, Now: now, ApartmentIds: apartmentIDs,
	})
}
