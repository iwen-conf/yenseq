# Brief 02 — Backend: Fixed-asset lifecycle module (v3)

**Assignee:** Codex
**Type:** Backend feature (new domain)
**Estimated scope:** 6 new entities + repos + services + REST controllers + workflow seeds
**Prereqs:** None

## What changed vs the previous draft

- This brief no longer depends on `00b-shared-tree-convention.md`; the asset-category contract is self-contained here.
- Repository layout, schema bootstrap, and boot wiring stay aligned with the current repo (`sqlite/repository/`, `sqlite.InitSchema`, `backend/wire.go`).
- `assets.code` remains user-provided in this brief; it is **not** coupled to Brief 04.
- This brief itself is the temporary source of truth for asset lifecycle invariants until a dedicated product doc exists.

## Background

`cloudpsi` already has multi-store scope + workflow infrastructure, but fixed assets were deferred. Build the asset module from zero against the current backend patterns.

## Goal (1 sentence)

A `supply_chain_lead` can register an asset, a user can claim it through workflow approval, anyone can submit a repair that escalates by cost, and `admin` / `owner` can scrap it — every state change is auditable and scope-safe.

## Domain lifecycle invariants (canonical for this brief)

| Transition | Source status | Target status | Trigger |
|------------|---------------|---------------|---------|
| Register | (n/a) | `in_stock` | `POST /assets` |
| Claim approved | `in_stock` | `assigned` | `asset_claim` workflow terminal hook |
| Return | `assigned` | `in_stock` | `POST /asset-claims/:id/return` |
| Repair start | `in_stock` or `assigned` | `under_repair` | `asset_repair` workflow terminal hook |
| Repair complete | `under_repair` | prior status (`in_stock` or `assigned`) | `POST /asset-repairs/:id/complete` |
| Scrap approved | any except `retired` | `retired` | `asset_scrap` workflow terminal hook |

A `retired` asset rejects further claim/repair/scrap submissions with domain error `asset_retired`.

## Asset category contract (self-contained; no shared appendix)

Use an adjacency-list tree plus materialized `path` for **asset categories only**:

```sql
CREATE TABLE asset_categories (
    id          VARCHAR(64) PRIMARY KEY,
    parent_id   VARCHAR(64) REFERENCES asset_categories(id),
    code        VARCHAR(64) NOT NULL,
    name        VARCHAR(128) NOT NULL,
    path        VARCHAR(512) NOT NULL,
    depth       INT NOT NULL,
    status      VARCHAR(32) NOT NULL DEFAULT 'active',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (parent_id, code)
);
CREATE INDEX idx_asset_cat_parent ON asset_categories(parent_id);
CREATE INDEX idx_asset_cat_path   ON asset_categories(path varchar_pattern_ops);
```

Required semantics:
- `code` is an ASCII segment, unique under one parent.
- `path` is built from `code` segments with a leading `/` (example: `/IT/LAPTOP/DEV`).
- `depth` is root=`0`; reject inserts deeper than 5 levels.
- Reparent rewrites `path` + `depth` for the full subtree inside one transaction and rejects cycles.
- Delete is soft only (`status='inactive'`); reject inactivation if active descendants exist or if any active asset still references the category.

## Entities

| Entity | File | Purpose |
|--------|------|---------|
| `AssetCategory` | `backend/internal/domain/entities/asset_category.go` | Asset-only category tree |
| `Asset` | `backend/internal/domain/entities/asset.go` | The physical item with lifecycle status |
| `AssetEvent` | `backend/internal/domain/entities/asset_event.go` | Append-only status timeline |
| `AssetClaim` | `backend/internal/domain/entities/asset_claim.go` | Workflow-tracked claim request |
| `AssetRepair` | `backend/internal/domain/entities/asset_repair.go` | Workflow-tracked repair ticket |
| `AssetScrap` | `backend/internal/domain/entities/asset_scrap.go` | Workflow-tracked retirement request |

## Postgres-ready DDL

Besides `asset_categories`, create the following tables:

