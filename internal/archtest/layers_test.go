package archtest

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	internalPrefix = modulePath + "/internal/"
	pgxPrefix      = "github.com/jackc/pgx"

	areaPlatform = "platform"
	areaShared   = "shared"
	areaApp      = "app"
	areaArchtest = "archtest"

	layerRoot     = ""
	layerParse    = "parse"
	layerValidate = "validate"
	layerStore    = "store"
	layerUsecase  = "usecase"
	layerHTTPAPI  = "httpapi"
	layerGateway  = "gateway"
)

// location splits an import path of this module into its top-level folder
// under internal/ and the sub-package below it.
type location struct {
	internal bool
	area     string // "platform", "shared", "app", "archtest" or a domain name
	sub      string // "" for a domain root; "store", "httpapi", "database/dbtest", ...
}

func locate(importPath string) location {
	rest, ok := strings.CutPrefix(importPath, internalPrefix)
	if !ok {
		return location{}
	}
	area, sub, _ := strings.Cut(rest, "/")
	return location{internal: true, area: area, sub: sub}
}

func (l location) isDomain() bool {
	return l.internal && l.area != areaPlatform && l.area != areaShared && l.area != areaApp && l.area != areaArchtest
}

// layer is the first folder below a domain: its layer.
func (l location) layer() string {
	layer, _, _ := strings.Cut(l.sub, "/")
	return layer
}

func (l location) isPlatform(sub string) bool {
	return l.internal && l.area == areaPlatform && (l.sub == sub || strings.HasPrefix(l.sub, sub+"/"))
}

// mayImportPgx: only store packages and platform/database import pgx
// (design Decision 3).
func mayImportPgx(from location) bool {
	if from.isPlatform("database") {
		return true
	}
	if from.isDomain() {
		return from.layer() == layerStore
	}
	// A platform component may own a store of its own (platform/cron/store).
	return from.area == areaPlatform && strings.HasSuffix("/"+from.sub, "/"+layerStore)
}

// violation explains why a non-test file of `from` may not import `to`, or
// returns "" when the import is allowed.
func violation(from, to location, importPath string) string {
	if strings.HasPrefix(importPath, pgxPrefix) && !mayImportPgx(from) {
		return "only store packages and platform/database import pgx"
	}
	if !to.internal {
		return ""
	}
	if to.area == areaApp && from.internal && from.area != areaApp {
		return "only cmd imports internal/app"
	}

	switch {
	case from.internal && from.area == areaShared:
		if to.area != areaShared {
			return "internal/shared is pure: it imports only internal/shared"
		}
	case from.internal && from.area == areaPlatform:
		if to.isDomain() {
			return "internal/platform does not import domain packages"
		}
	case from.isDomain():
		return domainViolation(from, to)
	}
	return ""
}

func domainViolation(from, to location) string {
	toRoot := to.isDomain() && to.layer() == layerRoot
	switch from.layer() {
	case layerRoot:
		if to.area == areaPlatform && !to.isPlatform("clock") {
			return "a domain root imports nothing from platform except platform/clock"
		}
		if to.isDomain() && !toRoot {
			return "a domain root imports only other domain roots and internal/shared"
		}
	case layerParse, layerValidate:
		if to.area == areaPlatform {
			return "parse and validate packages are pure: no platform imports"
		}
		if to.isDomain() && !toRoot && to.layer() != layerParse && to.layer() != layerValidate {
			return "parse and validate packages import only domain roots, parse, validate and internal/shared"
		}
	case layerStore:
		if to.area == areaPlatform && !to.isPlatform("database") && !to.isPlatform("clock") {
			return "a store imports only platform/database from platform"
		}
		if to.isDomain() && !toRoot && to.layer() != layerStore {
			return "a store imports only domain roots and stores"
		}
	case layerGateway:
		if to.isDomain() && !toRoot && to.layer() != layerGateway {
			return "a gateway imports only domain roots and platform"
		}
	case layerUsecase:
		if to.isDomain() && to.layer() == layerHTTPAPI {
			return "a use case never imports an httpapi package"
		}
		if to.isPlatform("httpx") {
			return "a use case does not import platform/httpx: handlers own the HTTP edge"
		}
	case layerHTTPAPI:
		if to.isDomain() && to.layer() == layerHTTPAPI && to.area != from.area {
			return "httpapi never imports another domain's httpapi"
		}
		if to.isDomain() && to.layer() == layerGateway {
			return "httpapi reaches gateways through a use case"
		}
	}
	return ""
}

func TestImportRules(t *testing.T) {
	t.Parallel()
	for _, file := range loadFiles(t) {
		if file.test {
			continue
		}
		from := locate(file.pkg)
		for _, imported := range file.imports {
			reason := violation(from, locate(imported), imported)
			assert.Equal(t, "", reason, "%s imports %s: %s", file.path, imported, reason)
		}
	}
}

// The rules themselves, on the package shapes the domains will have.
func TestViolationRules(t *testing.T) {
	t.Parallel()
	internal := func(path string) string { return internalPrefix + path }
	cases := []struct {
		from, to string
		allowed  bool
	}{
		{"users", "shared/usecase", true},
		{"users", "auth", true},
		{"users", "platform/clock", true},
		{"users", "platform/database", false},
		{"users", "platform/logging", false},
		{"users", "users/store", false},
		{"users", pgxPrefix + "/v5", false},
		{"users/parse", "users", true},
		{"users/parse", "platform/clock", false},
		{"users/validate", "users/store", false},
		{"users/store", "platform/database", true},
		{"users/store", pgxPrefix + "/v5", true},
		{"users/store", pgxPrefix + "/v5/pgtype", true},
		{"users/store", "auth", true},
		{"users/store", "users/usecase", false},
		{"users/store", "platform/httpx", false},
		{"users/usecase", "users/store", true},
		{"users/usecase", "auth/store", true},
		{"users/usecase", "users/gateway", true},
		{"users/usecase", "platform/email", true},
		{"users/usecase", "platform/httpx", false},
		{"users/usecase", "users/httpapi", false},
		{"users/usecase", pgxPrefix + "/v5", false},
		{"users/httpapi", "users/usecase", true},
		{"users/httpapi", "users/store", true},
		{"users/httpapi", "platform/httpx", true},
		{"users/httpapi", "auth/httpapi", false},
		{"users/httpapi", "auth/usecase", true},
		{"users/httpapi", "users/gateway", false},
		{"users/httpapi", pgxPrefix + "/v5", false},
		{"users/httpapi", "app", false},
		{"users/gateway", "platform/logging", true},
		{"users/gateway", "users/store", false},
		{"platform/httpx", "shared/usecase", true},
		{"platform/httpx", "users", false},
		{"platform/httpx", pgxPrefix + "/v5", false},
		{"platform/database", pgxPrefix + "/v5/pgxpool", true},
		{"platform/database/dbtest", pgxPrefix + "/v5", true},
		{"platform/cron/store", pgxPrefix + "/v5", true},
		{"platform/cron", pgxPrefix + "/v5", false},
		{"shared/dec", "github.com/shopspring/decimal", true},
		{"shared/dec", "platform/clock", false},
		{"shared/dec", "users", false},
		{"app", "users/httpapi", true},
		{"app", "platform/database", true},
		{"app", pgxPrefix + "/v5", false},
	}
	for _, c := range cases {
		to := c.to
		if !strings.Contains(to, ".") {
			to = internal(to)
		}
		reason := violation(locate(internal(c.from)), locate(to), to)
		assert.Equal(t, c.allowed, (reason == ""), "%s -> %s: allowed=%v, reason %q", c.from, c.to, reason == "", reason)
	}
}
