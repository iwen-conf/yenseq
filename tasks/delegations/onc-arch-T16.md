# ONC-Arch T16 — Teardown GORM/SQLite + zap everywhere + full regression

> Step 16 of 16 — the finisher. Removes the now-unused GORM/SQLite stack, completes the
> zap logging migration, makes viper the sole config path, and runs a full regression +
> doc update. Depends on T15.

## Goal

Leave cloudpsi's backend as a clean ONC-shaped, pgx/Postgres/casbin/redis/zap/viper
application with no GORM/SQLite residue, all tests green, and the architecture documented.

## Scope of THIS task (T16 only)

1. **Remove GORM + SQLite**:
   - Delete `internal/infrastructure/gateways/persistence/sqlite/**` (connect, schema,
     scope_resolver if still there, the GORM repo impls) — everything should already be
     superseded by pgx (T11–T13). Confirm nothing imports it first.
   - Remove `ProvideDB` (GORM) and any `*gorm.DB` plumbing from `wire`. Postgres pool is
     the only DB handle.
   - Drop `gorm.io/gorm`, `gorm.io/driver/postgres`, `glebarez/sqlite` (and transitive
     SQLite deps) from go.mod; run tidy; include go.mod/go.sum diff.
   - `grep -rn "gorm.io\|glebarez\|sqlite" backend/` must return nothing (except maybe a
     historical migration comment — clean those too).
   - The old `postgres_migrate_test.go` (GORM-on-PG) is obsolete — replace with a pgx
     migration test or delete, documenting why.
2. **Complete zap logging**: replace remaining stdlib `log.Printf`/`log.Fatalf` across
   `wire`, `cmd/server`, and anywhere else with the `support/logger` Contract instance
   (established in T5). Keep log levels/messages sensible. `cmd/server/main.go` may keep
   a minimal `log.Fatalf` only for the pre-logger bootstrap failure path if unavoidable —
   document any such exception.
3. **viper-only config**: ensure no `pelletier/go-toml` direct usage remains if viper
   covers it; drop the dep if unused. One config path (`configs.Load`).
4. **lzc-manifest / deploy**: update `lzc-manifest.yml` (and any deploy config) so the
   Lazycat package provisions/points at Postgres + (optional) redis instead of the
   SQLite file. Preserve the existing permanent-storage intent (DB data must persist).
   Do NOT break the Lazycat file-picker/inject flows. If provisioning Postgres on
   Lazycat needs a decision you can't make, implement the app side and flag the deploy
   piece as an Open Question.
5. **Full regression**: `go build ./...`, `go vet ./...`, `go test ./...` all green. If a
   local/ephemeral Postgres is available, run the full suite against it (most repo/usecase
   tests are `POSTGRES_DSN`-gated after T11–T13) and paste results; otherwise clearly
   state which coverage is gated and run everything that isn't.
6. **Document**: update `backend/CLAUDE.md` (and the project `docs/` architecture notes if
   present) to describe the final ONC-aligned layout: `cmd/server`, `internal/{wire,
   bootstrap,constants,configs?,domain/{entities,repositories,services,events,filters},
   infrastructure/{support/{logger,security,scopes,cache,authorization},gateways/
   persistence/postgres},interface/restful,usecase/<feature>}`. Note the stack:
   pgx/Postgres, casbin, redis, zap, viper.

## Inputs

- The whole post-T15 backend tree. ONC as the reference end-state.
- `go.mod`, `lzc-manifest.yml`, `backend/CLAUDE.md`, `.env.example`.

## Constraints

- Deliver a unified diff patch (`a/ b/`), incl. go.mod/go.sum and docs. No tree edits.
- Removal only of things proven unused — grep before deleting. Don't drop a dep that's
  still referenced. Keep behavior identical (this is cleanup, not feature change).
- Don't touch frontend code. Real `file:line`. English tool interaction.

## Acceptance criteria / output contract

- `grep -rn "gorm.io\|glebarez\|sqlite"` over `backend/` returns nothing (code).
- No stdlib `log.` calls remain except any documented bootstrap-path exception.
- go.mod has pgx/casbin/go-redis/zap/viper and NOT gorm/sqlite.
- From `backend/`: `go build ./...` && `go vet ./...` && `go test ./...` green — paste
  full output, stating Postgres-gated coverage.
- `backend/CLAUDE.md` updated with the final architecture map.
- `lzc-manifest.yml` updated for Postgres (+ optional redis), persistence intent intact.
- "Open Questions": any Lazycat Postgres-provisioning decision; any dep that couldn't be
  removed; any test converted/deleted.
- Submit from RUNNING (heartbeat) to trigger review.
