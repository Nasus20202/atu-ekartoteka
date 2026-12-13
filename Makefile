GO ?= go
SQLC ?= sqlc
GOLANGCI_LINT ?= golangci-lint
# Every build, test and lint run of this project is CGO_ENABLED=0: the
# server binary is fully static.
export CGO_ENABLED ?= 0
BIN := bin/ekartoteka
E2ETOOL := bin/e2etool

.PHONY: build generate migration test cover lint openapi vulncheck deadcode oldrefs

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
# (dbtest, logtest, settlementtest). The measured value on that set is
# 95% or better; the gate sits at the measured value rounded down to a
# multiple of 5. Web coverage is gated at 95% by the vitest thresholds.
COVER_MIN ?= 95

cover:
	$(GO) test ./... -count=1 -coverprofile=cover.out -covermode=atomic
	@pct=$$(awk 'NR>1 { if ($$1 ~ /\/cmd\// || $$1 ~ /\/store\/(db|models|queries\.sql)\.go:/ || $$1 ~ /\/(dbtest|logtest|settlementtest)\//) next; tot+=$$2; if ($$3>0) cov+=$$2 } END { printf "%.1f", (tot ? 100*cov/tot : 0) }' cover.out); \
		echo "$$pct" > cover-gate.txt; \
		echo "Go statement coverage (excluding generated/cmd/test helpers): $$pct% (minimum $(COVER_MIN)%)"; \
		awk -v t="$$pct" -v m="$(COVER_MIN)" 'BEGIN { if (t+0 < m) { print "coverage below minimum"; exit 1 } }'

lint:
	@$(GOLANGCI_LINT) version --short 2>/dev/null | grep -Eq '^v?2\.' || { \
		echo "golangci-lint v2 is required, found: $$($(GOLANGCI_LINT) version --short 2>&1 | head -1)" >&2; \
		exit 1; \
	}
	$(GOLANGCI_LINT) run ./...

# Known-vulnerability scan of the module's dependencies and the standard library
# calls it reaches; exits non-zero when a reachable vulnerability is found.
# renovate: datasource=github-releases depName=golang/govulncheck packageName=golang.org/x/vuln/cmd/govulncheck extractVersion=^v(?<version>.+)$
GOVULNCHECK_VERSION = 1.11.0
vulncheck:
	$(GO) run golang.org/x/vuln/cmd/govulncheck@v$(GOVULNCHECK_VERSION) ./...

# Functions and methods no entry point reaches (tests count as entry points).
# Generated sqlc code is filtered out; any other line of output fails the target.
# renovate: datasource=github-releases depName=golang/tools packageName=golang.org/x/tools/cmd/deadcode extractVersion=^v(?<version>.+)$
DEADCODE_VERSION = 0.54.0
deadcode:
	@set -e; out=$$($(GO) run golang.org/x/tools/cmd/deadcode@v$(DEADCODE_VERSION) -test ./...); \
		findings=$$(printf '%s\n' "$$out" | grep -v '\.sql\.go:' | grep -v '^$$' || true); \
		if [ -n "$$findings" ]; then printf '%s\n' "$$findings"; echo "deadcode: unreachable code found" >&2; exit 1; fi

# References to the retired Next.js/Prisma stack and to wording from it, in
# non-test code. A hit is allowed only when scripts/oldrefs-allow.txt lists it
# as `path:matched text`, one per line.
OLDREFS_PATTERN := \bthe old\b|\bold (api|app|server|code|shared)\b|\bas in the old\b|\blike the old\b|old (server|code|app|route|reader|parser|helper|scheduler|proxy|checks?|actions?)|as before|Next\.js|Prisma|next-auth|Auth\.js|node-cron|\bpino\b|iconv|decimal\.js|React Email|JavaScript|Node errors
OLDREFS_PATHS := internal cmd web/src ':!*_test.go' ':!*.sql.go' ':!*/__tests__/*' ':!*.test.ts' ':!*.test.tsx' ':!web/src/platform/api/schema.d.ts' ':!web/openapi.json'

oldrefs:
	@set -e; \
	matches=$$(git grep -o -n -i -E '$(OLDREFS_PATTERN)' -- $(OLDREFS_PATHS) || test $$? -eq 1); \
	unlisted=$$(printf '%s\n' "$$matches" | awk -F: -v allow=scripts/oldrefs-allow.txt \
		'BEGIN { while ((getline line < allow) > 0) listed[line] = 1 } $$0 != "" && !(($$1 ":" $$3) in listed)'); \
	if [ -n "$$unlisted" ]; then printf '%s\n' "$$unlisted"; echo "oldrefs: remove the references above or list them in scripts/oldrefs-allow.txt" >&2; exit 1; fi