```sql
CREATE TABLE assets (
    id              VARCHAR(64) PRIMARY KEY,
    code            VARCHAR(64) NOT NULL UNIQUE,
    name            VARCHAR(128) NOT NULL,
    category_id     VARCHAR(64) NOT NULL REFERENCES asset_categories(id),
    org_node_id     VARCHAR(64) NOT NULL REFERENCES org_nodes(id),
    store_id        VARCHAR(64) REFERENCES stores(id),
    holder_user_id  VARCHAR(36) REFERENCES users(id),
    status          VARCHAR(32) NOT NULL,
    purchase_date   DATE,
    purchase_cost_cents BIGINT,
    supplier_id     VARCHAR(64) REFERENCES suppliers(id),
    warranty_until  DATE,
    spec_json       JSONB,
    remark          VARCHAR(1024),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_assets_status   ON assets(status);
CREATE INDEX idx_assets_org      ON assets(org_node_id);
CREATE INDEX idx_assets_store    ON assets(store_id);
CREATE INDEX idx_assets_holder   ON assets(holder_user_id);
CREATE INDEX idx_assets_category ON assets(category_id);

CREATE TABLE asset_events (
    id            VARCHAR(64) PRIMARY KEY,
    asset_id      VARCHAR(64) NOT NULL REFERENCES assets(id),
    event_type    VARCHAR(32) NOT NULL,
    from_status   VARCHAR(32),
    to_status     VARCHAR(32) NOT NULL,
    actor_user_id VARCHAR(36) NOT NULL,
    biz_ref_type  VARCHAR(32),
    biz_ref_id    VARCHAR(64),
    payload_json  JSONB,
    occurred_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_asset_events_asset ON asset_events(asset_id, occurred_at);

CREATE TABLE asset_claims (
    id            VARCHAR(64) PRIMARY KEY,
    no            VARCHAR(64) NOT NULL UNIQUE,
    asset_id      VARCHAR(64) NOT NULL REFERENCES assets(id),
    requester_id  VARCHAR(36) NOT NULL REFERENCES users(id),
    org_node_id   VARCHAR(64) NOT NULL REFERENCES org_nodes(id),
    expected_return_date DATE,
    purpose       VARCHAR(1024),
    status        VARCHAR(32) NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_asset_claims_status ON asset_claims(status);

CREATE TABLE asset_repairs (
    id            VARCHAR(64) PRIMARY KEY,
    no            VARCHAR(64) NOT NULL UNIQUE,
    asset_id      VARCHAR(64) NOT NULL REFERENCES assets(id),
    requester_id  VARCHAR(36) NOT NULL REFERENCES users(id),
    org_node_id   VARCHAR(64) NOT NULL REFERENCES org_nodes(id),
    problem       VARCHAR(2048) NOT NULL,
    vendor        VARCHAR(256),
    estimated_cost_cents BIGINT,
    actual_cost_cents    BIGINT,
    status        VARCHAR(32) NOT NULL,
    prior_asset_status VARCHAR(32),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_asset_repairs_status ON asset_repairs(status);

CREATE TABLE asset_scraps (
    id            VARCHAR(64) PRIMARY KEY,
    no            VARCHAR(64) NOT NULL UNIQUE,
    asset_id      VARCHAR(64) NOT NULL REFERENCES assets(id),
    requester_id  VARCHAR(36) NOT NULL REFERENCES users(id),
    org_node_id   VARCHAR(64) NOT NULL REFERENCES org_nodes(id),
    reason        VARCHAR(2048) NOT NULL,
    residual_value_cents BIGINT,
    status        VARCHAR(32) NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_asset_scraps_status ON asset_scraps(status);
```

`assets.code` is user-provided in this brief. Enforce uniqueness only; any asset barcode auto-generation is future work.

## File layout (current repo convention)

```
backend/internal/domain/entities/
backend/internal/domain/repositories/
backend/internal/infrastructure/persistence/sqlite/repository/
backend/internal/usecase/asset/
backend/internal/interfaces/rest/controllers/asset.go
backend/internal/interfaces/rest/router/routes/asset.go
backend/internal/infrastructure/persistence/sqlite/schema.go
backend/wire.go
```

Schema bootstrap follows the current pattern: add the 6 entities to `sqlite.InitSchema` and wire any idempotent seed helper from `backend/wire.go`. Do **not** introduce a `migrations/` package.

## Workflow definitions to seed

Seed three workflow definitions through an idempotent helper called from `wire.go` after `InitSchema`:

1. **`asset_claim` v1**
   - `store_manager_review` (`role=store_manager`, `scope=same_store`)
   - `admin_review` (`role=admin`, `scope=global`)
   - terminal hook writes `asset_events('assigned')`, sets `assets.holder_user_id`, and flips `status='assigned'`

2. **`asset_repair` v1**
   - `store_manager_review`
   - conditional `estimated_cost_cents > 100000` => `admin_review`
   - terminal hook records `prior_asset_status`, writes `asset_events('repair_started')`, sets `assets.status='under_repair'`
   - `POST /asset-repairs/:id/complete` writes `asset_events('repair_completed')` and restores `assets.status` from `prior_asset_status`

3. **`asset_scrap` v1**
   - `store_manager_review`
   - `admin_review`
   - `owner_approve`
   - terminal hook writes `asset_events('scrapped')`, sets `assets.status='retired'`

