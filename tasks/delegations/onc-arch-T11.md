# ONC-Arch T11 — Repos GORM→pgx · master-data group + TxManager + de-gorm shared

> Step 11 of 16 — the hardest stack-swap step (it establishes the transaction
> abstraction the whole group needs). Behavioral risk is HIGH; full regression required.
> Depends on T10 (pgx pool + migrations exist, SQLite still default).

## Goal

Introduce ONC's `TxManager`/`Tx`/`TxFunc` transaction abstraction, de-gorm the
`internal/usecase/shared` helpers, and migrate the MASTER-DATA repositories from GORM to
pgx. After this step, the master-data repos + shared helpers run on pgx; the rest still
runs on GORM (coexistence continues until T13).

## Background — why this is big

Discovery from the current tree:
- **23 usecases take `*gorm.DB` directly** and there are **32 `db.Transaction(func(tx))`
  call sites**. The usecases own transactions, not just queries.
- `internal/usecase/shared/{settlement.go, documents.go, admin_console.go,
  actor_scope.go}` are GORM-coupled helpers that the supply-chain usecases call INSIDE
  their transactions (`shared.EnsureContextAdminConsolePermission(ctx, s.db, ...)`,
  movement writes, settlement ledger writes, document helpers).
- ONC's answer is `internal/domain/repositories/transaction.go`:
  `type TxFunc func(ctx, Tx) error`, `type Tx interface {...}`, `type TxManager
  interface { Exec(ctx, ...TxFunc) error }`, implemented in
  `gateways/persistence/postgres/repository/transaction.go` over `pgxpool` with
  BeginTx/Commit/Rollback.

So the master-data group can't migrate in isolation without the Tx abstraction and the
shared helpers being expressed against it. T11 therefore bundles: TxManager + shared
de-gorm + master-data repos.

## Master-data repositories (this task)

`user, org (OrgNode), store, userStoreMembership, warehouse, product,
productCategory, supplier, customer` — i.e.
`internal/infrastructure/gateways/persistence/sqlite/repository/{user,org,store,
user_store_membership? ,warehouse,product,product_category,supplier,customer}_repository.go`.
(Confirm exact filenames; cloudpsi listed 15 repo files total — this group is the
non-transactional master data.)

## Scope of THIS task (T11 only)

1. **Add the Tx abstraction**: `internal/domain/repositories/transaction.go` with
   `TxFunc`/`Tx`/`TxManager` (mirror ONC). Implement
   `gateways/persistence/postgres/repository/transaction.go` (`NewTxManager(pool)`).
2. **Create pgx implementations** for the master-data repos under
   `gateways/persistence/postgres/repository/*.go`, each `New<Name>Repository(pool)`
   returning the bare `repositories.<Name>` interface (post-T7 names). Hand-write SQL
   (ONC style — no ORM). Preserve every method's contract and semantics. Where a method
   participates in a caller's transaction, accept a `repositories.Tx` (or a querier
   interface satisfied by both `*pgxpool.Pool` and `pgx.Tx`) so it can run inside
   `TxManager.Exec`.
3. **De-gorm `internal/usecase/shared`**: rewrite `settlement.go`, `documents.go`,
   `admin_console.go`, `actor_scope.go` to operate over the pgx `Tx`/querier +
   repository interfaces instead of `*gorm.DB`. Keep their behavior identical (same
   permission checks, same movement/settlement/document write semantics). This is the
   linchpin that lets supply-chain usecases (T12) migrate.
4. **Migrate the master-data usecases** that only touch this group to consume
   repositories + `TxManager` instead of `*gorm.DB`. (Some usecases span groups; for
   those, migrate only the master-data-touching parts and leave a documented seam so
   T12/T13 finish them. If a usecase can't be cleanly half-migrated, keep it on GORM and
   note it for T12/T13 — do NOT leave the tree non-compiling.)
5. Update `package wire` to build the `TxManager` and the pgx master-data repos when
   Postgres is configured. **Maintain a working path**: if the cleanest approach is to
   flip the master-data repos to pgx unconditionally (requiring Postgres for those),
   say so and update config/docs; otherwise keep a guarded dual path. The project MUST
   build and tests MUST pass in whatever mode you declare as default.

## Inputs

- ONC: `domain/repositories/transaction.go`,
  `gateways/persistence/postgres/repository/{transaction,user,...}.go`.
- cloudpsi: the GORM master-data repos, `usecase/shared/*.go`, the master-data usecases,
  `wire/*` (post-T9), the migrations from T10.

## Constraints

- Deliver a unified diff patch (`a/ b/`). No working-tree edits.
- **Behavioral parity** for shared helpers and master-data CRUD — a reviewer will diff
  semantics. Port tests; add pgx-backed tests (use `POSTGRES_DSN`; skip gracefully if
  unset but state that coverage is gated).
- The tree MUST compile and `go test ./...` MUST pass after this task. If full master-
  data migration would break compilation mid-group, narrow the group and document the
  carry-over — never submit a non-green tree.
- Keep other groups (supply-chain, asset, workflow) on GORM for now. Don't touch
  frontend. Real `file:line`. English tool interaction.

## Acceptance criteria / output contract

- `TxManager`/`Tx`/`TxFunc` exist (domain + pgx impl).
- `usecase/shared/*` no longer imports `gorm.io/gorm`.
- Master-data repos have pgx implementations returning `repositories.<Name>`.
- Master-data usecases consume repos/TxManager (or documented carry-over for cross-group
  ones).
- From `backend/`: `go build ./...` && `go vet ./...` && `go test ./...` green — paste
  output, noting which tests are `POSTGRES_DSN`-gated.
- A table: each repo/usecase → migrated | carried-over-to-T12/T13 (with reason).
- "Open Questions": default mode (PG-required vs dual), any half-migrated seam.
- Submit from RUNNING (heartbeat) to trigger review.
