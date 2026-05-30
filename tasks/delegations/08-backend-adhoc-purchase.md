# Brief 08 — Backend: Ad-hoc purchase / item registration document (v1)

**Assignee:** Codex
**Type:** Backend additive
**Estimated scope:** one new document type (entity + repo + usecase + controller + routes) wired through the existing workflow engine, with a seeded workflow definition and an optional inbound side effect on approval
**Prereqs:** None (workflow engine, audit log, stock movements, and scope middleware already exist)

## Background

Stores and staff sometimes buy items outside the normal `order_request` flow (urgent / petty purchases), or simply need to register items they received so the inventory record reflects reality. Today there is no auditable, approvable record for either case.

This brief adds a new supply-chain document type, `ad_hoc_purchase`, that mirrors the existing `stock_damage` document end to end: it goes through the **existing workflow engine** via `engine.Start(ctx, "ad_hoc_purchase", BizRef{...})`, writes audit logs through `shared.WriteAuditLog`, and enforces `ActorScope` below the controller. The implementation must follow the `stockdamage` usecase structure exactly (`Service` / `NewService` / `WithWorkflowEngine` / `Create` / `Resubmit` / `Get` / `List` / `HandleWorkflowApproved` / `HandleWorkflowRejected` / `buildItems` / `writeAudit` / `pickScopedStore`).

## Goal (1 sentence)

A scoped user can create an ad-hoc-purchase document with a `kind` discriminator (`purchase` drives an inbound stock movement on final approval; `registration` is record-only), submit it through the existing approval chain, and have approval / rejection state and inventory effects handled by the workflow callbacks.

## Stock-movement decision

- `kind = "purchase"` → on final approval, drive an **inbound** stock movement. Reuse the `orderrequest.HandleWorkflowApproved` bridge pattern: build `piUC.LineParam` rows from the document items and call `s.inbound.CreateDraft → Submit → Approve` (so the inbound document, its lines, and the resulting `StockMovement` rows are all produced by the canonical purchase-inbound path rather than hand-rolling movements). Inject `piUC.Contract` into the service the same way `orderrequest` does.
- `kind = "registration"` → **record-only**. No inbound, no stock movement; approval just flips status to `approved` and writes the audit row. This is the "物品登记" case where the record exists for traceability/approval but the items already physically exist and stock is reconciled elsewhere.

Rationale: ad-hoc purchase is a real procurement event that *adds* stock, so it must produce an auditable inbound through the existing bridge; pure registration is a paperwork record and must not silently mutate inventory. One document type with a `kind` column keeps the REST surface, repo, and workflow definition single, and the discriminator is the only branch in `HandleWorkflowApproved`. (Alternative — splitting into two document types — is in Open Questions.)

## Approval chain (seeded)

Two-step, mirroring `stock_damage`, justified below:

```
store_manager_review (role: store_manager, scope: same_store)
        → supply_chain_execute (role: supply_chain_lead, scope: global)
        → __end__
```

Justification: ad-hoc purchases are low-ceremony by nature (urgent/petty), so a heavy biz-review/owner-escalation chain like `order_request` would defeat the purpose. The local store manager confirms the spend is legitimate (same-store scope), then supply chain executes (global scope) — which for `kind=purchase` is exactly the actor that should own the resulting inbound. This matches the existing `stock_damage` seed shape, so it is consistent with the codebase and idempotent to seed.

## Postgres-ready DDL

```sql
CREATE TABLE ad_hoc_purchases (
    id                 VARCHAR(64) PRIMARY KEY,
    no                 VARCHAR(64) NOT NULL UNIQUE,
    store_id           VARCHAR(64) NOT NULL REFERENCES stores(id),
    org_node_id        VARCHAR(64) NOT NULL REFERENCES org_nodes(id),
    kind               VARCHAR(16) NOT NULL DEFAULT 'purchase',
    status             VARCHAR(32) NOT NULL,
    total_amount_cents BIGINT      NOT NULL DEFAULT 0,
    reason             VARCHAR(255) NOT NULL,
    remark             VARCHAR(1024),
    created_by         VARCHAR(36) NOT NULL REFERENCES users(id),
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_ad_hoc_purchases_store_id   ON ad_hoc_purchases(store_id);
CREATE INDEX idx_ad_hoc_purchases_org_node   ON ad_hoc_purchases(org_node_id);
CREATE INDEX idx_ad_hoc_purchases_status     ON ad_hoc_purchases(status);
CREATE INDEX idx_ad_hoc_purchases_created_by ON ad_hoc_purchases(created_by);

CREATE TABLE ad_hoc_purchase_items (
    id               VARCHAR(64) PRIMARY KEY,
    purchase_id      VARCHAR(64) NOT NULL REFERENCES ad_hoc_purchases(id),
    product_id       VARCHAR(64) NOT NULL REFERENCES products(id),
    quantity         DECIMAL(18,4) NOT NULL,
    unit_price_cents BIGINT,
    remark           VARCHAR(512)
);
CREATE INDEX idx_ad_hoc_purchase_items_purchase_id ON ad_hoc_purchase_items(purchase_id);
CREATE INDEX idx_ad_hoc_purchase_items_product_id  ON ad_hoc_purchase_items(product_id);
```

