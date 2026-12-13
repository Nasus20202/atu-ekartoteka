package store

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/nasus20202/atu-ekartoteka/internal/admin"
	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

// likePattern escapes a search text for a LIKE contains match.
func likePattern(search string) string {
	escaped := strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(search)
	return "%" + escaped + "%"
}

// ListAdminUsers returns one page of the admin user list with the apartments
// of every listed user, and the total matching the filter.
func (s *Users) ListAdminUsers(ctx context.Context, query admin.UsersQuery) ([]users.DtoSource, int64, error) {
	params := listParams(query)
	queries := New(s.db.Reader(ctx))
	rows, err := queries.ListAdminUsers(ctx, params)
	if err != nil {
		return nil, 0, err
	}
	total, err := queries.CountAdminUsers(ctx, CountAdminUsersParams{
		Role: params.Role, Status: params.Status, Search: params.Search,
	})
	if err != nil {
		return nil, 0, err
	}
	list := make([]users.DtoSource, len(rows))
	ids := make([]string, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
		list[i] = users.DtoSource{
			ID: row.ID, Email: row.Email, Name: row.Name,
			Role: users.Role(row.Role), Status: users.Status(row.Status),
			EmailVerified: row.EmailVerified, MustChangePassword: row.MustChangePassword,
			CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
			Apartments: []apartments.Apartment{},
		}
	}
	if len(ids) == 0 {
		return list, total, nil
	}
	owned, err := queries.ListApartmentsOfUsers(ctx, ids)
	if err != nil {
		return nil, 0, err
	}
	byUser := map[string]int{}
	for i := range list {
		byUser[list[i].ID] = i
	}
	for _, row := range owned {
		if row.UserId == nil {
			continue
		}
		if index, ok := byUser[*row.UserId]; ok {
			list[index].Apartments = append(list[index].Apartments, toApartment(row))
		}
	}
	return list, total, nil
}

func listParams(query admin.UsersQuery) ListAdminUsersParams {
	params := ListAdminUsersParams{
		Role:        UserRole(query.Role),
		Direction:   string(query.Order),
		LimitCount:  int32(query.Limit), //nolint:gosec // G115: ParseUsersQuery caps the page size
		OffsetCount: clampOffset(admin.Skip(query.Page, query.Limit)),
	}
	if query.Status != nil {
		status := string(*query.Status)
		params.Status = &status
	}
	if query.Search != nil {
		pattern := likePattern(*query.Search)
		params.Search = &pattern
	}
	if query.Sort != nil {
		params.SortKey = string(*query.Sort)
	}
	return params
}

// clampOffset keeps a page past the int32 range an empty page.
func clampOffset(offset int64) int32 {
	if offset < 0 {
		return 0
	}
	if offset > math.MaxInt32 {
		return math.MaxInt32
	}
	return int32(offset)
}

// UpdateStatus changes the account status and, when apartmentIDs is set,
// replaces the assignments: the listed apartments when the account is
// approved, none otherwise. It returns the account with its apartments.
func (s *Users) UpdateStatus(ctx context.Context, userID string, status users.Status, apartmentIDs *[]string, now time.Time) (*users.User, []apartments.Apartment, error) {
	var updated *users.User
	var owned []apartments.Apartment
	err := s.db.InTx(ctx, func(ctx context.Context, tx database.Querier) error {
		queries := New(tx)
		row, err := queries.UpdateUserStatus(ctx, UpdateUserStatusParams{
			Status: AccountStatus(status), Now: now, ID: userID,
		})
		if err != nil {
			return err
		}
		user := toUser(row)
		updated = &user
		if apartmentIDs != nil {
			if err := setApartments(ctx, queries, userID, status, *apartmentIDs, now); err != nil {
				return err
			}
		}
		rows, err := queries.ListApartmentsOfUsers(ctx, []string{userID})
		if err != nil {
			return err
		}
		owned = make([]apartments.Apartment, len(rows))
		for i, apartmentRow := range rows {
			owned[i] = toApartment(apartmentRow)
		}
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	return updated, owned, nil
}

func setApartments(ctx context.Context, queries *Queries, userID string, status users.Status, apartmentIDs []string, now time.Time) error {
	if auth.IsApprovedStatus(status) && len(apartmentIDs) > 0 {
		if _, err := queries.ClearOtherUserApartments(ctx, ClearOtherUserApartmentsParams{
			UserID: &userID, Now: now, ApartmentIds: apartmentIDs,
		}); err != nil {
			return err
		}
		_, err := queries.AssignApartmentsToUser(ctx, AssignApartmentsToUserParams{
			UserID: &userID, Now: now, ApartmentIds: apartmentIDs,
		})
		return err
	}
	_, err := queries.ClearUserApartments(ctx, ClearUserApartmentsParams{UserID: &userID, Now: now})
	return err
}

// CreateWithApartments inserts an account and assigns the listed apartments
// to it in one transaction. It returns nil when the email is already taken.
func (s *Users) CreateWithApartments(ctx context.Context, account NewAccount, apartmentIDs []string) (*users.User, error) {
	var created *users.User
	err := s.db.InTx(ctx, func(ctx context.Context, tx database.Querier) error {
		queries := New(tx)
		user, err := one(queries.InsertUser(ctx, insertParams(account)))
		if err != nil {
			return err
		}
		created = user
		_, err = queries.AssignApartmentsToUser(ctx, AssignApartmentsToUserParams{
			UserID: &user.ID, Now: account.Now, ApartmentIds: apartmentIDs,
		})
		return err
	})
	if isPgError(err, uniqueViolation) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return created, nil
}

func toApartment(row Apartment) apartments.Apartment {
	return apartments.Apartment{
		ID: row.ID, ExternalOwnerID: row.ExternalOwnerId, ExternalApartmentID: row.ExternalApartmentId,
		Owner: row.Owner, Email: row.Email, Address: row.Address, Building: row.Building,
		Number: row.Number, PostalCode: row.PostalCode, City: row.City,
		ShareNumerator: row.ShareNumerator, ShareDenominator: row.ShareDenominator, ShareRatio: row.ShareRatio,
		ValidFrom: row.ValidFrom, ValidTo: row.ValidTo, IsActive: row.IsActive,
		HomeownersAssociationID: row.HomeownersAssociationId, UserID: row.UserId,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}
