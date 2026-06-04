# ONC-Arch T2 — Split internal/wire into ONC layered files

> Step 2 of 16. Pure in-package reorganization. No logic change. Tech stack stays
> GORM + SQLite. Project must stay compiling and green.
> Depends on T1 (entrypoint already moved to `cmd/server`, DI already in
> `internal/wire` as a single file).

## Goal

Split the single `internal/wire` file produced by T1 into ONC's layered file set,
keeping `package wire` and changing zero behavior.

## Background

ONC organizes its `internal/wire` package (read for the pattern, do not copy verbatim —
the providers differ) at `/Users/iluwen/Documents/Code/HBuilder/ONC/backend/internal/wire/`:
- `app.go` — `Application` struct + `NewApplication` + `Start`/`Stop`/`HealthCheck`.
- `dependencies.go` — an `applicationDeps` struct of function fields + `defaultApplicationDeps()`
  (seam for test doubles), plus small helpers like `newCacheService`.
- `repositories.go` — a `repositorySet` struct + `newRepositorySet(pool)`.
- `usecases.go` — a `usecaseSet` struct + `newUsecaseSet(...)`.
- `controllers.go` — `newControllers(...)` + authz/email/upload sub-constructors.
- `seeds_data.go` — runtime seed data (roles, demo records).

cloudpsi's DI (now in `internal/wire` after T1) currently has these natural seams,
found in the original `backend/wire.go`:
- `Application` struct + `NewApplication` (was `BuildApplication`) + `Start`/`Stop` → `app.go`
- `Repos` struct + `ProvideRepositories(db)` → `repositories.go`
- the big block constructing usecase services (`piUC.NewService`, `soUC.NewService`,
  workflow engine + `WithCallbacks`, the `WithWorkflowEngine`/`WithShipmentService`
  wiring) → `usecases.go`
- `controllers.NewControllers(...)` call + `ProvideTokenManager`/`ProvideOIDCManager`/
  `ProvideLiveSyncBus`/`ProvideDB` → `controllers.go` (or a `dependencies.go` for the
  Provide* infra constructors — your call, document it)
- `seedSupplyChainData` + `backfillLegacyProductCategories` → `seeds_data.go`

## Scope of THIS task (T2 only)

1. Split the single wire file into: `app.go`, `dependencies.go`, `repositories.go`,
   `usecases.go`, `controllers.go`, `seeds_data.go` — all `package wire`.
2. Group symbols by the mapping above. Keep all functions/structs/methods byte-for-byte
   identical except for being moved between files in the same package. Move helper
   funcs (`firstNonEmpty`, `splitAndTrim`, `ensureJWTSecret`, `resolveUploadDir`,
   `parseInt64WithDefault`, `parseDurationWithDefault`, `maxInt64`, `maxDuration`,
   `stringPtr`, `slugifyCategoryCode`, `ensureLegacyRootProductCategory`) to whichever
   file uses them; if shared, a small `helpers.go` is acceptable.
3. Do NOT introduce the `applicationDeps` test-seam abstraction in this task (that is a
   larger behavioral shape; keep it out unless trivially mechanical). Goal is file
   organization only.
4. Keep `loadConfig`/`AppConfig`/`loadConfigFromToml` where they are for now (config
   package extraction is T3) — but if they don't fit any of the six files cleanly, a
   `config.go` within `package wire` is acceptable as a temporary home.

## Inputs

- The post-T1 `internal/wire` file(s).
- ONC reference: `internal/wire/{app,dependencies,repositories,usecases,controllers,seeds_data}.go`.

## Constraints

- Deliver a unified diff patch (`a/ b/` prefixes). Do not modify the working tree.
- Same package (`wire`), so NO import changes outside the package should be needed.
  If any are, list them — they indicate an accidental behavior change to avoid.
- Pure file reorganization, zero logic change. Keep GORM + SQLite. No new deps.
- Don't touch frontend or anything outside `backend/internal/wire`.
- Base claims on actual code at real `file:line`. Interact with tools in English.

## Acceptance criteria / output contract

- The six ONC-named files exist under `internal/wire/`, each `package wire`.
- The original single wire file is gone (its content fully distributed).
- From `backend/`: `go build ./...` && `go vet ./...` && `go test ./...` all green —
  paste output in "Verification Notes".
- A short table in the result mapping each moved symbol → its new file.
- "Open Questions" for any judgment calls (e.g. where `loadConfig` landed).
- Submit from a RUNNING state (heartbeat) to trigger review.
