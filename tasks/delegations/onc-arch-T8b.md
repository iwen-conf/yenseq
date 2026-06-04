# ONC-Arch T8b — usecase five-file convention · supply-chain group

> Step 8b of 16. Same convention as T8a, applied to the supply-chain usecases. Pure
> intra-package file split, zero logic change. Project stays green. Depends on T8a.
> Groups: **purchaseinbound, purchasereturn, salesoutbound, salesreturn, stockcount,
> stockadjust, stockdamage, storetransfer, orderrequest, adhocpurchase, shipment**.

## Goal

Reorganize each listed supply-chain usecase package into ONC's five-file convention
(`contract.go` / `main.go` / `params.go` / `results.go` / `errors.go`), moving code
within the same package, changing zero behavior.

## Convention — identical to T8a

Read `/Users/iluwen/Documents/Code/HBuilder/ONC/backend/internal/usecase/courses/` for
the five-file shape. Summary:
- `contract.go` = the `Contract` interface.
- `main.go` = `Service` struct + `NewService(...)` constructor + method bodies (rename
  the existing `service.go` to `main.go`).
- `params.go` = input `...Params` / `...Options` structs.
- `results.go` = output `...Result` / DTO structs.
- `errors.go` = relocated package-level sentinel errors (do NOT invent new ones; if a
  package only inlines `errors.New("CODE")` at call sites, leave them and skip/empty the
  file — note it).
**Keep the existing `NewService` constructor name** (not ONC's `New`) to avoid rippling
into wire/controllers — same intentional deviation as T8a. The FILE LAYOUT matches ONC.

## cloudpsi current state (this group)

All 11 packages currently have exactly `contract.go` + `service.go`:
`purchaseinbound`, `purchasereturn`, `salesoutbound`, `salesreturn`, `stockcount`,
`stockadjust`, `stockdamage`, `storetransfer`, `orderrequest`, `adhocpurchase`,
`shipment`.

Notes specific to this group:
- Several services take dependencies beyond `*gorm.DB` (e.g. `orderrequest` takes
  `db, OrderRequests, Stores, Products, piSvc`; `shipment` takes many repos + `piSvc`).
  Those constructor signatures and `With*` setter methods (`WithWorkflowEngine`,
  `WithShipmentService`) stay byte-identical — they just live in `main.go` now.
- Cross-service handoff methods like `HandleWorkflowApproved/Rejected` stay in `main.go`.
- This task does NOT change that these services currently consume `*gorm.DB` — the
  pgx/repo-interface migration is T11–T13. Here we ONLY reorganize files.

## Scope of THIS task (T8b only)

For EACH of the 11 packages, perform the same steps as T8a:
1. Keep `contract.go` as the interface home (extract any param/result structs out).
2. `service.go` → `main.go` (Service + NewService + methods + With* setters).
3. `params.go` ← input structs. `results.go` ← output structs. `errors.go` ← existing
   sentinel errors (else skip/empty, noted).
4. Zero behavior change; same-package moves only.

## Inputs

- This group's `contract.go` + `service.go` files (read each).
- ONC reference: `internal/usecase/courses/{contract,main,params,results,errors}.go`.

## Constraints

- Deliver a unified diff patch (`a/ b/`). No working-tree edits.
- Same package per folder; no cross-package import changes expected (list any that arise).
- Keep `NewService` names and all existing constructor/`With*` signatures. Keep GORM +
  SQLite (services still take `*gorm.DB` — do not change that here). No new deps.
- Don't touch frontend. Real `file:line`. English tool interaction.

## Acceptance criteria / output contract

- Each of the 11 packages has ONC-style files; no `service.go` remains.
- From `backend/`: `go build ./...` && `go vet ./...` && `go test ./...` green — paste output.
- Per-package table of moved types + skipped-empty files.
- "Open Questions": kept `NewService` name; any package omitting a file.
- Submit from RUNNING (heartbeat) to trigger review.
