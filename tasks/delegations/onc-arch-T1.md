# ONC-Arch T1 — Move entrypoint to cmd/server + create internal/wire package

> Part 1 of a 16-step backend refactor that makes cloudpsi's backend mirror the
> ONC project's architecture (`/Users/iluwen/Documents/Code/HBuilder/ONC/backend`).
> This step is **pure structural relocation**. No business logic changes. The tech
> stack stays GORM + SQLite for now (the stack swap happens in later steps T10–T16).
> Every step must keep the project compiling and green.

## Goal

Relocate the backend entrypoint into `backend/cmd/server/main.go` (following ONC's
`mainDeps` + `run()` graceful-shutdown pattern) and move all dependency-injection
code out of the root `package main` files into a new `backend/internal/wire`
package (`package wire`), deleting the root `main.go` and `wire.go`. Project must
build, vet, and test green afterward.

## Background

Current state (cloudpsi backend, module `cloudpsi-backend`):
- `backend/main.go` — `package main`, ~12 lines. Calls `BuildApplication()` then `app.Run()`.
- `backend/wire.go` — `package main`, ~1123 lines. Hand-rolled DI: `loadConfig`,
  `AppConfig`, `loadConfigFromToml`, `Application` struct, `ProvideDB`,
  `ProvideTokenManager`, `ProvideOIDCManager`, `Repos` struct, `ProvideRepositories`,
  `BuildApplication`, `seedSupplyChainData`, `backfillLegacyProductCategories`,
  the `(a *Application) Run()` method, plus helpers (`firstNonEmpty`, `splitAndTrim`,
  `ensureJWTSecret`, `resolveUploadDir`, `parseInt64WithDefault`, etc.).
- `backend/wire_test.go` — `package main`, tests against the above.

Target reference (ONC backend, module `onc`):
- `cmd/server/main.go` (`package main`) — the sole entry. It builds a `mainDeps`
  struct (factory `defaultMainDeps`), and `run(deps)` does: load config → create a
  30s timeout context → `wire.NewApplication(ctx, cfg)` → launch `app.Start()` in a
  goroutine → `signal.Notify(SIGINT, SIGTERM)` → on signal call `app.Stop()`.
  See `/Users/iluwen/Documents/Code/HBuilder/ONC/backend/cmd/server/main.go`.
- `internal/wire/app.go` (`package wire`) — defines the `Application` struct and
  `NewApplication(ctx, cfg) (*Application, error)`, plus `Start()`, `Stop()`,
  `HealthCheck(ctx)` methods. `Start()` = `ListenAndServe` (ignoring
  `http.ErrServerClosed`); `Stop()` = `Server.Shutdown` with a 5s timeout + close DB.
  See `/Users/iluwen/Documents/Code/HBuilder/ONC/backend/internal/wire/app.go`.

## Scope of THIS task (T1 only)

1. Create `backend/internal/wire/` as `package wire`. Move ALL the DI code currently
   in `backend/wire.go` into this package. For T1 you MAY keep it in a single file
   (e.g. `internal/wire/wire.go`); a later task (T2) will split it into
   `app.go / dependencies.go / repositories.go / usecases.go / controllers.go /
   seeds_data.go`. Do NOT split now — minimize churn.
2. Rename the public constructor `BuildApplication()` → `NewApplication()` to match
   ONC. Keep its current signature behavior, but it is acceptable to keep it
   parameterless if config is still loaded inside (config extraction to a `configs`
   package is a later task, T3). Prefer the smallest change that compiles: keep
   `loadConfig()` where it is (now inside `package wire`) and have `NewApplication()`
   call it, OR keep `NewApplication()` parameterless. Document whichever you choose.
3. Split the current `(a *Application) Run()` into ONC-style `Start()` + `Stop()`
   methods on `*Application` (Start = serve, Stop = graceful shutdown). Preserve the
   existing behavior: SIGINT/SIGTERM handling, 5s shutdown timeout. The signal-wait
   loop itself moves into `cmd/server/main.go`'s `run()` (as in ONC), NOT inside the
   wire package.
4. Create `backend/cmd/server/main.go` (`package main`) mirroring ONC's
   `mainDeps`/`defaultMainDeps`/`run`/`main` structure, wired to
   `cloudpsi-backend/internal/wire`.
5. Delete the old `backend/main.go` and `backend/wire.go`.
6. Move `backend/wire_test.go` into `internal/wire/` as `package wire` and fix it to
   reference the relocated symbols (e.g. `BuildApplication` → `NewApplication`). If a
   test asserts package-main-only behavior, adapt it; do not delete coverage.

## Inputs

- Source files: `backend/main.go`, `backend/wire.go`, `backend/wire_test.go` (read in full).
- ONC reference (read-only, for the pattern): `cmd/server/main.go`,
  `internal/wire/app.go`, `internal/wire/dependencies.go` under
  `/Users/iluwen/Documents/Code/HBuilder/ONC/backend/`.
- Module path is `cloudpsi-backend` (see `backend/go.mod`); the new import is
  `cloudpsi-backend/internal/wire`.

## Constraints

- **Deliver a unified diff patch** with `a/ b/` prefixes (git-style). Do NOT modify
  the working tree directly. Include new-file and deleted-file hunks.
- **Pure relocation** — zero business-logic change. Do not touch any
  `internal/domain`, `internal/usecase`, `internal/interfaces`, or
  `internal/infrastructure` code except where an import path or a symbol rename
  (`BuildApplication` → `NewApplication`) forces a mechanical edit. List any such
  forced edits explicitly.
- Keep GORM + SQLite exactly as-is. Do NOT introduce pgx, Postgres, viper, zap,
  casbin, or redis in this task.
- Do not touch the frontend (`ui/`, `front/`, `src-vue`) or any non-backend file.
- Base every claim on the actual repo code at real `file:line`. Do not infer from
  conversation.
- Interact with your tools/runtime in English.

## Acceptance criteria / output contract

- `backend/cmd/server/main.go` exists (`package main`) and is the only `func main()`.
- `backend/internal/wire/` exists (`package wire`) and contains the relocated DI code.
- `backend/main.go` and `backend/wire.go` no longer exist.
- From `backend/`: `go build ./...` AND `go vet ./...` AND `go test ./...` all pass.
  Paste the exact command output in a "Verification Notes" section at the end of the
  result. (If a pre-existing test is already failing on the current tree unrelated to
  this change, note it explicitly rather than silently skipping.)
- The HTTP server still starts, serves, and shuts down gracefully on SIGINT/SIGTERM
  (behavior-equivalent to the current `Application.Run()`).
- End the result with **Open Questions** (anything ambiguous you resolved by choice,
  e.g. whether `NewApplication` stayed parameterless) so the reviewer can confirm.
- Submit from a RUNNING state (with heartbeat) so a review-task is triggered.
