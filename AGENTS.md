# Agents Instructions

## Language & Communication

- **Code and commits**: Write all code, comments, and commit messages in English
- **Application language**: The application UI and user-facing content should be in Polish
- **Documentation**: Keep technical documentation in English

## Development Workflow

- **Commits**: Create a commit after every major feature implementation
- **Ask for approval**: Always ask for approval before completing a task and committing the final code
- **Feel free to ask**: If unsure about any requirement or implementation detail, ask for clarification
- **Breaking changes**: Always ask before making changes that modify existing behavior
- **Testing during development**: Verify that everything is working while implementing features
- **Business logic tests**: Write tests for all business logic - Go: `_test.go` next to the code, using testify (`require` for preconditions and fatal checks, `assert` for the checks themselves; enforced by testifylint and forbidigo in `make lint`); SPA: the `__tests__` folder next to the implementation files
- **End-to-end tests**: Write E2E tests for all user flows, put them in the `e2e` folder

## Specifications (OpenSpec)

`openspec/` is the source of truth for application behaviour and is kept in the repo.

- **Layout**: `openspec/config.yaml` - project context, rules and the specs index; `openspec/specs/<capability>/spec.md` - current specs; `openspec/changes/<change-name>/` - work in progress (`proposal.md`, `design.md`, `tasks.md`, `specs/<capability>/spec.md` deltas); `openspec/changes/archive/<YYYY-MM-DD>-<change-name>/` - completed changes.
- **Sync every change**: Any change to behaviour, API contracts, data model, tooling or conventions must be reflected in `openspec/` in the same piece of work. A task is not done while the code and the specs disagree.
- **Let the user choose the workflow**: Before implementing, ask whether to follow the full OpenSpec workflow or only sync the specs directly. Never decide this silently, and follow the user's choice for the rest of the task.
- **Full workflow**: use the `openspec-*` skills instead of driving the CLI by hand - `openspec-new-change` / `openspec-propose` / `openspec-ff-change` to create a change, `openspec-continue-change` / `openspec-apply-change` to build it, `openspec-verify-change` to check it, and `openspec-archive-change` / `openspec-bulk-archive-change` / `openspec-sync-specs` to finish it. They create `proposal.md`, `design.md`, `tasks.md` and the spec deltas, then implement, validate and archive so the main specs are updated. Use the full workflow when the user asks for it, or when the change is large, crosses capabilities, is contentious, or alters existing behaviour.
- **Direct sync only**: when the user opts out, edit the affected `openspec/specs/<capability>/spec.md` files as part of the change - no skill and no proposal/design/tasks artifacts or archive entry.
- **Skill version check**: the skills carry `metadata.generatedBy` and are written for a specific OpenSpec release. When the full workflow is chosen, compare it with `openspec --version`; if the installed CLI is newer, tell the user the skills are outdated and suggest running `openspec update` (or reinstalling the skills) before continuing.
- **Format**: `### Requirement:` with `SHALL`, followed by `#### Scenario:` blocks using `GIVEN` / `WHEN` / `THEN`. Reuse existing capability names and wording; ask before adding a new capability folder.
- **Reference**: read the affected spec before coding and keep examples, stories and commands in `openspec/config.yaml` consistent with the code.

## Documentation (`README.md` and `docs/`)

`README.md` and `docs/` are written for humans; `openspec/` is the agent-facing source of truth. Keep them in sync with the code in the same piece of work.

- **Sync every change**: A change to setup, environment variables (also update `.env.example` and `.env.docker.example`), Docker or deployment, scripts, the import (file formats, validation, options), the project layout, or conventions must update the affected page in `docs/`. A task is not done while the docs describe old behaviour.
- **Layout**: `docs/<topic>.md`, lowercase kebab-case names. Add a new page to the table in `README.md`.
- **Style**: Plain, accurate and useful to a person doing the task: steps, commands, real values. No filler, no marketing wording, no restating the code, and no pinned version numbers or details that go stale (point to `go.mod` / `package.json` instead). Verify claims against the code before writing them.
- **Not a spec copy**: Do not paste specs or `AGENTS.md` rules into the docs; link or summarise for a human reader.

## The stack

- **Server**: one Go binary (`cmd/ekartoteka`: `serve`, `migrate`, `routes`), packages under `internal/`, SQL in `migrations/` (goose) and `internal/<domain>/store/queries.sql` (sqlc). `make build` writes `bin/ekartoteka` and `bin/e2etool`.
- **SPA**: Vite + React 19 in `web/`, served by the Go binary from `web/dist`. Vite dev server: `pnpm dev`.
- **Old code**: the Next.js app and Prisma are gone. The old sources live outside this repository (read-only reference); do not recreate them here.

