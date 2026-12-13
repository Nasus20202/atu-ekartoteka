package dbtrace

import (
	"context"
	"regexp"

	"github.com/exaring/otelpgx"
)

// sqlcQueryName reads the name sqlc writes at the top of every query.
var sqlcQueryName = regexp.MustCompile(`^\s*-- name: (\w+) :`)

// spanName is `OPERATION QueryName` for a sqlc query (such as
// `SELECT GetAccountByID`) and the bare operation for any other statement.
func spanName(ctx context.Context, stmt string) string {
	operation := otelpgx.SQLOperationName(ctx, stmt)
	if match := sqlcQueryName.FindStringSubmatch(stmt); match != nil {
		return operation + " " + match[1]
	}
	return operation
}
