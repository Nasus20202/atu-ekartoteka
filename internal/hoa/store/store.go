// Package store holds the SQL of the homeowners associations.
package store

import (
	"context"

	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
)

// Hoas runs the association queries.
type Hoas struct {
	db *database.DB
}

// NewHoas creates the association store.
func NewHoas(db *database.DB) *Hoas {
	return &Hoas{db: db}
}

// List returns the associations matching the search text in their name or
// external id (an empty text lists all), with the active apartment count.
func (s *Hoas) List(ctx context.Context, search string) ([]hoa.ListItemSource, error) {
	pattern := ""
	if search != "" {
		pattern = "%" + search + "%"
	}
	rows, err := New(s.db.Reader(ctx)).ListHoas(ctx, pattern)
	if err != nil {
		return nil, err
	}
	list := make([]hoa.ListItemSource, len(rows))
	for i, row := range rows {
		list[i] = hoa.ListItemSource{
			ID:                    row.ID,
			ExternalID:            row.ExternalId,
			Name:                  row.Name,
			ApartmentCount:        int(row.ApartmentCount),
			ApartmentsDataDate:    row.ApartmentsDataDate,
			ChargesDataDate:       row.ChargesDataDate,
			NotificationsDataDate: row.NotificationsDataDate,
			CreatedAt:             row.CreatedAt,
			UpdatedAt:             row.UpdatedAt,
		}
	}
	return list, nil
}
