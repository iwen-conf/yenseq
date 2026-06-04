# ONC-Arch T12 — Repos GORM→pgx · supply-chain group + de-gorm usecases

> Step 12 of 16. Continues the stack swap onto the transaction-heavy supply-chain
> usecases. HIGH behavioral risk; full regression required. Depends on T11 (TxManager +
> de-gormed `shared` helpers + master-data pgx repos already exist).

## Goal

Migrate the supply-chain repositories and their usecases from GORM to pgx, expressing
their multi-step transactions via the `TxManager` introduced in T11.

## Scope group (this task)

Repos: `purchaseInbound, stockMovement, orderRequest, storeTransfer, stockDamage,
adHocPurchase, shipment, freightRecord, notificationState`.
Usecases: `purchaseinbound, purchasereturn, salesoutbound, salesreturn, stockcount,
stockadjust, stockdamage, storetransfer, orderrequest, adhocpurchase, shipment`,
plus `conversation` (it composes pi/pr/so/sr/sc/sa services).

These usecases are the bulk of the 32 `db.Transaction(...)` sites. Each draft→submit→
approve flow writes a document + stock movements + (sometimes) settlement ledger inside
one transaction, calling the `shared` helpers de-gormed in T11.

## Scope of THIS task (T12 only)

1. **pgx repo impls** for the supply-chain group under
   `gateways/persistence/postgres/repository/*.go`, `New<Name>Repository(pool)` →
   `repositories.<Name>`. Methods that run inside a caller transaction accept the
   `repositories.Tx`/querier (as established in T11). Preserve the `StockMovement`
   inventory aggregation queries (`GetInventory`, `ListRecent`, `CreateMany`) semantics
   exactly — translate GORM query building to hand-written SQL with identical filters,
   ordering, and limits.
2. **De-gorm the supply-chain usecases**: replace each `*gorm.DB` field + every
   `db.Transaction(func(tx *gorm.DB){...})` with `txManager.Exec(ctx, func(ctx, tx){...})`
   and repository calls. The `With*` setters (`WithWorkflowEngine`,
   `WithShipmentService`) and `HandleWorkflowApproved/Rejected` handoffs stay
   behavior-identical, now over pgx.
3. **conversation usecase**: it depends on pi/pr/so/sr/sc/sa services — once those are
   pgx, update its constructor wiring accordingly. No behavior change.
4. **wire**: construct these pgx repos + pass `TxManager` to the migrated usecases.
   Keep the asset/workflow group on GORM until T13 — if any cross-dependency forces a
   choice (e.g. shipment touching asset), document the seam and keep the tree green.
5. The workflow ENGINE callbacks dispatch into these services
   (`orderRequestSvc.HandleWorkflowApproved`, etc.). Those callbacks are registered in
   wire and must keep firing correctly against the pgx services.

## Inputs

- ONC pgx repo impls for the pattern.
- cloudpsi: the GORM supply-chain repos, the 11+1 usecases, `shared/*` (now pgx, from
  T11), `wire/*`, migrations (T10), TxManager (T11).

## Constraints

- Deliver a unified diff patch (`a/ b/`). No working-tree edits.
- **Behavioral parity is critical** — these are the money/stock paths. A reviewer will
  scrutinize: stock movement direction/sign, inventory aggregation, document status
  transitions, settlement ledger writes, workflow approve/reject side effects. Port all
  existing `*_test.go` (e.g. `purchaseinbound/service_test.go`,
  `salesoutbound/service_test.go`) to the pgx path and keep them passing.
- Tree MUST compile and `go test ./...` MUST pass. If a sub-flow can't migrate without
  T13's asset repos, narrow scope and document the carry-over — never a non-green tree.
- Keep asset/workflow repos on GORM for now. Don't touch frontend. Real `file:line`.
  English tool interaction.

## Acceptance criteria / output contract

- Supply-chain repos have pgx impls; supply-chain usecases use `TxManager` + repos (no
  `gorm.io/gorm` import remaining in them).
- Workflow approve/reject callbacks still drive the correct service side effects.
- From `backend/`: `go build ./...` && `go vet ./...` && `go test ./...` green — paste
  output (note `POSTGRES_DSN`-gated tests). If you can run a local Postgres, exercise at
  least one full draft→submit→approve flow and paste the outcome.
- A table: each repo/usecase → migrated | carried-over-to-T13 (reason).
- "Open Questions": any flow needing asset repos, any parity judgment call.
- Submit from RUNNING (heartbeat) to trigger review.
