# ONC-Arch T15/T16 Progress Result

## Summary

- Added ONC-shaped cache support under `backend/internal/infrastructure/support/cache/`.
- Added cache `Contract`, `Engine`, `Service`, memory engine, and redis engine.
- Added `github.com/redis/go-redis/v9` to `backend/go.mod` / `backend/go.sum`.
- Added `configs.CacheConfig` with file/env loading and validation/defaults.
- Wired cache construction into `internal/wire`: memory engine when `Cache.Host == ""`, redis engine when host is configured.
- Stored cache service on `Application` and close function on lifecycle; `Application.Stop()` now closes cache.
- Did not wire any business consumer. The layer is available for later injection and has no behavior impact on existing code paths.
- Continued T16 cleanup by migrating `internal/usecase/adminconsole` from `*gorm.DB` to `repositories.Querier`.
- Continued T16 cleanup by migrating `internal/usecase/auditlog` from `*gorm.DB` to explicit SQL via `repositories.Querier`.
- Continued T16 cleanup by migrating `internal/usecase/inventory` export/statistics paths from `*gorm.DB` to explicit SQL via `repositories.Querier`.
- Continued T16 cleanup by migrating `internal/usecase/aiquery` from `*gorm.DB` to `repositories.Querier`, including read-only query execution and best-effort `ai_query_logs` writes.
- Extended `repositories.Rows` with `Columns()` and implemented it for the sqlite/sql and pgx row adapters so dynamic result sets no longer need GORM's `Rows()`.
- Continued T16 cleanup by migrating `internal/usecase/dashboard` from `*gorm.DB`/GORM raw scans to explicit SQL through `repositories.Querier`.
- Continued T16 cleanup by migrating `internal/usecase/bi` from GORM's dynamic query builder and GORM scope helper to whitelisted SQL fragments through `repositories.Querier`.
- Continued T16 cleanup by migrating `internal/usecase/freightnotification` from `*gorm.DB`, GORM raw scans, and GORM scope helpers to explicit SQL through `repositories.Querier`.

## Cache Config

Supported env vars:

- `CACHE_NAMESPACE`
- `CACHE_DEFAULT_TTL_SECONDS`
- `CACHE_HOST`
- `CACHE_PORT`
- `CACHE_PASSWORD`
- `CACHE_DB`
- `CACHE_SESSION_TTL_SECONDS`

Memory fallback defaults:

- namespace: `cloudpsi`
- default TTL: `300` seconds
- host: empty string, so memory cache is used
- session TTL: `3600` seconds

If `CACHE_HOST` / `cache.host` is configured, `CACHE_PORT` / `cache.port` must be a valid TCP port. Redis DB must be non-negative.

## Test Coverage

- `configs` tests cover cache TOML/env loading, memory defaults, and invalid redis port validation.
- `support/cache` tests cover JSON set/get, exists, delete, miss behavior, and memory TTL expiry.
- `wire` tests cover memory fallback construction and cache close on `Application.Stop()`.
- `adminconsole` now uses `shared.LoadAdminConsoleSettings` / `SaveAdminConsoleSettings` through the existing `repositories.Querier` abstraction.
- `auditlog` service tests cover explicit SQL listing, filtering, and detail loading.
- `inventory` service tests cover explicit SQL inventory export/statistics behavior.
- Existing AI query controller tests cover scoped query execution, dynamic columns, and query log writes through the `repositories.Querier` abstraction.
- Existing dashboard overview, alerts, and operations-report export controller tests cover the dashboard `repositories.Querier` migration.
- Existing BI controller tests cover store-scoped sales, global sales, month buckets, purchase supplier grouping, scoped inventory category grouping, and invalid dimension/bucket handling through the `repositories.Querier` migration.
- Existing freight notification usecase/controller tests cover freight write role/scope checks, soft delete and scope isolation, audit writes, notification feed sources, unread counts, idempotent read/dismiss endpoints, and live-sync publishing after the freight `repositories.Querier` migration.
- Redis engine compiles and is wired, but was not exercised against a live redis server in this environment.

## Verification

From `backend/`:

```text
$ env -u GOROOT go test ./...
passed

$ env -u GOROOT go build ./...
passed

$ env -u GOROOT go vet ./...
passed
```

From repo root:

```text
$ git diff --check
passed
```

## Open Questions

- No cache consumer was wired in T15; this was intentionally additive to avoid behavior changes.
- Redis runtime behavior was not tested because no local redis server was launched for this pass.
- T16 GORM/SQLite teardown is not yet complete. Current audit still finds many production and test imports across wire, controllers, asset/backup/conversation/useradmin usecases, SQLite repositories, backup, and scope helpers. Direct deletion is not safe until those are migrated.
- The installed local `aitask` binary still does not expose the delegated task submit command, so this result file is written for review but not submitted through CLI.
