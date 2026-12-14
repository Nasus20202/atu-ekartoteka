# Capability: Code Style

## Purpose

Defines the code authoring conventions for the Go server and the TypeScript SPA. These rules exist to keep the codebase consistent, readable, and maintainable regardless of who writes a given piece of code. Where a rule is enforced by a test (`internal/archtest`) or a lint rule, the scenario says so.

---

## Requirements

### Requirement: Language

All code, comments, and commit messages SHALL be written in English. User-facing content (UI labels, error messages, email copy) SHALL be written in Polish, and the server's error messages SHALL be in English so the SPA can translate them.

#### Scenario: New source file

- **GIVEN** a developer adds a new source file
- **WHEN** they write code, variable names, and comments
- **THEN** all identifiers and comments are in English; any string literal shown to the user is in Polish

#### Scenario: Server error message

- **GIVEN** a use case returns a failure to the client
- **WHEN** the message is written
- **THEN** it is in English, and the SPA maps the error code to a Polish message in `web/src/platform/api/error-messages.ts`

---

### Requirement: TypeScript strictness

The SPA SHALL use TypeScript in strict mode with no implicit `any`.

#### Scenario: Type errors

- **GIVEN** any TypeScript source file
- **WHEN** `pnpm tsc` runs
- **THEN** it exits with zero errors; type assertions (`as`) are only used when the type system cannot infer correctly and the cast is safe

#### Scenario: Explicit `any` in tests

- **GIVEN** a test file under `__tests__/` or matching `*.test.ts(x)`
- **WHEN** a mock requires `any` to satisfy the type checker
- **THEN** `any` is permitted; `@typescript-eslint/no-explicit-any` is disabled for test files

---

### Requirement: File size limit

No source file SHALL exceed 200 lines. Generated code and tests are excepted.

#### Scenario: Go file grows beyond 200 lines

- **GIVEN** a Go source file approaching 200 lines
- **WHEN** `go test ./internal/archtest` runs
- **THEN** the file-length test fails for a non-generated, non-test file over the limit, and the file is split before the new logic is added

#### Scenario: TypeScript file grows beyond 200 lines

- **GIVEN** a non-test TypeScript file under `web/src/`
- **WHEN** ESLint runs
- **THEN** `max-lines` reports it, counting code lines only (blank lines and comments excluded), and the file is split into focused modules

---

### Requirement: No magic values

Constants and enum members SHALL be used instead of inline literal strings or numbers that carry domain meaning.

#### Scenario: Domain string used in logic

- **GIVEN** a value like a role name, account status, or route path that appears in conditional logic
- **WHEN** a developer writes or reviews the code
- **THEN** the value is referenced via a named constant or enum (for example the Go constants in `internal/auth`, or a named constant in the SPA)

---

### Requirement: Import style

Web imports SHALL use the `@/` path alias. Relative imports (`../`, `./`) SHALL NOT be used in `web/` outside `e2e/`. Go imports SHALL be grouped as gofmt and goimports write them.

#### Scenario: Importing a shared utility in the SPA

- **GIVEN** a file at `web/src/components/users/admin-users-section.tsx` that needs a utility from `web/src/lib/shared/utils`
- **WHEN** the developer writes the import
- **THEN** they write `import { ... } from '@/lib/shared/utils'`; a relative import is a lint error

#### Scenario: Import order

- **GIVEN** a TypeScript file with multiple import statements
- **WHEN** ESLint runs
- **THEN** `simple-import-sort` enforces alphabetical order within each group; violations are auto-fixed on pre-commit

---

### Requirement: No unused code

Unused imports, variables, functions, and exported symbols SHALL be removed. Code that is no longer used SHALL NOT be kept commented out.

#### Scenario: Unused import

- **GIVEN** an import that is no longer referenced in a TypeScript file
- **WHEN** ESLint runs
- **THEN** `unused-imports` reports and auto-removes it; the commit is blocked if unfixable unused imports remain

#### Scenario: Dead feature code

