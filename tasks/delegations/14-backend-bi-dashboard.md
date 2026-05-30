# Brief 14 — Backend: Multi-dimension cross-table BI dashboard endpoints (v1)

**Assignee:** Codex
**Type:** Backend additive
**Estimated scope:** a small set of parameterized, scope-aware aggregation endpoints + scope-isolation tests, alongside the untouched legacy `/dashboard/*` contract
**Prereqs:** None — `scopes.ApplyStoreScope`, `actorScopeFromGin`, `product_categories` (brief 04), and `freight_records.org_node_id` (brief 06) already exist

## Background

The existing dashboard is a single-tenant, fixed-shape, **global-only** surface. Every query in `backend/internal/interfaces/rest/controllers/dashboard.go` is raw `c.db.Raw(...)` SQL with **zero scope filtering**:

- `loadDashboardMetrics` — pending/completed counts, inventory totals, 30d purchase/sales/profit, receivable/payable outstanding, low-stock count — all aggregated globally across `purchase_inbounds` / `purchase_returns` / `sales_outbounds` / `sales_returns` / `sales_outbound_lines` / `stock_movements` / `settlement_ledgers` / `products`.
- `loadDashboardTrends(days)` — daily purchase/sales/profit buckets (driven by `?days=`), global.
- `loadDashboardHotProducts` — top-5 by sold qty, global.
- `loadDashboardRecentDocuments` — recent docs UNION, global.
- `loadDashboardAlerts(limit)` — low stock / settlement overdue / pending review, global.

None of these reads `ActorScope`. An org-scoped `store_manager` calling `/dashboard/overview` today sees **every store's numbers**. That global leak is the gap this brief closes for the new BI surface — the headline requirement is **scope-safe cross-table aggregation**.

This brief delivers the **curated, scope-safe, cross-table BI** surface. It is distinct from the AI free-form Text-to-SQL feature (briefs 10/11), which is deliberately **single-table only** (the `aiquery` guard rejects `len(stmt.From) != 1`). True cross-table grouped analytics live here; do not duplicate or extend the AI-query path.

## Goal (1 sentence)

A user can request grouped business aggregates sliced by store / region / time-bucket / product / category / supplier-customer across joined documents+lines+master-data, and every series is filtered through `ActorScope` so an org-scoped actor sees only their own stores while a global actor sees all — never the raw global SQL the legacy dashboard uses.

## Scope-column reality (verify before coding — do NOT fabricate joins)

The only tables known to carry a store/org filter column today are those in `aiquery.StaticScopeColumnResolver`:

| table | scope column |
|-------|--------------|
| `order_requests` | `store_id` |
| `store_transfers` | `from_store_id` |
| `stock_damages` | `store_id` |
| `stores` | `id` |
| `freight_records` (brief 06) | `org_node_id` |

The **core PSI document tables the legacy dashboard aggregates** (`purchase_inbounds`, `sales_outbounds`, `purchase_returns`, `sales_returns`, `stock_movements`) are **not** in that resolver and may have **no `store_id` / `org_node_id` column**. Before offering any dimension over them:

1. **Verify** (read the entity structs + `sqlite.InitSchema`) which document/line tables actually carry a store/org column.
2. For a dimension whose backing table **has** the column: implement it, route the filter through `scopes.ApplyStoreScope(actor, "<col>")`.
3. For a dimension whose backing table **lacks** the column: do **NOT** invent a join to fake it. Either (a) add the column as **explicit, declared in-scope work** in this patch (entity field + AutoMigrate + backfill), or (b) **drop that dimension** and record it under `Open Questions` with the exact missing column. Pick one per table and state which in Verification Notes.

## In scope

### Dimensions (offer only those backed by a real, verified scope column)

- **by store** — group by store, scoped via `ApplyStoreScope`.
- **by region** — group by org subtree (org-node ancestry); resolve the actor's accessible org subtree, scope to it.
- **by time bucket** — `day` / `week` / `month` (parameter `bucket=`), over the `occurred_at` window.
- **by product** — join document lines → `products`.
- **by category** — join lines → `products` → `product_categories` tree (brief 04); aggregate at a chosen category depth.
- **by supplier / customer** — group by counterparty.

Cross-table = JOIN across documents + their lines + master data (products/categories/stores) for grouped aggregates. Each dimension is only valid where the backing table is scope-filterable per the rule above.

### Endpoints (you design exact field shapes; keep them chart-ready and consistent with `responses.Success`)

Parameterized aggregation endpoints, e.g.:

```
GET /api/v1/bi/sales?group_by=store&bucket=month&from=&to=
GET /api/v1/bi/purchase?group_by=supplier&from=&to=
GET /api/v1/bi/inventory?group_by=category
```

`group_by` accepts only the verified dimension set; reject unknown/unscopable values with a stable `BadRequest` code (e.g. `UNSUPPORTED_DIMENSION`). Each response returns chart-ready series: a `dimension` label, an ordered `series` of `{ key, label, value_cents | qty | count }` points, and the resolved time window. Keep money in `*_cents`, time UTC RFC3339, consistent with the legacy dashboard structs.

## REST surface

```
GET /api/v1/bi/sales       # ?group_by=&bucket=&from=&to=
GET /api/v1/bi/purchase    # ?group_by=&bucket=&from=&to=
GET /api/v1/bi/inventory   # ?group_by=
```

