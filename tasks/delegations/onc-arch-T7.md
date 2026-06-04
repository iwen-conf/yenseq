# ONC-Arch T7 — Drop the Repository suffix from domain repository interfaces

> Step 7 of 16. Pure rename of interface identifiers to match ONC (`User`, not
> `UserRepository`). Zero logic change. Project stays green. Depends on T6.

## Goal

Rename every domain repository interface in `internal/domain/repositories/*` to drop
the `Repository` suffix (ONC style: `type User interface`, `type Course interface`),
and update all references (impls, wire, controllers, usecases, tests).

## Background

- ONC `internal/domain/repositories/*` declares bare-named interfaces:
  `Category`, `Course`, `User`, `UserRole`, `Enrollment`, `Schedule`, `Review`, etc.
- cloudpsi declares suffixed interfaces:
  `UserRepository`, `OrgNodeRepository`, `StoreRepository`,
  `UserStoreMembershipRepository`, `WarehouseRepository`, `ProductCategoryRepository`,
  `ProductRepository`, `SupplierRepository`, `CustomerRepository`,
  `AssetCategoryRepository`, `AssetRepository`, `AssetEventRepository`,
  `AssetClaimRepository`, `AssetRepairRepository`, `AssetScrapRepository`,
  `PurchaseInboundRepository`, `StockMovementRepository`, `OrderRequestRepository`,
  `StoreTransferRepository`, `StockDamageRepository`, `AdHocPurchaseRepository`,
  `ShipmentRepository`, `FreightRecordRepository`, `NotificationStateRepository`,
  `WorkflowDefinitionRepository`, `WorkflowInstanceRepository`, `WorkflowTaskRepository`.
  (Confirm the full set by reading `internal/domain/repositories/*.go`.)

## Scope of THIS task (T7 only)

1. For each interface, drop the `Repository` suffix:
   `UserRepository` → `User`, `OrgNodeRepository` → `OrgNode`,
   `ProductCategoryRepository` → `ProductCategory`,
   `WorkflowDefinitionRepository` → `WorkflowDefinition`, etc.
   - Watch for collisions with entity type names: the interfaces live in package
     `repositories`, the entities in package `entities`, so `repositories.User` and
     `entities.User` coexist without conflict (this is exactly ONC's arrangement).
     Verify no *within-package* collision (e.g. two interfaces collapsing to one name).
2. Update the concrete implementations in
   `internal/infrastructure/gateways/persistence/sqlite/repository/*` — these implement
   the interfaces; their struct names (e.g. `userRepository`) and constructors
   (`NewUserRepository`) MAY keep their names (ONC keeps `NewUserRepository` returning
   `repositories.User`). Only the interface *type references* change. Keeping the
   `New*Repository` constructor names reduces churn and matches ONC — do that.
3. Update all consumers: the `Repos` struct field types in wire, controller dependency
   types, usecase service struct fields, scope resolver fields, and tests — anywhere a
   `repositories.FooRepository` type is referenced becomes `repositories.Foo`.
4. Zero behavior change.

## Inputs

- `internal/domain/repositories/*.go` (interface decls).
- Impls: `internal/infrastructure/gateways/persistence/sqlite/repository/*.go`.
- Consumers via `grep -rn "repositories\.\w\+Repository" --include="*.go"`.

## Constraints

- Deliver a unified diff patch (`a/ b/`). No working-tree edits.
- Pure identifier rename. Keep constructor names `New*Repository`. Keep GORM + SQLite.
  No new deps. Don't touch frontend. Base claims on real `file:line`. English tools.

## Acceptance criteria / output contract

- No `type \w+Repository interface` remains in `internal/domain/repositories/`.
- `grep -rn "repositories\.\w\+Repository\b"` returns nothing (all references updated).
- From `backend/`: `go build ./...` && `go vet ./...` && `go test ./...` green — paste output.
- "Open Questions": any name that collided or needed a non-obvious choice.
- Submit from RUNNING (heartbeat) to trigger review.