## Code Style & Quality

- **UI Framework**: Follow the shadcn/ui style guide for all UI components
- **Formatting**: gofmt for Go; Prettier for everything else
- **Linting**: `make lint` (golangci-lint v2) and `pnpm lint` must pass without errors
- **Documentation**: Do not add useless docs and comments
- **File size**: Files should not be bigger than 200 lines (generated code and tests excepted)
- **Testing**: Remember about unit/integration/E2E testing. Go tests use testify (`require` for preconditions, `assert` for checks) - no hand-written `t.Error`/`t.Fatal` calls; `testifylint` and `forbidigo` enforce this in `make lint`
- **Clean test output**: Read the `stderr` and `stdout` blocks of every test run, not just the pass/fail summary, and fix each warning as soon as it appears - React `act` and suspension warnings, jsdom "not implemented", Go test noise, unhandled rejections. Output that seems unrelated to the failing test is still a real defect or a test that models the browser incorrectly. Run the SPA suite non-interactively (`CI=1 pnpm test`) so the whole log is visible and nothing scrolls away.
- **Dependencies**: Don't add useless dependencies to the codebase
- **CLI tools**: Go CLI tools used by CI, the Makefile or scripts are declared in `tools/go.mod` and run with `go tool -modfile=tools/go.mod <name>`. Don't `go install` them in workflows or scripts, so their versions stay pinned and Renovate-tracked
- **Delete old code**: If something is unused, just delete it
- **Don't use magic numbers/strings**: Use types or constants instead
- **Database queries**: Do all filtering, sorting, pagination and aggregation in the SQL query (`store/queries.sql`), never by loading rows and filtering them in Go. The one exception: when SQL cannot express a grouping (such as by a field of a related record), combining database-grouped results in Go is allowed with the user's approval, so ask first
- **Reader/writer routing**: `db.Reader(ctx)` is only for display reads that tolerate a few seconds of replica lag. Use `db.Writer()` for every read that a use case writes after (import, settlement import, bulk assignment, registration), token and one-time-code lookups (vote confirmation, email verification, password reset), rate-limit and recent-attempt checks, uniqueness and existence checks before an insert, everything authorization-related (session account, role, status, `mustChangePassword`, ownership checks guarding a write), and everything inside a transaction. `internal/archtest` enforces this for the guarded functions; extend its list when you add one. After a successful mutating request the client is sticky to the writer for `READER_STICKY_WINDOW` (default 5s), so lists reflect writes immediately; a route whose handler writes nothing is registered with `httpx.ReadOnly`, so its answer does not make the client sticky; migrations always run on the writer.
- **Transactions**: a write that takes more than one statement, or that reads before it writes, runs through `db.InTx` (`settings.Update`, `Voting.DeleteMeetingBallot`, the import run), so it is atomic and a concurrent writer cannot slip between the steps. Wrap a new multi-step write by default; skip the transaction only for a single statement or for a flow that deliberately spans an external call (create a code, send the e-mail, delete the superseded codes), and say why in a comment.
- **No string-built SQL outside `queries.sql`**: sqlc type-checks every query against the schema; raw SQL belongs only in `migrations/` and the `store` SQL files

## Go layering

- **Slices**: `internal/<domain>/` with sub-packages: root (models, rules, constants, DTOs), `parse`/`validate` (pure parsing and checks), `store` (SQL, sqlc-generated code, mappers), `usecase` (entry points returning a typed result), `httpapi` (handlers: decode, one use case, encode), `gateway` (external services). `internal/platform/` holds infrastructure, `internal/shared/` pure cross-domain code; both are not slices.
- **Layer matrix**: a package imports only what its layer allows (see `docs/architecture.md`, Domain slices). Models and rules never import stores, use cases or the database; stores never import use cases; `httpapi` never imports another domain's `httpapi`. `internal/archtest` enforces all of it - when a rule blocks an import, move the code to the layer it belongs to.
- **pgx boundary**: only `store` packages and `internal/platform/database` import pgx.
- **Use cases**: an `httpapi` handler does the decoding, one use case call and the encoding. Business logic lives in `internal/<domain>/usecase/` as a plain function over typed arguments that returns a typed result the handler maps to a status code.

## Components (SPA)

