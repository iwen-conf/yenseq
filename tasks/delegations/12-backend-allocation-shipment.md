# Brief 12 — Backend: 配货 / 发货 as explicit allocation + shipment steps (v1)

**Assignee:** Codex
**Type:** Backend additive (HIGH regression risk — read § Hard constraints before writing a line)
**Estimated scope:** one `shipments` table + a shipment usecase service + REST endpoints + wiring the order_request / store_transfer approved hooks to a shipment seam (instead of immediate inventory write) + minimal test updates
**Prereqs:** None (builds on the existing supply-chain documents, workflow engine, and scope middleware already in the repo)

## Background

Today the supply-chain fulfillment collapses 配货/发货/收货 into a single invisible step:

- `internal/usecase/orderrequest/service.go` `HandleWorkflowApproved` (lines 150-205): on final workflow approval it builds inbound lines, then calls `s.inbound.CreateDraft(...)` → `s.inbound.Submit(...)` → `s.inbound.Approve(...)` and immediately sets `doc.Status = statusFulfilled` (`"fulfilled"`; constants `statusDraft`/`statusSubmitted`/`statusFulfilled` at lines 21-26). There is no allocation or shipment record — goods just appear.
- `internal/usecase/storetransfer/service.go` `HandleWorkflowApproved` (lines 153-231): on approval it builds BOTH `STORE_TRANSFER_OUT` and `STORE_TRANSFER_IN` `entities.StockMovement` rows in one slice and writes them together via `s.movements.CreateMany(ctx, movements)` (lines 190-223), then sets `statusFulfilled`. Goods teleport from the source warehouse to the destination warehouse with no in-transit state.

The requirement is the real-world flow: 门店下单 → 公司审批 → 供应链配货 → 发货 → 门店收货 → 入库. 配货 (supply_chain_lead allocates/picks) and 发货 (ships, creating an auditable in-transit shipment) and 门店收货 (store receives) must become VISIBLE, auditable steps.

`entities.StockMovement` (`internal/domain/entities/stock_movement.go`) carries `MovementType` strings already in use: `INBOUND_PURCHASE`, `STORE_TRANSFER_OUT`, `STORE_TRANSFER_IN`, `STOCK_DAMAGE`. Use the canonical scope-aware usecase template at `internal/usecase/stockdamage/service.go` (Service struct, `NewService`, `WithWorkflowEngine`, `Create`/`Resubmit`/`Get`/`List`/`HandleWorkflowApproved`/`HandleWorkflowRejected`, `pickScopedStore`).

## Goal (1 sentence)

Introduce a `shipment` record as an ADDITIVE layer between "workflow approved" and "final inventory write" so that order_request fulfillment and store_transfer movement each pass through visible `allocating → shipped → received` states — without rewriting the existing inventory-write logic and without breaking any existing order_request / store_transfer test.

## Lifecycle / state machine

A shipment is the bridge between an approved supply-chain document and its inventory effect. Each shipment owns the `biz_type` + `biz_id` of its parent document.

### Shipment record states

| Source status | Target status | Trigger (REST + actor role) | Side effect |
|---------------|---------------|-----------------------------|-------------|
| (none)        | `allocating`  | workflow `approved` hook fires for the parent doc (see § Workflow integration) | shipment row created; parent doc moves to a new `allocating` status, NOT `fulfilled` |
| `allocating`  | `shipped`     | `POST /shipments/:id/ship` by `supply_chain_lead` | writes the OUT movement only (`STORE_TRANSFER_OUT` for transfers; nothing yet for order_request — see below); stamps `shipped_at`/`shipped_by` |
| `shipped`     | `received`    | `POST /shipments/:id/receive` by `store_manager`/`store_clerk` of the receiving store | writes the IN movement (`STORE_TRANSFER_IN` for transfers) OR drives the existing inbound (order_request); stamps `received_at`/`received_by`; parent doc moves to `fulfilled` |

`POST /shipments/:id/allocate` (optional) may capture pick/allocation detail while in `allocating`, but the state transition that matters is ship → receive.

### Parent-document status additions

Add two statuses to BOTH order_request and store_transfer alongside the existing `draft`/`submitted`/`fulfilled`:

- `allocating` — workflow approved, shipment created, awaiting ship
- `shipped` — shipment dispatched, awaiting store receipt

