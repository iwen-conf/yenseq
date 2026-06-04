# ONC-Arch T8c — usecase five-file convention · asset/freight/workflow group

> Step 8c of 16 (final part of usecase reshaping). Same convention as T8a/T8b. Pure
> intra-package file split, zero logic change. Project stays green. Depends on T8b.
> Groups: **asset, freightnotification, workflow**.
> After this task, the project has ONC's *shape* (still GORM/SQLite). T9 finishes the
> structural phase; T10+ swaps the stack.

## Goal

Reorganize `asset`, `freightnotification`, `workflow` into ONC's five-file convention
(`contract.go` / `main.go` / `params.go` / `results.go` / `errors.go`), same-package
moves only, zero behavior change.

## Convention — identical to T8a/T8b

See `/Users/iluwen/Documents/Code/HBuilder/ONC/backend/internal/usecase/courses/`.
Keep the existing `NewService` constructor name (intentional deviation from ONC's
`New`, to avoid DI ripple). File layout matches ONC.

## cloudpsi current state (this group)

- `asset/` — `contract.go` + `service.go`. Large service: ctor
  `NewService(db, AssetCategories, Assets, AssetEvents, AssetClaims, AssetRepairs,
  AssetScraps, Stores, OrgNodes, Users, Suppliers)` + `WithWorkflowEngine` +
  `HandleWorkflowApproved/Rejected(ctx, bizType, bizID, actorID)`.
- `freightnotification/` — `contract.go` + `service.go`. ctor takes many repos +
  `workflowEngine` + `FreightOverdueThreshold`.
- `workflow/` — **only `service.go`, NO `contract.go`**. The workflow engine. ctor
  `NewService(WorkflowDefs, WorkflowInsts, WorkflowTasks, OrgNodes, Stores,
  UserMemberships)` + `WithCallbacks(approvedFn, rejectedFn)`.
  Note: there's also a separate `internal/domain/workflow` package (engine/types/
  condition/resolver) — that is DOMAIN logic, NOT this usecase package. Do NOT touch
  `domain/workflow` here.

## Scope of THIS task (T8c only)

For `asset` and `freightnotification`: same five-file steps as T8a/T8b
(`service.go` → `main.go`; extract params/results; relocate sentinel errors or skip).

For `workflow`:
1. `service.go` → `main.go` (Service + NewService + WithCallbacks + methods).
2. Extract param/result structs into `params.go`/`results.go` if present.
3. Relocate sentinel errors into `errors.go` if any package-level ones exist.
4. **Optionally** add a `contract.go` defining a `Contract` interface for the workflow
   service IF one is straightforward to extract from the methods already consumed by
   wire/controllers (ONC packages all have `contract.go`). If introducing the interface
   would force ripples (e.g. wire references `*workflow.Service` concretely with type
   assertions like `if srv, ok := workflowEngine.(*wfUC.Service)`), then KEEP returning
   the concrete `*Service` and SKIP the interface — note it in Open Questions. Faithful
   to ONC where cheap, but do not break the existing type-assertion wiring.

## Inputs

- `asset`, `freightnotification`, `workflow` current files.
- ONC reference: `internal/usecase/courses/{contract,main,params,results,errors}.go`.

## Constraints

- Deliver a unified diff patch (`a/ b/`). No working-tree edits.
- Same package per folder; list any cross-package import changes (should be none).
- Keep `NewService` names + existing ctor/`With*`/`HandleWorkflow*` signatures. Do NOT
  touch `internal/domain/workflow`. Keep GORM + SQLite. No new deps. Don't touch
  frontend. Real `file:line`. English tool interaction.

## Acceptance criteria / output contract

- `asset`, `freightnotification` have ONC-style files; no `service.go` remains.
- `workflow` has `main.go` (+ params/results/errors as applicable); `service.go` gone;
  `contract.go` added only if it didn't break the concrete-type wiring.
- From `backend/`: `go build ./...` && `go vet ./...` && `go test ./...` green — paste output.
- Per-package table of moved types + skipped files; explicit note on the workflow
  `contract.go` decision.
- "Open Questions": workflow interface decision; any kept type assertions.
- Submit from RUNNING (heartbeat) to trigger review.
