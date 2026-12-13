# SQL conventions

SQL lives only in `internal/<domain>/store` (and in `migrations/`). Static
queries are compiled by `sqlc`; filters that depend on the request are built by
hand in the same package with positional parameters.

## A store package

```
internal/<domain>/store/
  sqlc.yaml        copy of internal/platform/cron/store/sqlc.yaml
  queries.sql      `-- name: FindThing :one` style queries
  db.go            generated
  models.go        generated (only the tables the queries use)
  queries.sql.go   generated
  store.go         hand-written: constructors, dynamic queries, mappers
```

`internal/platform/cron/store` is the reference. Copy its `sqlc.yaml` and adjust
the relative `schema` path only: it points at `migrations/`, so sqlc reads the
schema from the migrations themselves. The settings that matter:

- `sql_package: pgx/v5`; the generated `DBTX` is satisfied by
  `database.Querier`, so `store.New(db.Reader())`, `store.New(db.Writer())` and
  `store.New(tx)` inside `db.InTx` all work.
- `numeric` is `decimal.Decimal` (`*decimal.Decimal` when nullable).
- `timestamp` is `time.Time` (`*time.Time` when nullable). The columns have no
  time zone and hold UTC; the pools convert every value to UTC on write.
- Nullable columns are pointers (`emit_pointers_for_null_types`).
- Empty results are `[]T{}`, not `nil` (`emit_empty_slices`), so they encode
  as `[]`.

Quote identifiers exactly as the schema has them: `"User"`, `"createdAt"`.

## Commands

- `make generate` runs `sqlc generate` for every `sqlc.yaml` under `internal/`.
- `make migration NAME=add_meter_notes` creates an empty goose migration in
  `migrations/`. Write the SQL between the annotations, then run
  `make generate`.

## Reads and writes

Reads use `db.Reader()`. Writes, reads that follow a write in the same use
case, and everything inside `db.InTx` use the writer.
