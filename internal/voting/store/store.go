// Package store holds the SQL of the votings.
package store

import (
	"context"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
)

// Votings runs the voting queries.
type Votings struct {
	db *database.DB
}

// NewVotings creates the voting store.
func NewVotings(db *database.DB) *Votings {
	return &Votings{db: db}
}

// CountAwaiting counts the open votings in which at least one of the user's
// active apartments has not voted. Open means active and, with a deadline,
// before it (compared to the millisecond, as stored).
func (s *Votings) CountAwaiting(ctx context.Context, userID string, now time.Time) (int, error) {
	count, err := New(s.db.Reader(ctx)).CountAwaitingVotings(ctx, CountAwaitingVotingsParams{
		Now: now.Truncate(time.Millisecond), UserID: userID,
	})
	return int(count), err
}
