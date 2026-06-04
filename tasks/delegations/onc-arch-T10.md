# ONC-Arch T10 — Postgres pgxpool connection + versioned SQL migrations

> Step 10 of 16 — FIRST stack-swap step. Risk rises here. This task ADDS the Postgres
> connection + migration machinery ALONGSIDE the existing GORM/SQLite (they coexist;
> nothing is removed yet). Repos are still GORM in this task. Project stays green.
> Depends on T9 (project is now ONC-shaped).

## Goal

Create ONC's Postgres infrastructure: a `pgxpool`-based connection package and a
file-ordered versioned SQL migration runner, plus generate the `migrations/up|down`
SQL from cloudpsi's current schema. Wire config for Postgres DSN via viper. SQLite must
keep working as the default for now (dual-stack transition).

## Background — ONC reference

- `internal/infrastructure/gateways/persistence/postgres/connect.go` — `ConnectConfig`
  struct + `Connect(ctx, cfg) (*pgxpool.Pool, error)` building a `host=... port=...`
  DSN with pool tuning, plus `Close(pool)`.
- `internal/infrastructure/gateways/persistence/postgres/migrate.go` — `ApplyMigrations(
  ctx, pool, dir, direction)` with `MigrationDirection` = `up|down`, ordering by
  filename prefix (`000001_*.up.sql`). It tracks applied migrations in a table.
- `migrations/up/000NNN_*.up.sql` + `migrations/down/*.down.sql` — hand-written DDL with
  a leading comment block documenting columns.
- `internal/wire/app.go` calls `postgres.Connect` then `postgres.ApplyMigrations(ctx,
  pool, "migrations", postgres.MigrationUp)`.

## cloudpsi current state

- Schema is created by GORM AutoMigrate-style code in
  `internal/infrastructure/gateways/persistence/sqlite/schema.go` (`InitSchema(db)`),
  driven by the 40 entities in `internal/domain/entities/`.
- `go.mod` already has `github.com/jackc/pgx/v5`? CHECK: cloudpsi go.mod has
  `gorm.io/driver/postgres` but NOT raw `jackc/pgx/v5`. You MUST add `jackc/pgx/v5`
  (and `pgxpool`) — include go.mod/go.sum diff.
- A `postgres_migrate_test.go` already exists under the sqlite dir testing GORM-on-
  Postgres via `POSTGRES_DSN` — useful to confirm the entities map cleanly to PG types.

## Scope of THIS task (T10 only)

1. Create `internal/infrastructure/gateways/persistence/postgres/connect.go` mirroring
   ONC's `ConnectConfig` + `Connect` + `Close`, using `pgxpool`. Add `jackc/pgx/v5` to
   go.mod.
2. Create `.../postgres/migrate.go` mirroring ONC's `ApplyMigrations` +
   `MigrationDirection` + a `schema_migrations` tracking table + filename ordering.
3. Generate the initial migration set under
   `internal/infrastructure/gateways/persistence/postgres/migrations/up/` and
   `.../down/` (match ONC's `migrations/` placement — ONC keeps it at backend root
   `migrations/`, but its `DefaultMigrationsDir` const points under the postgres
   package; FOLLOW ONC's actual `DefaultMigrationsDir` path and document the chosen
   location). Translate cloudpsi's entity schema (from `schema.go` + the 40 entities)
   into hand-written Postgres DDL:
   - one `000NNN_create_<table>.up.sql` per logical table (or a sensibly grouped set),
     with a matching `.down.sql`.
   - Use Postgres types (UUID/TEXT/VARCHAR/BIGINT/TIMESTAMPTZ/BOOLEAN/JSONB). Money
     stays `*_cents BIGINT`. JSON columns (e.g. workflow `BodyJSON`, `JSONValue`,
     `StringList`) → `JSONB`. Timestamps → `TIMESTAMPTZ`.
   - Preserve every column, PK, FK, unique constraint, and index implied by the GORM
     tags/entities. Cross-check against `postgres_migrate_test.go` expectations.
4. Extend `configs` (from T3) with Postgres fields (`Database.Host/Port/User/Password/
   Name/MaxConns/MinConns/...`) bound via viper + env (e.g. `POSTGRES_DSN` or discrete
   `DB_*` vars; also honor the existing `POSTGRES_DSN` used by the test). Keep
   `Database.SQLiteDSN` too — both coexist.
5. Wire a SELECTOR in `package wire`: if Postgres config is present, `Connect` the pool
   and `ApplyMigrations`; otherwise keep the current SQLite path. **Do NOT remove the
   SQLite path.** Repos remain GORM in this task — the pool is connected and migrated
   but repo impls are swapped in T11–T13. It's acceptable for the pgx pool to be
   constructed and health-checked but not yet consumed by repos; guard it so a missing
   Postgres config doesn't break SQLite-default startup. Document this transitional wiring.
6. Update `.env.example` and `lzc-manifest.yml` with Postgres connection vars (mirror
   how ONC's `.env.example` documents DB_*). Do NOT hardcode secrets.

## Inputs

- ONC: `postgres/{connect,migrate}.go`, `migrations/up|down/*.sql`, `wire/app.go`.
- cloudpsi: `gateways/persistence/sqlite/schema.go`, all `domain/entities/*.go`,
  `sqlite/postgres_migrate_test.go`, `configs/*` (post-T3), `.env.example`,
  root `lzc-manifest.yml`.

## Constraints

- Deliver a unified diff patch (`a/ b/`), incl. go.mod/go.sum and all new SQL files.
  No working-tree edits.
- **Additive only**: SQLite remains the working default. Do not delete GORM, do not
  swap repos, do not remove `schema.go`. (Those are T11–T16.)
- The generated DDL must faithfully represent the current entities — a reviewer will
  diff columns against the entity structs. Note any type judgment calls.
- Don't touch frontend. Real `file:line`. English tool interaction.

## Acceptance criteria / output contract

- `postgres/connect.go` + `postgres/migrate.go` exist; `jackc/pgx/v5` in go.mod.
- A complete `migrations/up` + `migrations/down` set covering all current tables.
- `configs` carries Postgres fields via viper/env; SQLite config still present.
- `wire` connects+migrates Postgres when configured, else uses SQLite (unchanged default).
- From `backend/`: `go build ./...` && `go vet ./...` && `go test ./...` green — paste output.
  If `POSTGRES_DSN` is unset, the PG-specific test may skip; note that. If you can run a
  local/ephemeral Postgres, run `ApplyMigrations` against it and paste the result.
- A table mapping each entity/table → its migration file.
- "Open Questions": migrations dir location, DSN env var naming, any DDL type calls.
- Submit from RUNNING (heartbeat) to trigger review.