- **GIVEN** a feature or utility that is no longer used anywhere
- **WHEN** a developer identifies it during review or refactoring
- **THEN** it is deleted rather than commented out or left in place

---

### Requirement: No duplicate imports

Multiple imports from the same module SHALL be merged into a single import statement.

#### Scenario: Duplicate module import

- **GIVEN** two `import` statements referencing the same module path in a TypeScript file
- **WHEN** ESLint runs
- **THEN** `import/no-duplicates` reports an error; they are merged before commit

---

### Requirement: Naming conventions

Identifiers SHALL follow the conventions of their language: exported Go identifiers in PascalCase and unexported ones in camelCase; TypeScript components, interfaces and types in PascalCase; SPA component files in kebab-case.

#### Scenario: Go identifiers

- **GIVEN** a Go type, function or variable
- **WHEN** a developer names it
- **THEN** exported names use PascalCase (for example `AccountStatus`, `ClaimRun`), unexported names use camelCase, and the package name is a short lowercase word

#### Scenario: Component and type names

- **GIVEN** a React component, interface, type alias, or enum definition in the SPA
- **WHEN** a developer names it
- **THEN** it uses PascalCase (e.g., `UserCard`, `AccountStatus`), and the file is named in kebab-case (e.g., `user-card.tsx`)

#### Scenario: Variables, functions, and properties

- **GIVEN** a variable, function, or object property in the SPA
- **WHEN** a developer names it
- **THEN** it uses camelCase (e.g., `mustChangePassword`, `buildProviders`)

---

### Requirement: No documentation noise

Source files SHALL not contain comments that merely restate what the code does.

#### Scenario: Obvious comment

- **GIVEN** a function or block of code whose purpose is self-evident from its name and structure
- **WHEN** a developer considers adding a comment
- **THEN** the comment is omitted; comments are reserved for non-obvious decisions, external constraints, or intentional workarounds

---

### Requirement: Named DTOs at the JSON boundary

Data returned by the JSON API SHALL be mapped to named DTO types before it is encoded, so the response shape is a deliberate contract and not a raw database record.

#### Scenario: Handler returns domain data

- **WHEN** an `httpapi` handler returns user, apartment, charge, payment, or similar domain data
- **THEN** the data is mapped through a named DTO (in the domain root `dto.go` or the store mapper) before the handler encodes it
- **AND** the handler does not expose raw `store` row types as the response contract

#### Scenario: Response schema documented

- **GIVEN** a DTO returned by a route
- **WHEN** `make openapi` runs
- **THEN** the DTO appears as a named schema in `web/openapi.json`, which the SPA types are generated from

#### Scenario: Money on the server

- **WHEN** the server computes or stores a monetary amount
- **THEN** it uses `shopspring/decimal`, not floating-point numbers

---

### Requirement: Domain slices

The Go server SHALL be organised as slices `internal/<domain>/`. Each slice SHALL hold its domain root (models, rules, constants and DTOs) and, where it needs them, the sub-packages `parse`, `validate`, `store`, `usecase`, `httpapi` and `gateway`. Infrastructure SHALL live in `internal/platform/` and pure code shared across domains in `internal/shared/`.

#### Directory structure

```
internal/
  admin/ apartments/ auth/ charges/ dashboard/ dataimport/ hoa/ payments/
  privacy/ settings/ settlements/ users/ voting/      domain slices
    <domain>/         models, rules, constants, dto.go
    <domain>/parse    pure parsing (no platform imports)
    <domain>/validate pure checks
    <domain>/store    SQL (queries.sql, sqlc-generated code), mappers
    <domain>/usecase  business logic over typed arguments
    <domain>/httpapi  handlers: decode, one use case, encode
    <domain>/gateway  external services
  app/        wiring, router and the service seams
  archtest/   architecture tests (layer rules, file length, reader routing)
  platform/   clock config database email httpx logging migrate session
              swagger system telemetry webshell cron
  shared/     pure cross-domain code (cuid, dates, use-case results)
```

#### Scenario: New domain

