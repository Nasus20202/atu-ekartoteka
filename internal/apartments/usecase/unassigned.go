package usecase

import (
	"context"
	"errors"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

var errApartmentMissing = errors.New("apartment not found")

// Unassigned returns one page of associations with unassigned apartments.
// Pages are made of whole associations. Assignable lists the apartments
// whose email belongs to an existing account; otherwise the ones whose
// email is not used by any account yet.
func (s *Service) Unassigned(ctx context.Context, assignable bool, page, limit int64) sharedusecase.Result[apartments.UnassignedPageDto] {
	emails, err := s.Users.ListAllUserEmails(ctx)
	if err != nil {
		return failed[apartments.UnassignedPageDto](ctx, s, unassignedFailed, err)
	}
	hoaIDs, total, err := s.Apartments.HoaIDsWithUnassigned(ctx, emails, assignable, limit, skipOf(page, limit))
	if err != nil {
		return failed[apartments.UnassignedPageDto](ctx, s, unassignedFailed, err)
	}
	rows, err := s.Apartments.ListUnassignedApartments(ctx, hoaIDs, emails, assignable)
	if err != nil {
		return failed[apartments.UnassignedPageDto](ctx, s, unassignedFailed, err)
	}
	keys, err := s.Apartments.AssignedAddressKeysOf(ctx, hoaIDs)
	if err != nil {
		return failed[apartments.UnassignedPageDto](ctx, s, unassignedFailed, err)
	}
	source := make([]apartments.UnassignedRow, len(rows))
	for i, row := range rows {
		source[i] = apartments.UnassignedRow{
			ID: row.ID, Number: row.Number, Building: row.Building, Owner: row.Owner,
			Email: row.Email, IsActive: row.IsActive, HoaID: row.HoaID, HoaName: row.HoaName,
		}
	}
	addressKeys := make([]apartments.AddressKey, len(keys))
	for i, key := range keys {
		addressKeys[i] = apartments.AddressKey{HoaID: key.HoaID, Building: key.Building, Number: key.Number}
	}
	return sharedusecase.Ok(apartments.UnassignedPageDto{
		Hoas:       apartments.BuildUnassignedGroups(source, addressKeys),
		Pagination: toPagination(page, limit, total),
	})
}