GORM tags must mirror `entities.StockDamage` / `entities.StockDamageItem` (e.g. `Quantity float64` with `gorm:"type:decimal(18,4)"`, `UnitPriceCents *int64`, `Items []AdHocPurchaseItem` with `gorm:"foreignKey:PurchaseID"`). Register both models in `sqlite.InitSchema`'s `models` slice — no new `migrations/` package.

## Entities

| Entity | Key fields | Notes |
|--------|-----------|-------|
| `AdHocPurchase` | `ID, No, StoreID, OrgNodeID, Kind, Status, TotalAmountCents, Reason, Remark, CreatedBy, CreatedAt, UpdatedAt, Items` | `No` via `shared.GenerateDocNo("AP", now)`; statuses `draft` / `submitted` / `approved`; `Kind` validated to `purchase` \| `registration` in `Create`. |
| `AdHocPurchaseItem` | `ID, PurchaseID, ProductID, Quantity, UnitPriceCents, Remark` | Same shape as `StockDamageItem`. |

## File layout

```
backend/internal/domain/entities/ad_hoc_purchase.go
backend/internal/domain/repositories/ad_hoc_purchase_repository.go        # interface, GetByID/List take *auth.ActorScope
backend/internal/infrastructure/persistence/sqlite/repository/ad_hoc_purchase_repository.go
backend/internal/usecase/adhocpurchase/contract.go                        # Contract + CreateParams (adds Kind) + ItemParam
backend/internal/usecase/adhocpurchase/service.go                         # mirrors stockdamage.Service + orderrequest inbound bridge
backend/internal/usecase/adhocpurchase/service_test.go
backend/internal/interfaces/rest/controllers/supply_chain.go             # add Create/List/Get/Resubmit handlers
backend/internal/interfaces/rest/router/routes/supply_chain.go           # register /ad-hoc-purchases group
backend/internal/infrastructure/persistence/sqlite/schema.go             # add both models to InitSchema
backend/wire.go                                                          # Repos field+provider, service ctor, WithWorkflowEngine, WithCallbacks cases, seedSupplyChainData def, controllers.Repos field
```

## REST surface

```
POST   /api/v1/ad-hoc-purchases
GET    /api/v1/ad-hoc-purchases
GET    /api/v1/ad-hoc-purchases/:id
POST   /api/v1/ad-hoc-purchases/:id/resubmit
```

Controller handlers (`CreateAdHocPurchase` / `ListAdHocPurchases` / `GetAdHocPurchase` / `ResubmitAdHocPurchase`) must reuse `actorScopeFromGin`, `handleSupplyChainCreateError`, `handleDocumentActionError`, `ctx.GetString("user_id")`, and `c.publishLiveSync(scopeDashboard, scopeAudit, scopeInventory)` exactly as the `StockDamage` handlers do. The create body adds `kind` alongside `store_id` / `reason` / `remark` / `items`. Add `INVALID_KIND` to the `handleSupplyChainCreateError` bad-request switch.

## Wire.go integration (study before editing)