- **Location**: Feature components live in `web/src/components/<feature>/`; `web/src/components/ui/` contains shadcn/ui primitives only (no feature logic, no data fetching).
- **Naming**: One component per file, `kebab-case.tsx`, named export (`export function UserCard`).
- **Props**: Declare a local `interface Props` (or `<ComponentName>Props`). Don't use `React.FC`, `defaultProps`, or untyped prop spreading.
- **Size**: Split components that grow past ~200 lines into smaller parts or move logic into a hook/helper.
- **Classes**: Use `cn()` for conditional classes; don't build class strings by hand.
- **Animation**: Reuse the shared utilities from `tailwind.config.ts` / `globals.css` (`animate-fade-in`, `animate-slide-in-top`, `animate-slide-in-bottom`, `animate-slide-out-top`, `animate-scale-in`, `animate-view-switch`). Gate animations with `motion-safe:` and disable them with `motion-reduce:animate-none`. `Alert` animates in via `data-state="open"`; when a message must also animate out, use `AnimatedAlert` and let it unmount itself instead of conditionally unmounting the alert.
- **View changes**: Every change of what a screen shows must be animated, never swapped abruptly: a list/table/card switch, a mode that replaces content (such as the HOA reorder table), tabs, results that appear after an action, and loading content that replaces a skeleton (give the element a `key` when the same screen shows different content for another URL parameter). Wrap the swapped content in the view-transition primitive, keyed by the view, or use a primitive that already animates (`TabsContent`, `CollapsibleContent`). A new view switch gets a test that the animated wrapper is present.
- **Copy**: UI text in Polish, code, comments and tests in English.

## Hooks

- **Location**: `use-<name>.ts` with a named `use<Name>` export. App-wide hooks go in `web/src/hooks/`; feature-specific hooks are co-located with their components.
- **Responsibility**: Hooks own state, effects, data fetching, and derived values; components own markup. Don't duplicate fetching/state logic across components - extract it into a hook.
- **Client reads**: Data a client component fetches itself (search, paging, pickers, config) uses TanStack Query with `QUERY_OPTIONS` and `fetchJson` from `web/src/platform/api`; don't hand-write fetch/`useEffect` state.
- **API**: Return a typed object (or `as const` tuple) with named fields; avoid positional boolean flags and hidden side effects.
- **Tests**: Every hook has `__tests__/use-<name>.test.ts` next to it; component tests use `__tests__/<component>.test.tsx`; user flows go in `e2e/`.

## Security & Access Management

- **Authorization source of truth**: Roles and account status are resolved from the database on every check. The session token carries only the account ID; never add a role, status, flag or permission to it.
- **Access predicates**: Never compare a role or status against a literal - use the access helpers in `internal/auth`. A new status is denied by default; extend the allowlist helper explicitly.
- **Route policy**: Every route is registered with `Public`, `User` or `Admin` in `internal/app/router.go`; the router refuses an unregistered route, and a test lists every route with its policy (`bin/ekartoteka routes`), so an unguarded endpoint fails the build.
- **Tenant scoping**: Derive the owner from the session, never from a request param or body. Scope every query/mutation to the caller's own apartments (or the admin-only path); never fetch by a client-supplied id without an ownership check.
- **Forced password change**: `mustChangePassword` is read from the database on every signed-in request, never from the token. The page guard chain lives in the router; extend it deliberately and keep prefix matching segment-aware.
- **Secrets**: Keep secrets server-side in `process.env` only - never client components, logs, error responses, fixtures or committed files. Never commit `.env`; document new variables in `.env.example`.
- **Passwords and tokens**: Hash passwords with bcrypt and enforce the password rules. Reset and verification tokens are single-use, expiring and consumed in the same transaction; auto-login grants are short-lived, email-bound and compared in constant time.
- **Email identity**: Normalise with `NormalizeEmail` on every write and lookup - an address is one identity regardless of case or surrounding whitespace.
- **Bot protection**: Verify Turnstile server-side on registration, login and password reset; fail closed on missing tokens or verification errors.
- **Security headers**: the router sets CSP/HSTS on every response. Don't loosen them (no `unsafe-eval` in production, no new external origins) without a security review.
- **Inputs and errors**: Validate request bodies before use; return English messages (the SPA translates them to Polish in `web/src/platform/api/error-messages.ts`) that don't reveal whether an email exists or which credential was wrong; log denials and failures through the logger, identifying people by account ID and never by e-mail address, name, password, token or IP address; log errors as `{ error }` so the serializer reduces them.
- **Spec sync**: Behaviour changes to access control must be reflected in `openspec/specs/authentication` and covered by route or page tests.

## Best Practices

- Test incrementally as you build
- Maintain consistency with existing code patterns
- Prioritize user experience and accessibility
- Keep components modular and reusable
- Follow conventional commit message rules
