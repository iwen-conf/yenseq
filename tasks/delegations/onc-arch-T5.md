# ONC-Arch T5 — Reshape infrastructure into gateways + support

> Step 5 of 16. Structural move + introduce a zap logger support package. The repository
> IMPLEMENTATIONS stay GORM/SQLite (the pgx swap is T11–T13); this task only relocates
> them and adds the support/* cross-cutting packages. Project stays green.
> Depends on T4. Blast radius: ~34 files import `internal/infrastructure/persistence`.

## Goal

Mirror ONC's `infrastructure/{support,gateways}` split:
- `gateways/` = outbound adapters: persistence (DB + repo impls), and future external
  gateways.
- `support/` = cross-cutting services: logger (zap), security (jwt), scopes (the data
  scope resolver).

## Background — ONC layout (reference)

`/Users/iluwen/Documents/Code/HBuilder/ONC/backend/internal/infrastructure/`:
- `support/logger/` — `contract.go` (a `Contract` interface over `*zap.Logger`),
  `engine.go` (an `Engine` abstraction), `main.go` (`Service` + `NewService(engine)`),
  and `zap/engine.go` (the zap-backed engine). 
- `support/security/jwt_service.go` — JWT wrapper.
- `support/cache/`, `support/authorization/` — (cache is T15, authz is T14; do NOT
  create these now).
- `gateways/persistence/postgres/` — connection + migrate + `repository/*` impls.
- `gateways/{notification,storage,recommendation}/` — external adapters (cloudpsi has
  no direct equivalents yet; do NOT invent them).

## cloudpsi current state

- `internal/infrastructure/persistence/sqlite/` — `connect.go`, `schema.go`,
  `scope_resolver.go`, `repository/*_repository.go` (15 GORM repos).
- `internal/infrastructure/persistence/scopes/data_scope.go`.
- `internal/infrastructure/llm/client.go` — the AI query LLM client.
- Logging is stdlib `log`. `go.uber.org/zap` is NOT in go.mod yet.

## Scope of THIS task (T5 only)

1. **Relocate persistence under gateways**, keeping the driver as-is (GORM/SQLite):
   - `internal/infrastructure/persistence/sqlite/*` → `internal/infrastructure/gateways/persistence/sqlite/*`
   - `internal/infrastructure/persistence/scopes/*` → keep as a gateways concern OR move
     to `support/scopes` (see step 3). Decide and document.
   - Fix ALL importers (~34 files: wire, controllers, tests) to the new path.
2. **Move the LLM client** `internal/infrastructure/llm` →
   `internal/infrastructure/gateways/llm` (it is an outbound gateway). Fix importers.
3. **Move the scope resolver to support/scopes**: `scope_resolver.go` (currently in
   `persistence/sqlite`) implements the domain `ScopeResolver`. ONC treats such
   cross-cutting concerns as `support/`. Move it to
   `internal/infrastructure/support/scopes/` (keep `data_scope.go` alongside it if it's
   the same concern). Fix importers (wire, router/middlewares).
   - If moving the resolver creates an import cycle (it depends on repo interfaces from
     `domain/repositories`, which is fine; just avoid depending on concrete gateways),
     document the resolution.
4. **Introduce a zap logger support package** mirroring ONC:
   `internal/infrastructure/support/logger/` with `contract.go` (Contract interface),
   `engine.go` (Engine interface), `main.go` (`Service` + `NewService(engine)`), and
   `zap/engine.go` (zap-backed engine). Add `go.uber.org/zap` to go.mod/go.sum.
   - Wire a single logger instance in `package wire` and make `NewApplication` build it.
     You may keep existing `log.Printf` calls for now (a full zap migration is T16) —
     the point of T5 is to ESTABLISH the logger package and instance, not to replace
     every call site. Replacing the handful of `log.Printf` in `wire`/`cmd` with the
     new logger is encouraged but optional; if you do, keep output behavior sane.
5. Create `internal/infrastructure/support/security/` and move the JWT-related glue
   there IF cloudpsi has a natural piece to move. cloudpsi uses
   `github.com/iwen-conf/utils-pkg/jwt` directly via `ProvideTokenManager` in wire. If
   there's no dedicated jwt wrapper to move, SKIP creating `support/security` (don't
   invent a wrapper) and note it in Open Questions. Faithful-but-minimal.

## Inputs

- cloudpsi: `internal/infrastructure/persistence/**`, `internal/infrastructure/llm/**`,
  importers found via `grep -rl internal/infrastructure/persistence`.
- ONC: `internal/infrastructure/support/logger/*` (+ `zap/engine.go`),
  `internal/infrastructure/gateways/persistence/postgres/*` (for the directory shape).

## Constraints

- Deliver a unified diff patch (`a/ b/`), including go.mod/go.sum for zap. No tree edits.
- **Repository implementations stay GORM/SQLite** — only their PATH changes. Do not
  start the pgx rewrite (that's T11–T13). Do not add Postgres/casbin/redis.
- Pure relocation + new logger package. Behavior parity. Don't touch frontend.
- Base claims on real `file:line`. English tool interaction.

## Acceptance criteria / output contract

- `internal/infrastructure/gateways/persistence/sqlite/**` and
  `internal/infrastructure/gateways/llm/**` exist; old `persistence/` and `llm/` paths
  are gone; all ~34 importers updated.
- `internal/infrastructure/support/logger/**` exists (Contract/Engine/Service +
  zap engine) and a logger instance is constructed in `wire`.
- Scope resolver lives under `support/scopes` (or a documented alternative).
- From `backend/`: `go build ./...` && `go vet ./...` && `go test ./...` green — paste output.
- A table: old path → new path for every moved file.
- "Open Questions": the scopes placement, whether support/security was created or skipped.
- Submit from RUNNING (heartbeat) to trigger review.