1. Add `AdHocPurchases repositories.AdHocPurchaseRepository` to the `Repos` struct and `ProvideRepositories` (and to `controllers.Repos` in `NewControllers`).
2. Construct `adHocPurchaseSvc := ahpUC.NewService(db, repos.AdHocPurchases, repos.Stores, repos.Products, repos.StockMovements, piSvc)` next to `stockDamageSvc` (pass `piSvc` for the inbound bridge).
3. In `WithCallbacks`, add `case "ad_hoc_purchase":` to **both** the approved and rejected switches, dispatching to `adHocPurchaseSvc.HandleWorkflowApproved/Rejected`.
4. Add `if srv, ok := adHocPurchaseSvc.(*ahpUC.Service); ok { srv.WithWorkflowEngine(workflowEngine) }`.
5. Pass `adHocPurchaseSvc` into `controllers.NewControllers` and add the field to `controllers.Controllers` + constructor.
6. In `seedSupplyChainData`, extend the existing `for _, code := range []string{"store_transfer", "stock_damage"}` loop to include `"ad_hoc_purchase"` (its two-node body matches that loop's shape exactly). Keep the `GetActiveByCode == nil` idempotency guard.

## Hard constraints

1. All new DDL is Postgres-ready: `TIMESTAMPTZ` / `NOW()`, `DECIMAL(18,4)` for quantities, `BIGINT` for `*_cents`, named FKs `REFERENCES table(id)`, named indexes `idx_<table>_<col>`, `UNIQUE` on `no`. Tables added to `sqlite.InitSchema`; no `migrations/` package.
2. Repository `GetByID` and `List` MUST accept `*authdomain.ActorScope` and apply `scopes.ApplyStoreScope(actor, "store_id")` — never string-concat `store_id` in the controller.
3. The document MUST go through the existing workflow engine via `engine.Start(ctx, "ad_hoc_purchase", BizRef{Type:"ad_hoc_purchase", ID:doc.ID, OrgNodeID:doc.OrgNodeID}, map[string]any{"total_amount_cents": doc.TotalAmountCents}, createdBy)`. Do not invent a parallel approval mechanism.
4. `Kind` is validated in `Create` (`purchase` | `registration`); invalid → `INVALID_KIND`. `Reason` required → `REASON_REQUIRED`. Empty items → `LINES_REQUIRED`.
5. `HandleWorkflowApproved` branches on `doc.Kind`: `purchase` runs the inbound bridge (CreateDraft → Submit → Approve via `piUC.Contract`, with `shared.WithActorRole(ctx, "buyer")` for the draft/submit steps as `orderrequest` does); `registration` produces no movement. Both set status `approved`. Guard with `if doc.Status != statusSubmitted { return nil }` for idempotency.
6. `HandleWorkflowRejected` returns the document to `draft`. `Resubmit` only acts on `draft` (`INVALID_STATUS` otherwise) and re-`Start`s the workflow.
7. Seeding is idempotent: booting twice must not create a second `ad_hoc_purchase` workflow definition row (rely on the existing `GetActiveByCode` guard).
8. The existing workflow engine, audit schema, and stock-movement schema are read-only dependencies — do not modify them.

## Don't touch

- Frontend code (`ui/**`, `ui/src-vue/**`).
- Existing workflow engine internals and `WorkflowDefinition` body semantics.
- Existing `audit_logs` / `stock_movements` schemas.
- The `order_request` / `store_transfer` / `stock_damage` document behavior (only additive edits to the shared controller/routes/wire files).

## Acceptance checklist

1. ✅ `AutoMigrate` creates `ad_hoc_purchases` and `ad_hoc_purchase_items`; DDL stays Postgres-ready.
2. ✅ A scoped `store_clerk` can create a `kind=purchase` doc; it starts a workflow instance under code `ad_hoc_purchase`.
3. ✅ A `kind=registration` doc with the same items creates no stock movement on approval (record-only verified via movement count delta = 0).
4. ✅ On final `supply_chain_lead` approval of a `kind=purchase` doc, an inbound is produced and inventory increases by the item quantities (verify via `StockMovement` rows).
5. ✅ Rejecting any task returns the document to `draft`; `/resubmit` re-enters the workflow.
6. ✅ Scope isolation: store B clerk cannot `GET` / `List` store A ad-hoc purchases.
7. ✅ `INVALID_KIND` / `REASON_REQUIRED` / `LINES_REQUIRED` map to 400 via `handleSupplyChainCreateError`.
8. ✅ Booting the app twice does not duplicate the seeded `ad_hoc_purchase` workflow definition.
9. ✅ Audit rows are written for `ad_hoc_purchase.created` / `.resubmitted` / `.approved` / `.rejected`.
10. ✅ `go test ./...` passes with coverage for scope isolation, both `kind` branches, and seed idempotency.

## Deliverable format

Return one `unified diff patch` with `a/` `b/` prefixes covering all changed files. Do not write files directly. End with `Verification Notes` (commands run + results) and `Open Questions`.

## Reference docs

- `backend/internal/usecase/stockdamage/service.go` (primary template), `contract.go`
- `backend/internal/usecase/orderrequest/service.go` (`HandleWorkflowApproved` inbound bridge)
- `backend/internal/domain/entities/stock_damage.go`
- `backend/internal/infrastructure/persistence/sqlite/repository/order_request_repository.go` (repo + `scopes.ApplyStoreScope` pattern)
- `backend/internal/interfaces/rest/controllers/supply_chain.go`, `router/routes/supply_chain.go`
- `backend/wire.go` (`seedSupplyChainData`, `WithCallbacks`, `Repos`, service wiring)
- `backend/internal/infrastructure/persistence/sqlite/schema.go`
