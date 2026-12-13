package store

import (
	"context"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/cuid"
)

// ListImportApartments lists the apartments of one association with the
// fields the legacy import compares and writes, on the querier q.
func (s *Apartments) ListImportApartments(ctx context.Context, q database.Querier, hoaID string) ([]apartments.Apartment, error) {
	rows, err := New(q).ListImportApartments(ctx, hoaID)
	if err != nil {
		return nil, err
	}
	list := make([]apartments.Apartment, len(rows))
	for i, row := range rows {
		list[i] = apartments.Apartment{
			ID: row.ID, ExternalOwnerID: row.ExternalOwnerId, ExternalApartmentID: row.ExternalApartmentId,
			Owner: row.Owner, Email: row.Email, Address: row.Address, Building: row.Building,
			Number: row.Number, PostalCode: row.PostalCode, City: row.City,
			ShareNumerator: row.ShareNumerator, ShareDenominator: row.ShareDenominator,
			ValidFrom: row.ValidFrom, ValidTo: row.ValidTo, IsActive: row.IsActive,
			HomeownersAssociationID: row.HomeownersAssociationId, UserID: row.UserId,
			CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		}
	}
	return list, nil
}

func insertApartmentParams(row apartments.Apartment) InsertImportApartmentParams {
	id := row.ID
	if id == "" {
		id = cuid.New()
	}
	return InsertImportApartmentParams{
		ID: id, ExternalOwnerID: row.ExternalOwnerID, ExternalApartmentID: row.ExternalApartmentID,
		Owner: row.Owner, Email: row.Email, Address: row.Address, Building: row.Building,
		Number: row.Number, PostalCode: row.PostalCode, City: row.City,
		ShareNumerator: row.ShareNumerator, ShareDenominator: row.ShareDenominator,
		ValidFrom: row.ValidFrom, ValidTo: row.ValidTo, IsActive: row.IsActive,
		HoaID: row.HomeownersAssociationID,
	}
}

// CreateImportApartments inserts new apartments on q in pipelined batches; a
// row whose legacy key already exists is skipped, as createMany with
// skipDuplicates did.
func (s *Apartments) CreateImportApartments(ctx context.Context, q database.Querier, rows []apartments.Apartment) error {
	argSets := make([][]any, len(rows))
	for i, row := range rows {
		p := insertApartmentParams(row)
		argSets[i] = []any{
			p.ID, p.ExternalOwnerID, p.ExternalApartmentID, p.Owner, p.Email, p.Address,
			p.Building, p.Number, p.PostalCode, p.City, p.ShareNumerator, p.ShareDenominator,
			p.ValidFrom, p.ValidTo, p.IsActive, p.HoaID,
		}
	}
	return database.ExecBatched(ctx, q, insertImportApartment, argSets)
}

// UpdateImportApartment rewrites one apartment from the import file; the user
// assignment is never touched.
func (s *Apartments) UpdateImportApartment(ctx context.Context, q database.Querier, row apartments.Apartment) error {
	return New(q).UpdateImportApartment(ctx, UpdateImportApartmentParams{
		ID: row.ID, Owner: row.Owner, Email: row.Email, Address: row.Address, Building: row.Building,
		Number: row.Number, PostalCode: row.PostalCode, City: row.City,
		ShareNumerator: row.ShareNumerator, ShareDenominator: row.ShareDenominator,
		ValidFrom: row.ValidFrom, ValidTo: row.ValidTo, IsActive: row.IsActive,
		HoaID: row.HomeownersAssociationID,
	})
}

// DeactivateImportApartments marks the given apartments inactive on q and
// returns how many changed.
func (s *Apartments) DeactivateImportApartments(ctx context.Context, q database.Querier, ids []string) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	return New(q).DeactivateImportApartments(ctx, ids)
}
