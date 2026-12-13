package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/nasus20202/atu-ekartoteka/internal/voting"
)

const adminListLimit = 200

// AdminVoting is a voting as the admin's flows read it.
type AdminVoting struct {
	Source      voting.Source
	UpdatedAt   time.Time
	BallotCount int
}

// HoaShares is the total udział of an HOA and how many apartments have none.
type HoaShares struct {
	Total        float64
	WithoutShare int64
}

// Recipient is an eligible voter with an address.
type Recipient struct {
	ID    string
	Name  *string
	Email string
}

// FindVotingByID returns a voting with its questions, or nil.
func (s *Votings) FindVotingByID(ctx context.Context, id string) (*AdminVoting, error) {
	row, err := New(s.db.Writer()).FindVotingByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	questions, err := s.ListQuestions(ctx, id)
	if err != nil {
		return nil, err
	}
	return &AdminVoting{
		Source: voting.Source{
			ID: row.ID, Title: row.Title, Description: row.Description, Status: voting.Status(row.Status),
			EndsAt: row.EndsAt, AllowAbstain: row.AllowAbstain,
			Hoa: voting.HoaRef{ID: row.HoaId, Name: row.HoaName}, Questions: questions,
		},
		UpdatedAt: row.UpdatedAt, BallotCount: int(row.BallotCount),
	}, nil
}

// ListAdminVotings lists votings narrowed and ordered by the database.
func (s *Votings) ListAdminVotings(ctx context.Context, query voting.ListQuery) ([]voting.ListItemSource, error) {
	rows, err := New(s.db.Reader(ctx)).ListAdminVotings(ctx, ListAdminVotingsParams{
		HoaID: query.HoaID, Status: statusPtr(query.Status),
		SortKey: string(query.SortKey), SortDir: string(query.Direction), RowLimit: adminListLimit,
	})
	if err != nil {
		return nil, err
	}
	list := make([]voting.ListItemSource, len(rows))
	for i, row := range rows {
		list[i] = voting.ListItemSource{
			ID: row.ID, Title: row.Title, Status: voting.Status(row.Status), EndsAt: row.EndsAt,
			CreatedAt: row.CreatedAt, Hoa: voting.HoaRef{ID: row.HoaId, Name: row.HoaName},
			QuestionCount: int(row.QuestionCount), BallotCount: int(row.BallotCount),
		}
	}
	return list, nil
}

func statusPtr(status *voting.Status) *string {
	if status == nil {
		return nil
	}
	value := string(*status)
	return &value
}

// CountVotingsByStatus counts the votings of each status.
func (s *Votings) CountVotingsByStatus(ctx context.Context) (voting.StatusCountsDto, error) {
	rows, err := New(s.db.Reader(ctx)).CountVotingsByStatus(ctx)
	if err != nil {
		return voting.StatusCountsDto{}, err
	}
	var counts voting.StatusCountsDto
	for _, row := range rows {
		switch voting.Status(row.Status) {
		case voting.StatusDraft:
			counts.Draft = int(row.Count)
		case voting.StatusActive:
			counts.Active = int(row.Count)
		case voting.StatusClosed:
			counts.Closed = int(row.Count)
		case voting.StatusArchived:
			counts.Archived = int(row.Count)
		}
	}
	return counts, nil
}

// HoaExists reports whether the HOA exists.
func (s *Votings) HoaExists(ctx context.Context, id string) (bool, error) {
	count, err := New(s.db.Writer()).HoaExists(ctx, id)
	return count > 0, err
}
