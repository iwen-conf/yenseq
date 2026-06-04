# ONC-Arch T15 — redis cache layer (memory + redis dual engine)

> Step 15 of 16. Additive support package mirroring ONC's cache. Lower risk (cache is
> not yet a correctness dependency in cloudpsi). Depends on T14.

## Goal

Add ONC's `support/cache` package — a `Contract` over swappable engines (in-memory +
redis) — and wire it in, defaulting to the in-memory engine when no redis host is
configured (exactly ONC's fallback behavior).

## Background — ONC reference

`internal/infrastructure/support/cache/`:
- `contract.go` — cache `Contract` interface (get/set/delete/TTL/namespace ops).
- `engine.go` — `Engine` abstraction.
- `main.go` — `Service` + `NewService(engine, namespace, defaultTTL)`.
- `memory/engine.go` — in-process engine.
- `redis/engine.go` — go-redis engine + `NewEngineFromConfig(cfg)`.
- `wire/dependencies.go` `newCacheService(cfg)`: if `cfg.Cache.Host == ""` →
  memory engine; else redis engine. Returns `(Contract, closeFn, error)`. `app.go`
  holds `closeCache` and calls it on `Stop()`.

cloudpsi currently has NO cache layer. The `CacheConfig` fields were added to `configs`
in T3/T10 era? — CHECK: ONC's `configs.CacheConfig` has namespace/ttl/host/port/
password/db. cloudpsi's `configs` (from T3) likely lacks these; ADD a `Cache` section to
`configs` in this task (viper/env bound), defaulting to empty host (→ memory).

## Scope of THIS task (T15 only)

1. Create `internal/infrastructure/support/cache/` mirroring ONC: `contract.go`,
   `engine.go`, `main.go`, `memory/engine.go`, `redis/engine.go`. Add
   `github.com/redis/go-redis/v9` to go.mod.
2. Add a `Cache` section to `configs` (namespace, default_ttl_seconds, host, port,
   password, db, session_ttl_seconds), viper + env bound, with the same defaults/validation
   shape as ONC's `Config.Validate()` cache rules (memory when host empty).
3. Wire `newCacheService(cfg.Cache)` in `package wire` returning `(Contract, closeFn,
   error)`; store `closeCache` on the `Application` and invoke it in `Stop()` (mirror
   ONC's lifecycle).
4. Do NOT force any existing code path to depend on the cache. It's available for
   injection but cloudpsi has no current cache consumer — that's fine and faithful to
   "establish the layer". If there's an obvious, safe win (e.g. caching the
   `admin_console` settings lookup that authz reads on every request after T14), you MAY
   wire ONE such consumer behind the Contract, with a test, and document it. Otherwise
   leave consumers for later — do NOT invent caching that changes behavior.

## Inputs

- ONC: `support/cache/*` (+ `memory/`, `redis/`), `wire/{dependencies,app}.go`,
  `configs/models.go` cache section.
- cloudpsi: `configs/*` (post-T3/T10), `wire/*`.

## Constraints

- Deliver a unified diff patch (`a/ b/`), incl. go.mod/go.sum for go-redis. No tree edits.
- Additive; memory engine is the default so startup works with no redis. If you wire a
  consumer, it MUST be behavior-equivalent (cache miss → same result as today) and tested.
- Don't touch frontend. Real `file:line`. English tool interaction.

## Acceptance criteria / output contract

- `support/cache/` exists (Contract/Engine/Service + memory + redis engines); go-redis in
  go.mod.
- `configs` has a Cache section; wire builds the service with memory-default fallback and
  closes it on Stop().
- From `backend/`: `go build ./...` && `go vet ./...` && `go test ./...` green — paste output.
  If you can run a local redis, exercise the redis engine and paste; else note memory-only
  coverage.
- "Open Questions": whether any consumer was wired; cache config env var names.
- Submit from RUNNING (heartbeat) to trigger review.