`fulfilled` now means "received + inventory written", i.e. it is reached on `POST /shipments/:id/receive`, not on workflow approval. The `submitted → fulfilled` jump is removed for the new flow; document this as an intentional test change (see § Hard constraints #2).

## Shipment table (Postgres-ready DDL — add to `sqlite.InitSchema`, NO migrations package)

```sql
CREATE TABLE shipments (
    id            VARCHAR(64) PRIMARY KEY,
    no            VARCHAR(64) NOT NULL,
    biz_type      VARCHAR(32) NOT NULL,                       -- 'order_request' | 'store_transfer'
    biz_id        VARCHAR(64) NOT NULL,
    org_node_id   VARCHAR(64) NOT NULL,
    from_store_id VARCHAR(64),                                -- source store (transfers); null/HQ for order_request
    to_store_id   VARCHAR(64) NOT NULL,                       -- receiving store
    status        VARCHAR(32) NOT NULL DEFAULT 'allocating',  -- allocating | shipped | received
    carrier       VARCHAR(128),
    tracking_no   VARCHAR(128),
    remark        VARCHAR(1024),
    allocated_by  VARCHAR(64),
    allocated_at  TIMESTAMPTZ,
    shipped_by    VARCHAR(64),
    shipped_at    TIMESTAMPTZ,
    received_by   VARCHAR(64),
    received_at   TIMESTAMPTZ,
    created_by    VARCHAR(64) NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_shipments_org   FOREIGN KEY (org_node_id)   REFERENCES org_nodes(id),
    CONSTRAINT fk_shipments_to    FOREIGN KEY (to_store_id)   REFERENCES stores(id),
    CONSTRAINT uq_shipments_biz   UNIQUE (biz_type, biz_id)
);
CREATE INDEX idx_shipments_biz    ON shipments(biz_type, biz_id);
CREATE INDEX idx_shipments_org    ON shipments(org_node_id);
CREATE INDEX idx_shipments_status ON shipments(status);
CREATE INDEX idx_shipments_to     ON shipments(to_store_id);
```

The `UNIQUE (biz_type, biz_id)` makes shipment creation idempotent per parent document — re-firing the approved hook must not create a second shipment.

## REST surface

```
GET    /api/v1/shipments
GET    /api/v1/shipments/:id
POST   /api/v1/shipments/:id/allocate   # optional pick detail; allocating -> allocating, scope: supply_chain_lead
POST   /api/v1/shipments/:id/ship       # allocating -> shipped,  scope: supply_chain_lead   (writes OUT movement)
POST   /api/v1/shipments/:id/receive    # shipped -> received,    scope: store_manager/store_clerk of to_store (writes IN / drives inbound, doc -> fulfilled)
```

No `POST /shipments` create endpoint is exposed: shipments are born only from the workflow approved hook, never hand-created. List/detail GETs and every action enforce `ActorScope` BELOW the controller (in the usecase), never controller SQL. Register routes in `internal/interfaces/rest/router/routes/supply_chain.go` next to the existing `order-requests` / `store-transfers` groups; add controller methods in `internal/interfaces/rest/controllers/supply_chain.go` mirroring the existing `actorScopeFromGin(ctx)` + `responses.*` + `c.publishLiveSync(...)` pattern, and reuse `handleDocumentActionError` for state-machine errors.

## Workflow integration (be precise — this is the regression seam)

`wire.go` lines 360-387 register the engine's approved/rejected callbacks via `srv.WithCallbacks(...)`, switching on `inst.BizType`:

- `case "order_request"`: today calls `orderRequestSvc.HandleWorkflowApproved`. KEEP this call. Change the BODY of `HandleWorkflowApproved` so that instead of driving the inbound and setting `fulfilled`, it creates a shipment (`status='allocating'`, `to_store_id = doc.StoreID`) and sets `doc.Status = "allocating"`. The existing inbound-driving code (build lines → `CreateDraft`/`Submit`/`Approve`) MOVES into the shipment service's `Receive` path, called on `POST /shipments/:id/receive`. The `piUC.Contract` dependency therefore moves to (or is shared with) the shipment service.
- `case "store_transfer"`: same shape — `HandleWorkflowApproved` creates a shipment (`from_store_id`/`to_store_id` from the doc) and sets `doc.Status = "allocating"`. The OUT movement write moves to shipment `Ship`; the IN movement write moves to shipment `Receive`.
- `stock_damage`: UNCHANGED. It is single-store, has no shipment, and must keep writing its movement on approval.

Assemble the new shipment service in `wire.go` alongside `orderRequestSvc`/`storeTransferSvc` (it needs `db`, the shipments repo, stores repo, products repo, stock-movements repo, and the `piUC.Contract`), pass it into `controllers.NewControllers` + `controllers.Repos`, and add `Shipments repositories.ShipmentRepository` to both the `Repos` struct (line 290) and `ProvideRepositories` (line 310). Wire its `WithWorkflowEngine` only if it needs to read the engine (likely not).

## Stock movements — split, never both at once (new flow)

- store_transfer: 发货 (`Ship`) writes ONLY the `STORE_TRANSFER_OUT` movement; 收货 (`Receive`) writes ONLY the `STORE_TRANSFER_IN` movement. The old single `CreateMany` of two movements at approval time is GONE for the new flow.
- order_request: 发货 (`Ship`) writes no stock movement (goods leave a notional HQ/supply pool, out of inventory scope); 收货 (`Receive`) drives the existing purchase-inbound contract (`CreateDraft`/`Submit`/`Approve`) exactly as the old `HandleWorkflowApproved` did, producing the `INBOUND_PURCHASE` effect.
- Reuse the existing `entities.StockMovement` shape and existing `MovementType` strings. Do NOT invent a new in-transit movement type unless you justify it in Open Questions; the shipment row itself is the in-transit record.

## Hard constraints

1. **ADDITIVE, NOT REWRITE.** Insert the shipment layer between "workflow approved" and "final inventory write". Do not rewrite the inbound contract or the movement entity. The inbound-driving and movement-writing CODE moves to the shipment service's `Ship`/`Receive`, but its logic (line building, pricing fallback to `product.DefaultPurchasePriceCents`, `math.Round` qty, scope checks) is preserved verbatim.
2. **Existing tests must still pass — update them MINIMALLY and intentionally.** Two tests assert the OLD collapsed behavior and WILL need surgical updates because the side effect now happens on `Receive`, not on approval:
   - `internal/usecase/orderrequest/service_test.go` `TestHandleWorkflowApprovedFulfillsAndDrivesInbound` (lines 322-353) asserts `inbound.createCalled==1 && submitCalled==1 && approveCalled==1` and `status==statusFulfilled` immediately after `HandleWorkflowApproved`. After your change, `HandleWorkflowApproved` yields `status=="allocating"` and ZERO inbound calls; the inbound calls + `fulfilled` happen after a follow-up `Ship` then `Receive`. Update this test to drive the full shipment path and re-assert the same final invariants (inbound called once, doc fulfilled) at the new point.
   - `internal/usecase/storetransfer/service_test.go` `TestStoreTransferHandleWorkflowApprovedWritesBilateralMovements` (lines 152-202) asserts BOTH movements exist and `status==statusFulfilled` right after approval. After your change, approval yields one shipment + `status=="allocating"` and zero movements; the OUT appears after `Ship`, the IN + `fulfilled` after `Receive`. Update to walk ship→receive and re-assert the same bilateral-movement invariants at the new points.
   - ALL OTHER tests in both files (`TestPickScopedStore`, `TestBuildItemsValidation`, `TestCreateHappyPathStartsWorkflow`, `TestCreateForbidsForeignStore`, `TestResubmit*`, `TestHandleWorkflowRejectedRollsBackToDraft`, the store_transfer Create/buildItems/resubmit/reject tests) MUST pass UNCHANGED. If your change forces any of these to change, you have over-reached — stop and reconsider.
3. **Rejection path unchanged.** `HandleWorkflowRejected` for both docs still rolls back to `draft`; no shipment is created on reject.
4. Every shipment list/detail read and every action (`allocate`/`ship`/`receive`) enforces `ActorScope` in the usecase (mirror `pickScopedStore` / scope-filtered list from the stockdamage template). No SQL in controllers.
5. State-machine guards: `Ship` only from `allocating`, `Receive` only from `shipped`; wrong state returns a stable error string (e.g. `INVALID_STATUS`) handled by `handleDocumentActionError`. Receiving is restricted to the `to_store_id` store's members.
6. Shipment creation is idempotent via `UNIQUE (biz_type, biz_id)`; a re-fired approved hook must no-op, not error or double-create.
7. Postgres-ready DDL only (TIMESTAMPTZ / NOW() / BIGINT / named FK / named index / composite UNIQUE), added to `sqlite.InitSchema`. NO migrations package, NO feature flag shim.
8. Write audit rows for each transition (`shipment.allocated` / `shipment.shipped` / `shipment.received`) via the existing `shared.WriteAuditLog` helper, mirroring the stockdamage service's `writeAudit`.

## Don't touch

- `internal/usecase/purchaseinbound` / `salesoutbound` / `salesreturn` / `purchasereturn` / `stockcount` / `stockadjust` usecase internals — the shipment layer wraps order_request / store_transfer ONLY, and consumes the inbound contract as-is.
- `internal/usecase/stockdamage` behavior (it has no shipment; keep its approval → movement write intact).
- Workflow engine internals (`internal/usecase/workflow`) — reuse `WithCallbacks`, do not modify the engine.
- `audit_logs` / `audit_changes` schema.
- Frontend code (`ui/**`).

## Acceptance checklist

1. ✅ AutoMigrate creates `shipments`; DDL stays Postgres-ready; no migrations package added.
2. ✅ order_request final workflow approval creates exactly one `allocating` shipment and sets the doc to `allocating` (NOT `fulfilled`); zero inbound calls at this point.
3. ✅ store_transfer workflow approval creates exactly one `allocating` shipment and sets the doc to `allocating`; zero stock movements at this point.
4. ✅ `POST /shipments/:id/ship` (supply_chain_lead) moves `allocating → shipped`; for a transfer it writes ONLY the `STORE_TRANSFER_OUT` movement; for an order_request it writes none.
5. ✅ `POST /shipments/:id/receive` (store_manager/store_clerk of `to_store`) moves `shipped → received`; for a transfer it writes ONLY `STORE_TRANSFER_IN`; for an order_request it drives the inbound contract once; the parent doc reaches `fulfilled`.
6. ✅ Bilateral-movement invariant for transfers still holds end-to-end (one OUT at the source warehouse, one IN at the destination warehouse, correct signs/qty) — just split across ship/receive.
7. ✅ inbound-driving invariant for order_requests still holds end-to-end (CreateDraft/Submit/Approve each called once, correct lines/qty/price) — just deferred to receive.
8. ✅ Re-firing the approved hook for the same doc does not create a second shipment (idempotent UNIQUE).
9. ✅ State-machine guards reject ship-from-non-allocating and receive-from-non-shipped with a stable error.
10. ✅ Scope isolation: a store B clerk cannot receive a shipment whose `to_store_id` is store A; supply_chain_lead scope governs ship.
11. ✅ `stock_damage` approval still writes its movement immediately (regression guard).
12. ✅ The two collapsed-behavior tests are updated to walk the new ship→receive path and re-assert the same final invariants; ALL other order_request / store_transfer tests pass UNCHANGED.
13. ✅ `go test ./...` passes (existing + new shipment scope / state-machine / regression tests).

## Deliverable format

Return ONE `unified diff patch` with `a/` `b/` prefixes covering all changed files (entity, repo, usecase, controller, route, wire, schema, tests). Do not write files directly. End with `Verification Notes` (commands run + results) and `Open Questions`.

Put in Open Questions: "Should the legacy single-step (approve → inventory in one shot) behavior be preserved behind a flag for backward compatibility?" — note that this project dislikes feature-flag shims, so the recommended answer is NO: prefer a clean additive state machine where the side effect always flows through ship→receive, and update the two affected tests rather than branch on a flag.

## Reference docs

- `backend/internal/usecase/orderrequest/service.go` (collapse point: `HandleWorkflowApproved` lines 150-205)
- `backend/internal/usecase/storetransfer/service.go` (collapse point: `HandleWorkflowApproved` lines 153-231)
- `backend/internal/usecase/stockdamage/service.go` (canonical scope-aware usecase template)
- `backend/internal/usecase/orderrequest/service_test.go` / `backend/internal/usecase/storetransfer/service_test.go` (tests to update minimally)
- `backend/internal/domain/entities/stock_movement.go` (movement entity + MovementType strings)
- `backend/wire.go` (WithCallbacks switch lines 360-387; Repos struct line 290; ProvideRepositories line 310)
- `backend/internal/interfaces/rest/controllers/supply_chain.go` / `backend/internal/interfaces/rest/router/routes/supply_chain.go` (controller/route patterns)
- `backend/internal/infrastructure/persistence/sqlite/schema.go` (InitSchema AutoMigrate list)
- `docs/supply-chain-extension.md`