Register in a new `backend/internal/interfaces/rest/router/routes/bi.go` mirroring `RegisterSupplyChainRoutes`, hung under the same authenticated `/api/v1` group. Reuse the controller pattern from `controllers/supply_chain.go`: `actorScopeFromGin(ctx)`, `responses.Success` / `responses.BadRequest` / `responses.InternalServerError`.

## Hard constraints

1. **Scope-safe is the headline.** Every BI endpoint MUST read `actorScopeFromGin(ctx)` and route every aggregation through the `scopes` package (`scopes.ApplyStoreScope(actor, storeColumn)` or an equivalent org-subtree scope built in the `scopes` package). Global actors (`ScopeModeGlobal`) see all; org/store actors see only their stores/region. **No raw global `c.db.Raw(...)` aggregation** like the legacy dashboard. An org-scoped store-A manager must not see store-B aggregates — this is a hard acceptance test.
2. **Verify scope columns; never fabricate.** Only offer a dimension whose backing table has a real, verified scope column (per the table above + your verification). Missing columns go to declared in-scope work or `Open Questions`, not invented joins.
3. **Do NOT change the legacy `/dashboard/*` contract.** `GetDashboardOverview` / `GetDashboardTrends` / `GetDashboardAlerts` and their JSON shapes are depended on by the existing frontend placeholder and any callers. Add the new `/bi/*` endpoints **alongside**. If you optionally retrofit scope onto the legacy endpoints, it must be **additive and default to current behavior for global actors** so existing callers are byte-compatible; state explicitly whichever you do.
4. **Performance:** aggregation runs over indexed columns. Note expected indexes (e.g. on the scope column, `occurred_at`, and group-by FKs) in Verification Notes; add any missing index via entity tag + AutoMigrate. Keep DDL Postgres-ready (`TIMESTAMPTZ`/`NOW`/`BIGINT`, named index tags). These are read aggregations — no new view/table is expected.
5. Reject unknown `group_by` / `bucket` with a stable `BadRequest` code; never silently fall back to global.

## Don't touch

- The legacy `/dashboard/*` endpoint contracts (shapes, routes) beyond an optional additive scope retrofit that defaults to current behavior.
- `scopes/data_scope.go` internals (consume it; do not weaken it).
- The `aiquery` guard and the AI Text-to-SQL path (briefs 10/11).
- Frontend code.
- Existing workflow / audit / settlement schemas.

## Acceptance checklist

1. ✅ New `/api/v1/bi/sales|purchase|inventory` endpoints return chart-ready grouped series for each supported dimension.
2. ✅ Every BI endpoint reads `ActorScope` and routes aggregation through the `scopes` package; no raw global aggregation SQL.
3. ✅ **Scope isolation holds:** an org-scoped store-A manager's BI results contain only store-A rows; a global actor sees all — proven by a test that seeds two stores and asserts store-A's manager cannot see store-B aggregates.
4. ✅ Region dimension correctly scopes to the actor's org subtree.
5. ✅ Time-bucket `day`/`week`/`month` produce correct buckets over the `from`/`to` window.
6. ✅ Cross-table dimensions (product / category / supplier-customer) join documents+lines+master-data and aggregate correctly.
7. ✅ Only verified-scopable dimensions are offered; unscopable ones are either declared in-scope (column added + migrated + backfilled) or listed in `Open Questions` — no fabricated joins.
8. ✅ Unknown `group_by` / `bucket` is rejected with a stable `BadRequest` code, never a global fallback.
9. ✅ Legacy `/dashboard/*` responses are unchanged for existing callers (or any retrofit is additive and global-default, with a test proving byte-compatibility for global actors).
10. ✅ Expected indexes are present (scope column / `occurred_at` / group-by FKs); DDL stays Postgres-ready.
11. ✅ `go test ./...` passes with coverage for scope isolation (org vs global, store A vs B), each dimension, and time bucketing.

## Deliverable format

Single `unified diff patch` with `a/` `b/` prefixes; do not write files directly. End with `Verification Notes` (which document tables carry a scope column, which dimensions you shipped, which indexes you added) + `Open Questions` (any dimension dropped for a missing column).

## Reference docs

- `backend/internal/interfaces/rest/controllers/dashboard.go` (legacy global queries — the gap)
- `backend/internal/infrastructure/persistence/scopes/data_scope.go` (`ApplyStoreScope`)
- `backend/internal/domain/aiquery/sqlguard_vitess.go` (`StaticScopeColumnResolver` — which tables carry `store_id`)
- `backend/internal/interfaces/rest/controllers/supply_chain.go` (`actorScopeFromGin`, `responses.*`)
- `backend/internal/interfaces/rest/router/routes/dashboard.go` (existing routes) / `routes/supply_chain.go` (registration pattern)
- `backend/internal/infrastructure/persistence/sqlite/schema.go` (`InitSchema` AutoMigrate)
- `tasks/delegations/04-backend-category-coding.md` (`product_categories` tree)
- `tasks/delegations/06-backend-freight-notification.md` (`freight_records.org_node_id`)
- `tasks/delegations/10-backend-ai-query.md` (single-table AI boundary — keep BI distinct)
