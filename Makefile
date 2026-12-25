GO ?= go
SQLC ?= sqlc
# Go tools run with `go tool` from tools/go.mod, so their dependencies stay out
# of go.mod; Renovate updates them like any module.
tool = $(GO) tool -modfile=tools/go.mod $(1)
# Every build, test and lint run of this project is CGO_ENABLED=0: the
# server binary is fully static.
export CGO_ENABLED ?= 0
BIN := bin/ekartoteka
E2ETOOL := bin/e2etool

.PHONY: build generate migration test cover lint openapi vulncheck deadcode

# The version is the git tag (vX.Y.Z); local builds stamp the describe
# output, release builds pass the tag version as a build argument.
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null | sed 's/^v//' || echo dev)

build:
	$(GO) build -trimpath -ldflags "-X github.com/nasus20202/atu-ekartoteka/internal/app.Version=$(VERSION)" -o $(BIN) ./cmd/ekartoteka
	$(GO) build -trimpath -o $(E2ETOOL) ./cmd/e2etool

generate:
	@set -e; for config in $$(find internal -name sqlc.yaml | sort); do \
		echo "sqlc generate -f $$config"; \
		$(SQLC) generate -f $$config; \
	done

# make migration NAME=add_meter_notes: a new goose migration stamped with the UTC time.
# The script runs as one statement in one transaction, like the existing ones.
migration:
	@echo "$(NAME)" | grep -Eq '^[a-z0-9]+(_[a-z0-9]+)*$$' || { echo "set NAME to a snake_case description, e.g. NAME=add_meter_notes" >&2; exit 1; }
	@file=migrations/$$(date -u +%Y%m%d%H%M%S)_$(NAME).sql; \
		printf -- '-- +goose Up\n-- +goose StatementBegin\n\n-- +goose StatementEnd\n' > $$file; \
		echo "created $$file"

test:
	$(GO) test ./... -count=1

# Regenerates web/openapi.json from the registered routes; the SPA types in
# web/src/platform/api/schema.d.ts follow with `pnpm --dir web generate:api`.
# CI fails when either file drifts from the routes.
openapi:
	CGO_ENABLED=0 $(GO) run -trimpath ./cmd/ekartoteka openapi | pnpm exec prettier --stdin-filepath web/openapi.json > web/openapi.json.tmp
	mv web/openapi.json.tmp web/openapi.json

# Statement-coverage gate over everything except generated sqlc code
# (store db.go/models.go/queries.sql.go), cmd/ wiring and test helpers
# (dbtest, dbcontainer, logtest, settlementtest). The measured value on
# that set is 95% or better; the gate sits at the measured value rounded
# down to a multiple of 5. Web coverage is gated at 95% by the vitest
# thresholds.
COVER_MIN ?= 95

cover:
	$(GO) test $(GO_TEST_FLAGS) ./... -count=1 -coverprofile=cover.out -covermode=atomic
	@pct=$$(awk 'NR>1 { if ($$1 ~ /\/cmd\// || $$1 ~ /\/store\/(db|models|queries\.sql)\.go:/ || $$1 ~ /\/(dbtest|dbcontainer|logtest|settlementtest)\//) next; tot+=$$2; if ($$3>0) cov+=$$2 } END { printf "%.1f", (tot ? 100*cov/tot : 0) }' cover.out); \
		echo "$$pct" > cover-gate.txt; \
		echo "Go statement coverage (excluding generated/cmd/test helpers): $$pct% (minimum $(COVER_MIN)%)"; \
		awk -v t="$$pct" -v m="$(COVER_MIN)" 'BEGIN { if (t+0 < m) { print "coverage below minimum"; exit 1 } }'

lint:
	$(call tool,golangci-lint) run ./...

# Known-vulnerability scan of the module's dependencies and the standard library
# calls it reaches; exits non-zero when a reachable vulnerability is found.
vulncheck:
	$(call tool,govulncheck) ./...

# Functions and methods no entry point reaches (tests count as entry points).
# Generated sqlc code is filtered out; any other line of output fails the target.
deadcode:
	@set -e; out=$$($(call tool,deadcode) -test ./...); \
		findings=$$(printf '%s\n' "$$out" | grep -v '\.sql\.go:' | grep -v '^$$' || true); \
		if [ -n "$$findings" ]; then printf '%s\n' "$$findings"; echo "deadcode: unreachable code found" >&2; exit 1; fi

