package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
)

// Notices lists every association with the header and footer of its notices,
// by name.
func (s *Hoas) Notices(ctx context.Context) ([]hoa.HomeownersAssociation, error) {
	rows, err := New(s.db.Reader(ctx)).ListHoaNotices(ctx)
	if err != nil {
		return nil, err
	}
	list := make([]hoa.HomeownersAssociation, len(rows))
	for i, row := range rows {
		list[i] = hoa.HomeownersAssociation{
			ID: row.ID, ExternalID: row.ExternalId, Name: row.Name, Header: row.Header, Footer: row.Footer,
		}
	}
	return list, nil
}

// Rename sets the name of an association and returns it, or nil when there is
// no such association.
func (s *Hoas) Rename(ctx context.Context, id, name string) (*hoa.HomeownersAssociation, error) {
	row, err := New(s.db.Writer()).RenameHoa(ctx, RenameHoaParams{ID: id, Name: name})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	renamed := hoa.HomeownersAssociation{ID: row.ID, Name: row.Name}
	return &renamed, nil
}
