package admin

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/sorting"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

// Paging defaults of the admin lists.
const (
	DefaultApartmentsLimit = 20
	DefaultUsersPageSize   = 50
	MaxUsersPageSize       = 200
)

// ApartmentSortKey is a column of the admin apartment list.
type ApartmentSortKey string

// Apartment list columns.
const (
	ApartmentSortLabel  ApartmentSortKey = "label"
	ApartmentSortOwner  ApartmentSortKey = "owner"
	ApartmentSortShare  ApartmentSortKey = "share"
	ApartmentSortStatus ApartmentSortKey = "status"
)

// UserSortKey is a column of the admin user list.
type UserSortKey string

// User list columns.
const (
	UserSortName       UserSortKey = "name"
	UserSortEmail      UserSortKey = "email"
	UserSortStatus     UserSortKey = "status"
	UserSortApartments UserSortKey = "apartments"
)

// Messages of the user list query.
const (
	InvalidRoleMessage = "Invalid role"
	InvalidStatus      = "Invalid status"
	InvalidSortMessage = "Invalid sorting"
)

// ApartmentsQuery is the parsed query of GET /api/admin/apartments.
type ApartmentsQuery struct {
	Page, Limit int64
	// HoaID and AssignableTo are empty when the parameter is absent or empty.
	HoaID        string
	Search       string
	ActiveOnly   bool
	AssignableTo string
	// Sort is empty when no known column was asked for.
	Sort  ApartmentSortKey
	Order sorting.Direction
}

// readParam is searchParams.get(name): the first value, nil when the parameter is absent.
func readParam(params url.Values, name string) *string {
	if values, present := params[name]; present && len(values) > 0 {
		return &values[0]
	}
	return nil
}

func orDefault(value *string, fallback string) string {
	if value == nil || *value == "" {
		return fallback
	}
	return *value
}

// strictInt reads a decimal integer: optional surrounding space, an optional
// sign and digits only.
func strictInt(text string) (int64, bool) {
	value, err := strconv.ParseInt(strings.TrimSpace(text), 10, 64)
	if err != nil {
		return 0, false
	}
	return value, true
}

// positive reads a strictly positive page/limit, falling back where the value is unusable.
func positive(value *string, fallback string) int64 {
	parsed, ok := strictInt(orDefault(value, fallback))
	if !ok || parsed == 0 {
		parsed, _ = strictInt(fallback)
	}
	return max(1, parsed)
}

// ParseApartmentsQuery reads the query of the admin apartment list.
func ParseApartmentsQuery(params url.Values) ApartmentsQuery {
	query := ApartmentsQuery{
		Page:         positive(readParam(params, "page"), "1"),
		Limit:        positive(readParam(params, "limit"), "20"),
		HoaID:        orDefault(readParam(params, "hoaId"), ""),
		ActiveOnly:   orDefault(readParam(params, "activeOnly"), "") == "true",
		AssignableTo: orDefault(readParam(params, "assignableTo"), ""),
		Order:        sorting.Asc,
	}
	if search := readParam(params, "search"); search != nil {
		query.Search = strings.TrimSpace(*search)
	}
	switch key := ApartmentSortKey(orDefault(readParam(params, "sort"), "")); key {
	case ApartmentSortLabel, ApartmentSortOwner, ApartmentSortShare, ApartmentSortStatus:
		query.Sort = key
	}
	if orDefault(readParam(params, "order"), "") == string(sorting.Desc) {
		query.Order = sorting.Desc
	}
	return query
}

// UsersQuery is the parsed query of GET /api/admin/users.
type UsersQuery struct {
	Role   users.Role
	Status *users.Status
	Page   int64
	Limit  int64
	Search *string
	Sort   *UserSortKey
	Order  sorting.Direction
}

// UsersQueryResult is a parsed query or the Polish validation error.
type UsersQueryResult struct {
	Query UsersQuery
	Error string
}

func positiveInteger(value *string, fallback int64) int64 {
	if value == nil {
		return fallback
	}
	parsed, ok := strictInt(*value)
	if !ok || parsed < 1 {
		return fallback
	}
	return parsed
}

// ParseUsersQuery parses the user list query, or returns the Polish validation error.
func ParseUsersQuery(params url.Values) UsersQueryResult {
	roleParam := orDefault(readParam(params, "role"), "")
	if roleParam != "" && roleParam != string(users.RoleAdmin) && roleParam != string(users.RoleTenant) {
		return UsersQueryResult{Error: InvalidRoleMessage}
	}
	role := users.RoleTenant
	if roleParam == string(users.RoleAdmin) {
		role = users.RoleAdmin
	}
	statusParam := orDefault(readParam(params, "status"), "")
	if !auth.IsAdminRole(role) && statusParam != "" && !users.IsAccountStatus(statusParam) {
		return UsersQueryResult{Error: InvalidStatus}
	}
	sortParam := orDefault(readParam(params, "sort"), "")
	switch UserSortKey(sortParam) {
	case "", UserSortName, UserSortEmail, UserSortStatus, UserSortApartments:
	default:
		return UsersQueryResult{Error: InvalidSortMessage}
	}
	orderParam := orDefault(readParam(params, "order"), "")
	if orderParam != "" && orderParam != string(sorting.Asc) && orderParam != string(sorting.Desc) {
		return UsersQueryResult{Error: InvalidSortMessage}
	}

	query := UsersQuery{
		Role:  role,
		Page:  positiveInteger(readParam(params, "page"), 1),
		Limit: min(MaxUsersPageSize, positiveInteger(readParam(params, "limit"), DefaultUsersPageSize)),
		Order: sorting.Asc,
	}
	if !auth.IsAdminRole(role) && statusParam != "" {
		status := users.Status(statusParam)
		query.Status = &status
	}
	if search := strings.TrimSpace(orDefault(readParam(params, "search"), "")); search != "" {
		query.Search = &search
	}
	if sortParam != "" {
		sortKey := UserSortKey(sortParam)
		query.Sort = &sortKey
	}
	if orderParam == string(sorting.Desc) {
		query.Order = sorting.Desc
	}
	return UsersQueryResult{Query: query}
}