## REST surface (under `/api/v1`)

```
GET    /asset-categories
POST   /asset-categories
PATCH  /asset-categories/:id
POST   /asset-categories/:id/reparent
POST   /asset-categories/:id/inactivate

POST   /assets
GET    /assets
GET    /assets/:id
GET    /assets/by-code/:code
PATCH  /assets/:id

POST   /asset-claims
GET    /asset-claims
GET    /asset-claims/:id
POST   /asset-claims/:id/resubmit
POST   /asset-claims/:id/return

POST   /asset-repairs
GET    /asset-repairs
GET    /asset-repairs/:id
POST   /asset-repairs/:id/resubmit
POST   /asset-repairs/:id/complete

POST   /asset-scraps
GET    /asset-scraps
GET    /asset-scraps/:id
POST   /asset-scraps/:id/resubmit
```

Asset list/detail responses include category `path`, current holder `user_name`, and current store `name` in the response payload.

## Asset detail response shape (frontend dependency)

```json
{
  "asset": {
    "id": "...",
    "code": "...",
    "name": "...",
    "status": "...",
    "category": {"id": "...", "path": "/IT/LAPTOP", "name": "笔记本"},
    "holder": {"user_id": "...", "name": "..."},
    "store": {"id": "...", "name": "..."}
  },
  "events": [
    {
      "id": "...",
      "event_type": "assigned",
      "from_status": "in_stock",
      "to_status": "assigned",
      "actor": {"user_id": "...", "name": "..."},
      "biz_ref_type": "AssetClaim",
      "biz_ref_id": "...",
      "occurred_at": "..."
    }
  ]
}
```

## Hard constraints

1. Every new repository read method (`GetByID`, `List`, `GetByCode`, timeline/event queries) must accept `*auth.ActorScope` and apply scope below the handler layer. Do not leave scope enforcement to controllers.
2. `assets.status` transitions only through one transactional path that updates `assets` and inserts `asset_events` together.
3. Workflow terminal hooks live in the asset services, not in the workflow engine internals.
4. Audit every status transition into the existing `audit_logs` with asset-specific action constants.
5. Add the 6 entities to `sqlite.InitSchema`; do not invent a new migration runner.
6. `assets.code` is user-provided and only needs uniqueness in this brief. It is not coupled to Brief 04, which covers product SKU coding only. Any asset barcode auto-generation is future work.
7. This brief is the temporary source of truth for the asset lifecycle invariants above. Do not cite a non-existent `docs/asset-management.md` as if it already existed.
8. Do not create or depend on a new shared tree appendix; 02 and 04 must remain independently dispatchable.

## Don't touch

- Existing PSI usecases (`purchase_inbound` etc.)
- Workflow engine internals
- Frontend code
- `lzc-manifest.yml`

## Acceptance checklist

1. ✅ `go test ./...` passes from a fresh checkout.
2. ✅ Fresh boot creates all 6 new tables through `InitSchema`; running boot twice does not duplicate workflow seed rows.
3. ✅ Same DDL applies cleanly on Postgres 14 (manual verification in `Verification Notes`).
4. ✅ `POST /asset-claims` as `store_clerk` starts workflow and generates a `store_manager_review` pending task.
5. ✅ Final approval of `asset_claim` updates `holder_user_id`, flips `status='assigned'`, and inserts one `asset_events('assigned')` row in one transaction.
6. ✅ `POST /asset-repairs` with `estimated_cost_cents=200000` routes to `admin_review`.
7. ✅ `POST /asset-repairs/:id/complete` restores the prior status correctly for both `in_stock` and `assigned` cases.
8. ✅ Final approval of `asset_scrap` sets `status='retired'`; a later claim attempt returns `asset_retired`.
9. ✅ A `store_clerk` of store B cannot see assets whose `store_id` belongs to store A.
10. ✅ Reparent updates `path` + `depth` for the full subtree and rejects cycles.
11. ✅ Inactivation rejects categories with active descendants or active assets and returns `asset_category_in_use`.
12. ✅ Tests cover happy path / rejection / scope isolation for claim, repair, scrap, and the transactional `asset_events` path.

## Deliverable format

`unified diff patch`. End with `Verification Notes` + `Open Questions`.

## Reference docs

- `docs/supply-chain-extension.md`
- `backend/internal/usecase/orderrequest/service.go`
- `backend/internal/infrastructure/persistence/sqlite/repository/order_request_repository.go`
- `backend/internal/infrastructure/persistence/sqlite/schema.go`
- `backend/internal/usecase/workflow/service.go`
- `backend/wire.go`