- **GIVEN** a new domain is added
- **WHEN** it is created
- **THEN** it is a directory `internal/<domain>/` whose packages follow the layers above, and it is wired in `internal/app`

---

### Requirement: Layer matrix

A package SHALL import only the packages its layer allows. `internal/archtest` SHALL enforce the matrix, and a test failure SHALL block the build.

#### Scenario: Domain root imports a platform package

- **GIVEN** a domain root package (models, rules, DTOs)
- **WHEN** it imports a `platform` package other than `platform/clock`
- **THEN** `TestImportRules` fails with "a domain root imports nothing from platform except platform/clock"

#### Scenario: Use case imports the HTTP edge

- **GIVEN** a `usecase` package
- **WHEN** it imports `httpapi` of any domain or `platform/httpx`
- **THEN** the test fails; the handler owns the HTTP edge and the use case returns a typed result

#### Scenario: Store imports a use case

- **GIVEN** a `store` package
- **WHEN** it imports a domain `usecase` or another domain's `httpapi`
- **THEN** the test fails; stores import only domain roots, other stores and `platform/database`

#### Scenario: Shared code imports a domain

- **GIVEN** a package under `internal/shared/`
- **WHEN** it imports anything outside `internal/shared`
- **THEN** the test fails; shared code is pure

#### Scenario: Platform imports a domain

- **GIVEN** a package under `internal/platform/`
- **WHEN** it imports a domain package
- **THEN** the test fails; infrastructure does not know the domains

---

### Requirement: Database access through stores

Database access SHALL go through the `store` packages, which use sqlc-generated code from `store/queries.sql`. Only `store` packages and `internal/platform/database` SHALL import pgx.

#### Scenario: New read or write

- **GIVEN** a feature needs to read or write data
- **WHEN** a developer adds the query
- **THEN** it is a named statement in the domain's `store/queries.sql`, compiled by sqlc, and called through a store method; no SQL string is built in Go code

#### Scenario: pgx outside a store

- **GIVEN** a non-store package
- **WHEN** it imports `github.com/jackc/pgx/v5`
- **THEN** the layer test fails with "only store packages and platform/database import pgx"

#### Scenario: Reader and writer routing

- **GIVEN** a guarded read that a use case writes after, an authorization decision, a token lookup or a read inside a transaction
- **WHEN** the store function is called
- **THEN** it reads from the writer (`db.Writer()`), and `TestGuardedReadsUseTheWriter` fails if a guarded function is routed to a replica

---

### Requirement: Multi-statement writes run in a transaction

A write that takes more than one statement, or that reads before it writes, SHALL run through `db.InTx`; a transaction SHALL be skipped only for a single statement or for a flow that deliberately spans an external call.

#### Scenario: A read followed by a write

- **GIVEN** a store method that reads the current row and then upserts, such as `settings.Update`
- **WHEN** it is implemented or changed
- **THEN** the read and the write share one `db.InTx` closure, so a concurrent update cannot slip between them

#### Scenario: Several statements of one operation

- **GIVEN** an operation of two or more statements, such as the two deletes of `Voting.DeleteMeetingBallot` or the import run
- **WHEN** it is implemented or changed
- **THEN** it runs in one transaction and commits or rolls back as a whole

#### Scenario: No transaction when it is wrong

- **GIVEN** a single-statement write, or a flow that sends an e-mail between its statements, such as `auth/usecase/verification.go`
- **WHEN** it is implemented or changed
- **THEN** it stays outside `db.InTx`, and a comment says why

---

### Requirement: Read-your-writes cookie

A request that changes data SHALL make the client read from the writer for `READER_STICKY_WINDOW` through the signed `ekartoteka_writer_sticky` cookie, and the cookie SHALL be written with the response headers, so an answer with a body carries it as well.

#### Scenario: A write with a response body

- **GIVEN** a mutating request (POST, PUT, PATCH or DELETE) that answers 2xx
- **WHEN** the response has a body
- **THEN** it carries the sticky cookie, because the cookie is added at the first header write and not after the handler returned

#### Scenario: A refused request

