package store

import (
	"context"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/cuid"
)

// UpsertImportHoa creates the association of the legacy import or updates its
// data dates, inside the import transaction q. A nil date keeps the stored
// value; a new association is named after its external id.
func (s *Hoas) UpsertImportHoa(ctx context.Context, q database.Querier, externalID string, apartmentsAt, chargesAt, notificationsAt *time.Time) (hoa.HomeownersAssociation, error) {
	row, err := New(q).UpsertImportHoa(ctx, UpsertImportHoaParams{
		ID: cuid.New(), ExternalID: externalID,
		ApartmentsDataDate: apartmentsAt, ChargesDataDate: chargesAt, NotificationsDataDate: notificationsAt,
	})
	if err != nil {
		return hoa.HomeownersAssociation{}, err
	}
	return hoa.HomeownersAssociation{
		ID: row.ID, ExternalID: row.ExternalId, Name: row.Name, Header: row.Header, Footer: row.Footer,
		ApartmentsDataDate: row.ApartmentsDataDate, ChargesDataDate: row.ChargesDataDate,
		NotificationsDataDate: row.NotificationsDataDate, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}, nil
}

// SetImportHeaderFooter stores the notice header and footer from pow_czynsz.txt.
func (s *Hoas) SetImportHeaderFooter(ctx context.Context, q database.Querier, hoaID string, header, footer *string) error {
	return New(q).SetImportHeaderFooter(ctx, SetImportHeaderFooterParams{ID: hoaID, Header: header, Footer: footer})
}

// ListAllHoas lists every association ordered by external id, for the
// on-demand database validation.
func (s *Hoas) ListAllHoas(ctx context.Context) ([]hoa.HomeownersAssociation, error) {
	rows, err := New(s.db.Writer()).ListAllHoasForValidation(ctx)
	if err != nil {
		return nil, err
	}
	list := make([]hoa.HomeownersAssociation, len(rows))
	for i, row := range rows {
		list[i] = hoa.HomeownersAssociation{
			ID: row.ID, ExternalID: row.ExternalId, Name: row.Name, Header: row.Header, Footer: row.Footer,
			ApartmentsDataDate: row.ApartmentsDataDate, ChargesDataDate: row.ChargesDataDate,
			NotificationsDataDate: row.NotificationsDataDate, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		}
	}
	return list, nil
}
