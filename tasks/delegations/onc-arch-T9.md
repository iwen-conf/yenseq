# ONC-Arch T9 — domain placeholder skeleton + bootstrap package

> Step 9 of 16 — final structural step. Two parts: (a) faithfully mirror ONC's empty
> domain skeleton packages; (b) extract a `bootstrap` package for seed/super-admin
> initialization. Zero behavior change to seeding. Project stays green. Depends on T8c.
> After this, the project is ONC-shaped (still GORM/SQLite); the stack swap begins at T10.

## Part A — domain placeholder packages (mirror ONC)

I inspected ONC: `internal/domain/{services,events,filters}` each contain only a 2-line
`doc.go`:
- `services/doc.go`: `// Package services 包含用于跨实体不变量的纯领域服务.` + `package services`
- `events/doc.go`: `// Package events 包含领域事件名称与载荷类型.` + `package events`
- `filters/doc.go`: `// Package filters 包含领域仓储使用的强类型查询过滤器.` + `package filters`

`grep` finds ZERO references to these packages in ONC — they are reserved scaffolding.

Scope: create `backend/internal/domain/{services,events,filters}/doc.go`, each with a
one-line package doc comment (you may reuse ONC's wording or write equivalent English/
Chinese) + the `package` declaration. Do NOT populate them with invented content. Do
NOT wire them anywhere.

## Part B — bootstrap package

ONC reference: `/Users/iluwen/Documents/Code/HBuilder/ONC/backend/internal/bootstrap/bootstrap.go`:
- An `Initializer` interface (`Name() string`, `Run(*configs.Config) error`), an
  `InitializerFunc` adapter + `NewInitializer`, a `Run(cfg)` / `RunInitializers(cfg, ...)`
  runner, and `EnsureSuperAdmin(ctx, cfg, SuperAdminDeps)` that idempotently creates the
  super-admin user/role.
- `internal/wire/dependencies.go` wires `runBootstrap: bootstrap.Run` and
  `ensureSuperAdmin: bootstrap.EnsureSuperAdmin` as injectable function fields, and
  `app.go` calls them early in `NewApplication`.

cloudpsi's seeding currently lives in `package wire` (from T2's `seeds_data.go`):
- `seedSupplyChainData(db, repos)` — seeds workflow definitions (order_request,
  store_transfer, stock_damage, ad_hoc_purchase, asset_claim/repair/scrap), warehouses,
  products, org nodes, stores, users, memberships. (~300 lines, idempotent get-or-create.)
- `backfillLegacyProductCategories(db)` — migration-ish backfill called from `ProvideDB`.

Scope:
1. Create `backend/internal/bootstrap/bootstrap.go` (`package bootstrap`) with an
   ONC-style `Initializer` interface + `InitializerFunc` + `NewInitializer` +
   `Run`/`RunInitializers` runner. Keep it minimal and dependency-light (it may take a
   `*configs.Config`).
2. Move `seedSupplyChainData` and its helpers (`stringPtr`, `slugifyCategoryCode`,
   `ensureLegacyRootProductCategory`, `backfillLegacyProductCategories`) into the
   `bootstrap` package (e.g. `bootstrap/seed.go`), exporting what `wire` needs to call.
   Adjust signatures to accept the dependencies they currently close over (`*gorm.DB`,
   the `Repos`/repository set). Keep the seeding logic byte-equivalent — same records,
   same idempotency. (It still uses GORM/SQLite — that's fine; pgx is later.)
3. Update `package wire` (`app.go`/`seeds_data.go`) to call into `bootstrap` instead of
   defining the seed logic locally. Following ONC, wire these as injectable function
   fields if you want the test seam, but a direct call is acceptable for this task —
   document which you chose.
4. `EnsureSuperAdmin`: cloudpsi has no super-admin concept (it seeds demo users like
   `owner_a`). Do NOT invent ONC's super-admin/verification flow. Either (i) skip
   `EnsureSuperAdmin` entirely (note it), or (ii) add a no-op/minimal stub only if it
   helps mirror the shape without inventing behavior. Prefer skipping — faithful-but-minimal.

## Inputs

- ONC: `internal/bootstrap/bootstrap.go`, `internal/wire/{dependencies,app}.go`,
  `internal/domain/{services,events,filters}/doc.go`.
- cloudpsi: post-T8 `internal/wire/seeds_data.go` (the seed funcs).

## Constraints

- Deliver a unified diff patch (`a/ b/`). No working-tree edits.
- Seeding behavior parity — same seeded rows, same idempotency, same call timing during
  startup. Keep GORM + SQLite. No new deps (no pgx/zap/casbin/redis).
- Domain placeholder packages must stay empty (only doc.go). Do NOT invent content.
- Don't touch frontend. Real `file:line`. English tool interaction.

## Acceptance criteria / output contract

- `internal/domain/{services,events,filters}/doc.go` exist (empty placeholders).
- `internal/bootstrap/` exists with the Initializer skeleton + relocated seed logic;
  `wire` calls into it; the seed funcs no longer live in `package wire`.
- Startup still seeds identically (same workflow defs, warehouses, products, orgs,
  stores, users, memberships; same legacy-category backfill).
- From `backend/`: `go build ./...` && `go vet ./...` && `go test ./...` green — paste output.
- "Open Questions": EnsureSuperAdmin skip; direct-call vs injectable-field choice.
- Submit from RUNNING (heartbeat) to trigger review.
