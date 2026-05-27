# Brief 03 — Frontend: Fixed-asset pages (v3)

**Assignee:** Gemini
**Type:** Frontend implementation
**Estimated scope:** ~5 route modules under `ui/src/features/assets/`
**Prereqs:** Brief 02 merged

## What changed vs the earlier rewrite

This brief still keeps the v2 corrections:
- no invented asset-specific permission keys
- no asset photo upload until the backend has a persistence contract
- explicit route registration in `ui/src/app/router.tsx`

Newly re-verified against the repo:
- the frontend role mirrors are still legacy-only in `ui/src/types/api.ts`, `ui/src/shell/topbar/user-menu.tsx`, and `ui/src/shell/sidebar/nav-items.ts`
- update those mirrors as part of this brief before wiring role-based asset gating
- keep asset-specific shared components local to this feature; do **not** depend on Brief 01 components

## Background

Brief 02 ships the backend fixed-asset module. This brief delivers the React 19 UI.

## Goal (1 sentence)

A user can browse the asset registry under their scope, view an asset timeline, submit claim/repair/scrap requests with approval previews, and look up an asset by barcode.

## In-scope pages (under `ui/src/features/assets/`)

1. **`registry/`** — list + category-tree filter + table (code / name / category path / status / holder / store)
2. **`registry/[id]/`** — detail: basic info + status badge + event timeline + action buttons
3. **`registry/new/`** — admin-only registration form (`spec_json` editor; **no photo upload in this brief**)
4. **`claims/`** + **`claims/[id]/`** — list + draft editor + detail
5. **`repairs/`** + **`repairs/[id]/`** — list + draft editor + detail + 完成维修 form
6. **`scraps/`** + **`scraps/[id]/`** — list + draft editor + detail
7. **`categories/`** — admin-only category tree CRUD (add/edit/inactivate + parent-picker reparent dialog)

## Shared components

- **`<AssetStatusBadge status="..." />`**
- **`<AssetEventTimeline events={...} />`**
- **`<CategoryTreePicker />`** consuming `/asset-categories`
- **`<BarcodeLookupInput />`** with a scan trigger slot (Brief 05 wires the actual scanner)
- **`ui/src/features/assets/gating.ts`** centralizing role + ownership rules

## API client

Add `ui/src/lib/api/resources/assets.ts`, mirroring `auth.ts` style (`envelope` + `AxiosRequestConfig` + typed wrappers around Brief 02's REST surface).

## Role mirror prerequisite (in scope)

Before asset routing/gating compiles cleanly, extend the client-side role mirrors to include:
- `store_clerk`
- `store_manager`
- `product_lead`
- `operations_lead`
- `supply_chain_lead`

Make those updates in the frontend role/type/nav helpers that still assume `buyer` / `seller` / `warehouse_clerk` only.

## UX rules

### Status badge colors

| Status | Color |
|--------|-------|
| `in_stock` | blue |
| `assigned` | green |
| `under_repair` | orange |
| `retired` | gray |

### Action button gating (role + ownership)

| Action | Visible when |
|--------|--------------|
| 提交领用 | `status='in_stock'` AND `user.role IN ('store_clerk','store_manager','supply_chain_lead','admin','owner')` |
| 归还 | `status='assigned'` AND (`user.id == asset.holder_user_id` OR `user.role IN ('supply_chain_lead','admin','owner')`) |
| 提交维修 | `status IN ('in_stock','assigned')` AND `user.role IN ('store_clerk','store_manager','supply_chain_lead','admin','owner')` |
| 提交报废 | `status != 'retired'` AND `user.role IN ('store_manager','supply_chain_lead','admin','owner')` |
| 编辑基础信息 | `user.role IN ('admin','owner')` |
| 类目 CRUD | `user.role IN ('admin','owner')` |

If backend later adds dedicated asset capabilities, swap these checks in **one** place (`gating.ts`) instead of scattering permission logic across components.

### Other UX

1. Submit confirmation preview before every mutation.
2. Drafts persist to `localStorage`; reload prompts recovery.
3. Retired assets show disabled action buttons with tooltip `已报废，无法操作`.
4. Category subtree filtering can be server-driven (`path LIKE`) or client-driven on the loaded tree; pick one and document it.

## Out of scope

- Photo upload
- Barcode scanner implementation itself (`05`)
- Asset depreciation / accounting
- BI dashboards

## Don't touch

- `ui/src-vue/**`
- Backend Go code

## Acceptance checklist

1. ✅ The frontend role union / role labels / nav helpers are updated so supply-chain roles render correctly.
2. ✅ Admin can build a 3-level asset category tree and register an asset under a leaf.
3. ✅ Registry filtering by category subtree works.
4. ✅ `store_clerk` submits a claim -> same-store `store_manager` approves -> `admin` approves -> asset detail shows `holder=clerk`, `status=assigned`, and a correct event timeline.
5. ✅ A repair with `estimated_cost_cents > 100000` routes to `admin_review`.
6. ✅ Completing a repair restores the prior asset status for both `in_stock` and `assigned` cases.
7. ✅ Scrap workflow ends with `status='retired'`; subsequent claim UI is disabled.
8. ✅ `<BarcodeLookupInput>` calls `/api/v1/assets/by-code/:code`, navigates on hit, and shows toast on miss.
9. ✅ Routes are registered in `ui/src/app/router.tsx` and reachable from sidebar/nav.
10. ✅ `cd ui && npm run typecheck && npm run build` pass.
11. ✅ At least 2 Playwright specs cover admin register/scrap and multi-user claim flow.

## Deliverable format

`unified diff patch`. End with `Verification Notes` + `Open Questions`.

## Reference docs

- `tasks/delegations/02-backend-fixed-asset.md`
- `ui/src/features/master-data/products/`
- `ui/src/lib/api/resources/auth.ts`
- `ui/src/app/router.tsx`
- `docs/rewrite-frontend/03-architecture.md` / `06-state-management.md`