- **GIVEN** a mutating request answered with a 4xx or 5xx status
- **WHEN** the response is sent
- **THEN** no sticky cookie is sent

#### Scenario: A POST that only reads

- **GIVEN** a route registered with `httpx.ReadOnly` (the sign-in, the session refresh, the sign-out, the browser telemetry, the import validation, the settlement preview and the voting notification)
- **WHEN** it answers 2xx
- **THEN** no sticky cookie is sent, so the client keeps reading from the replica

#### Scenario: The cookie is asserted through a real server

- **GIVEN** a test that asserts the cookie
- **WHEN** it makes the request
- **THEN** it goes through `httptest.NewServer`, because `httptest.ResponseRecorder` keeps the headers in memory and accepts a `Set-Cookie` written after the body

---

### Requirement: Use cases live in use-case packages

An `httpapi` handler SHALL stay thin: it decodes the request, calls one use case and encodes the result. The business logic SHALL live in `internal/<domain>/usecase/` as a plain function over typed arguments that returns a typed result which the handler maps to a status code.

#### Scenario: Handler with orchestration

- **GIVEN** a handler that hashes a password, checks for duplicates, writes, and notifies
- **WHEN** it is written or changed
- **THEN** the orchestration is in `internal/<domain>/usecase/` (for example `internal/auth/usecase`), and the handler keeps the decoding, the one use case call and the encoding

#### Scenario: Use case reports a failure

- **GIVEN** a use case whose call can fail
- **WHEN** it returns the failure
- **THEN** it returns a typed result with a failure kind that the handler maps to an HTTP status and the `{code, message, fields}` error shape

---

### Requirement: Conventional commits

All git commit messages SHALL follow the Conventional Commits specification.

#### Scenario: New feature commit

- **GIVEN** a commit that introduces new user-visible functionality
- **WHEN** the commit message is written
- **THEN** it starts with `feat:` followed by a concise present-tense description (e.g., `feat: add bulk user creation for unassigned apartments`)

#### Scenario: Bug fix commit

- **GIVEN** a commit that corrects incorrect behaviour
- **WHEN** the commit message is written
- **THEN** it starts with `fix:` (e.g., `fix: prevent redirect loop on change-password page`)

#### Scenario: Other commit types

- **GIVEN** a non-feature, non-fix commit
- **WHEN** the commit message is written
- **THEN** it uses one of: `refactor:`, `test:`, `chore:`, `docs:`, `style:`, `perf:`, `ci:`

---

### Requirement: Access predicate usage

Account status and role decisions SHALL go through the predicates in `internal/auth` (`IsApprovedStatus`, `IsApprovedAccount`, `IsAdminRole`, `IsApprovedAdmin`). Code outside `internal/auth` SHALL NOT compare a role or status against a literal.

#### Scenario: Direct admin comparison

- **GIVEN** a Go file outside `internal/auth`
- **WHEN** it compares a role with the `ADMIN` role constant
- **THEN** the comparison is replaced by `IsAdminRole` or `IsApprovedAdmin`, as a code review requirement

#### Scenario: Predicate modules

- **GIVEN** the `internal/auth` package
- **WHEN** it compares against the role and status constants
- **THEN** the comparison is allowed, so the rule has exactly one home

#### Scenario: New status

- **GIVEN** a new account status is added
- **WHEN** the predicates are updated
- **THEN** the status is denied by default until it is added to the allowlist helper

---

### Requirement: No raw SQL

Application code SHALL NOT build SQL strings. SQL belongs only in `store/queries.sql` files and in `migrations/`. sqlc type-checks every query against the schema.

#### Scenario: String-built query

- **GIVEN** a Go file outside `migrations/` and the `store` packages
- **WHEN** it passes a SQL string to the database
- **THEN** the change is rejected in review and the query is moved into the domain's `queries.sql`

#### Scenario: Query in queries.sql

- **GIVEN** a query written in `queries.sql`
- **WHEN** `make generate` runs
- **THEN** sqlc checks it against the schema and generates a typed Go method
