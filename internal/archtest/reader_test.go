package archtest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mustUseWriter lists store functions whose reads guard a write, a token, an
// existence decision or an authorization check: they must read from the
// writer, never a lagging replica (see the routing rule in
// internal/platform/database).
var mustUseWriter = map[string][]string{
	"internal/charges/store/import.go":  {"ListStoredChargesByHoa"},
	"internal/payments/store/import.go": {"ListStoredPaymentsByHoa"},
	"internal/settlements/store/import_reads.go": {
		"CandidatesByExternalID", "CandidatesByAddress", "ApartmentCharges",
		"CommunityCharges", "OverlappingPeriods",
	},
	"internal/settlements/store/import_content.go": {
		"MeterHistory", "StoredUtilityContent", "StoredAnnualContent", "CountReplaced",
	},
	"internal/apartments/store/bulk.go":       {"Availability", "ListUnassignedByIDs"},
	"internal/apartments/store/unassigned.go": {"AssignedAddressKeysOf"},
	"internal/apartments/store/admin.go":      {"FindAdminApartment"},
	"internal/platform/system/store/store.go": {"AdminExists"},
	"internal/voting/store/store_confirmations.go": {
		"FindRecentConfirmation", "FindConfirmationByTokenHash",
	},
	"internal/voting/store/store_tenant.go": {
		"CountOwnedApartments", "ListOwnBallots", "ListVotableApartments", "ListOwnedApartmentsByIDs",
	},
	"internal/voting/store/store_admin.go":        {"FindVotingByID", "HoaExists"},
	"internal/voting/store/store_admin_voters.go": {"ListEligibleRecipients"},
	"internal/users/store/store.go": {
		"FindAdminEmails", "DefaultApartmentID", "ListAllUserEmails",
	},
	"internal/hoa/store/import.go": {"ListAllHoas"},
}

func TestGuardedReadsUseTheWriter(t *testing.T) {
	t.Parallel()
	for rel, funcs := range mustUseWriter {
		path := filepath.Join("..", "..", rel)
		source, err := os.ReadFile(path)
		require.NoError(t, err, "%s: %v", rel, err)
		file, err := parser.ParseFile(token.NewFileSet(), path, source, 0)
		require.NoError(t, err, "%s: %v", rel, err)
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || !contains(funcs, fn.Name.Name) {
				continue
			}
			for _, stmt := range fn.Body.List {
				assert.False(t, usesReader(stmt), "%s %s reads from a replica; this read guards a write and must use the writer", rel, fn.Name.Name)
			}
		}
	}
}

func contains(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}

func usesReader(node ast.Node) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Reader" {
			found = true
			return false
		}
		return true
	})
	return found
}
