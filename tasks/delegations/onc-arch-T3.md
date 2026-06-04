# ONC-Arch T3 — Extract a configs package (viper, nested Config)

> Step 3 of 16. Structural extraction with a loader swap to viper. Behavior of config
> resolution must be preserved. Tech stack otherwise stays GORM + SQLite. Project green.
> Depends on T2 (wire is now split into layered files).

## Goal

Move all configuration code out of `package wire` into a new `backend/configs`
package shaped like ONC's (`configs/models.go` + `configs/load.go`), exposing a
nested `*configs.Config` and a `configs.Load()` loader implemented with
`github.com/spf13/viper`. The full set of current env vars, CLI flags, TOML keys,
and default values must keep working with the same precedence.

## Background

ONC config (read for the pattern) at
`/Users/iluwen/Documents/Code/HBuilder/ONC/backend/configs/`:
- `models.go` — a top-level `Config` struct composed of `ServerConfig`,
  `DatabaseConfig`, `CacheConfig`, `JWTConfig`, `EmailConfig`, `UploadConfig`, etc.,
  each field tagged `yaml:"..." mapstructure:"..."`, plus a `Config.Validate()` that
  fills defaults and rejects invalid combos.
- `load.go` — `Load()` using viper.
- `cmd/server/main.go` calls `configs.Load` and hands `*configs.Config` to
  `wire.NewApplication(ctx, cfg)`.

cloudpsi config currently lives inside `package wire` (moved there in T1/T2; originally
`backend/wire.go`):
- `AppConfig` struct (flat) with: `Addr`, `DBPath`, `JWTSecret`, `UploadDir`,
  `UploadMaxBytes`, `UploadOrphanTTL`, `FreightOverdueThreshold`, `FrontendBaseURL`,
  `OIDCIssuerURL/ClientID/ClientSecret/RedirectURL/Scopes`, `AIQueryLLM` (a
  `llmclient.Config`).
- `loadConfig()` — resolves via **flag → env → toml → default** precedence. Env keys:
  `ADDR`, `SQLITE_DSN`, `JWT_SECRET`, `UPLOAD_DIR`, `UPLOAD_MAX_BYTES`,
  `UPLOAD_ORPHAN_TTL`, `FREIGHT_OVERDUE_THRESHOLD`, `AI_QUERY_LLM_{PROVIDER,ENDPOINT,MODEL,API_KEY}`,
  `FRONTEND_BASE_URL`, `OIDC_*` (+ `LAZYCAT_AUTH_OIDC_*` fallbacks), `OIDC_SCOPES`.
  Flags mirror these (`-db`, `-addr`, `-jwt-secret`, `-upload-dir`, ...). Defaults:
  `defaultAddr=":8115"`, `defaultSQLiteDSN="cloudpsi.db"`, `defaultJWTSecret=...`,
  `defaultUploadMaxBytes=200<<20`, `defaultUploadOrphanTTL=24h`,
  `defaultFreightOverdueThreshold=72h`.
- `loadConfigFromToml()` — reads `configs/config.toml` / `config.toml` (and a recursive
  walk fallback), TOML sections `[server].addr`, `[database].sqlite_dsn`, `[jwt].secret`,
  `[ai_query].llm_*`.

## Scope of THIS task (T3 only)

1. Create `backend/configs/models.go` with a nested `Config` mirroring ONC's grouping,
   but carrying cloudpsi's actual fields:
   - `Server{ Addr/Host/Port or keep Addr string }` — keep `Addr` semantics (`:8115`);
     match how `wire` consumes it (`http.Server.Addr`). Don't invent host/port split if
     it complicates the existing `Addr` usage — document your choice.
   - `Database{ SQLiteDSN string }` (Postgres fields come in T10, not now).
   - `JWT{ Secret string }`.
   - `Upload{ Dir, MaxSizeBytes, OrphanTTL }`.
   - `Freight{ OverdueThreshold }` (or keep on a `System`/top-level field).
   - `OIDC{ IssuerURL, ClientID, ClientSecret, RedirectURL, Scopes []string, FrontendBaseURL }`.
   - `AIQueryLLM llmclient.Config`.
   Tag fields `mapstructure:"..."` (and `toml`/`yaml` as you see fit) to match the
   viper loader.
2. Create `backend/configs/load.go` with `func Load() *configs.Config` using viper:
   bind env vars, set defaults, read the optional TOML file, and **preserve the
   existing flag → env → toml → default precedence** and every key/default above. CLI
   flags must keep working (viper + pflag, or keep the stdlib `flag` block and feed
   viper — your call, but flags must not regress).
3. Add a `Config.Validate()` (ONC-style) that fills the same defaults the old loader
   filled and is invoked by `Load()`.
4. Update `package wire` to consume `*configs.Config` instead of the local `AppConfig`.
   Update `cmd/server/main.go` to call `configs.Load()` and pass the cfg into
   `wire.NewApplication(ctx, cfg)` (ONC signature).
5. Delete the old `AppConfig`/`loadConfig`/`loadConfigFromToml` from `package wire`.

## Inputs

- Post-T2 `internal/wire/*.go` (config code currently there).
- The original env/flag/toml contract documented above (also in original `backend/wire.go`).
- ONC reference: `configs/models.go`, `configs/load.go`, `cmd/server/main.go`.
- `go.mod` already includes `github.com/spf13/viper`? CHECK: cloudpsi go.mod currently
  has `pelletier/go-toml/v2` but NOT viper. You MUST add `spf13/viper` to go.mod/go.sum
  in this patch (run `go get github.com/spf13/viper` equivalent; include the go.mod/go.sum
  diff). You MAY keep `pelletier/go-toml` if still referenced, else drop it.

## Constraints

- Deliver a unified diff patch (`a/ b/`), including `go.mod`/`go.sum` changes. No direct
  working-tree edits.
- **Behavior parity is the hard requirement**: same env keys, same flags, same TOML
  keys, same defaults, same precedence. Add a test (or extend one) that asserts the
  precedence and defaults so the reviewer can trust parity.
- Keep GORM + SQLite. Do NOT add Postgres fields yet (T10). Do NOT add zap/casbin/redis.
- Don't touch frontend. Base claims on real `file:line`. English tool interaction.

## Acceptance criteria / output contract

- `backend/configs/{models.go,load.go}` exist; `package wire` no longer defines config.
- `cmd/server/main.go` uses `configs.Load()` → `wire.NewApplication(ctx, cfg)`.
- From `backend/`: `go build ./...` && `go vet ./...` && `go test ./...` green — paste output.
- A parity test demonstrating env/flag/toml/default precedence is unchanged.
- "Open Questions": especially the Addr-vs-Host/Port decision and any TOML key you remapped.
- Submit from RUNNING (heartbeat) to trigger review.
