# Brief 16 — Frontend: Supply-chain role mirror + store/HQ portal grouping (v1)

**Assignee:** Gemini
**Type:** Frontend foundation (unblocks 09 / 13 role gating)
**Estimated scope:** role union + permission matrix mirror + nav portal grouping + role landing
**Prereqs:** None (backend roles already shipped)

## Why this brief exists

The backend already ships the six supply-chain roles (`store_clerk` / `store_manager` / `product_lead` / `operations_lead` / `supply_chain_lead` plus `owner` / `admin`) and seeds real users for them (see `backend/wire.go::seedSupplyChainData`). The frontend has **not** caught up: `ui/src/types/api.ts` still declares only the legacy union `owner | admin | buyer | seller | warehouse_clerk | auditor`, `AdminConsolePermissionMatrix` enumerates only those six, and `ui/src/shell/sidebar/nav-items.ts` gates on the legacy set. Any supply-chain user logging in today renders with raw role strings and ungated nav.

The product requirement asks for a **管理员端 / 门店端 双端口**. The locked decision is: **one Web app with role-driven portals**, not two builds. This brief delivers that role mirror + portal grouping so subsequent supply-chain briefs (09 ad-hoc purchase, 13 allocation/shipment) can gate cleanly instead of each re-patching the role union.

## Goal (1 sentence)

Every seeded role logs in to a correct, role-appropriate portal — store roles land on a 门店视图 (own-store documents/ordering/damage/count), HQ/supply-chain roles land on a 总部视图 (approvals/allocation/BI/master-data) — with the client-side role union and permission matrix fully mirroring the backend.

## In scope

### 1. Role union + types (`ui/src/types/api.ts`)

Extend `UserRole` to include the supply-chain roles:

```ts
export type UserRole =
  | 'owner' | 'admin'
  | 'buyer' | 'seller' | 'warehouse_clerk' | 'auditor'   // legacy, keep
  | 'store_clerk' | 'store_manager'
  | 'product_lead' | 'operations_lead' | 'supply_chain_lead'
```

Do **not** remove the legacy roles — existing seeds/users still use them. `User.role` stays `UserRole | string` for forward compatibility.

`AdminConsolePermissionMatrix` currently hard-keys the six legacy roles. Make the supply-chain roles representable without breaking the existing admin-console screen:
- Verify the real backend shape first by reading `backend/internal/interfaces/rest/controllers/admin_console.go` and the `AdminConsoleSettings` response. `GET /api/v1/me` unwraps to a **raw `User`** (no `{ user: ... }` envelope, no `user_store_memberships`, no browser-visible `actorScope`) — do not assume membership data is available client-side.
- If the backend matrix does not yet enumerate supply-chain roles, model them as optional keys (`Partial`) rather than inventing a backend contract. Put any matrix-shape mismatch in Open Questions; do not block this brief on backend RBAC expansion.

### 2. Role label + topbar (`ui/src/shell/topbar/user-menu.tsx`)

Add Chinese display labels for the new roles (店员 / 店长 / 产品负责人 / 运营负责人 / 供应链负责人). Verify the current label source before editing; reuse the existing label map rather than scattering literals.

### 3. Portal grouping (`ui/src/shell/sidebar/nav-items.ts`)

Group nav into a **门店视图** and a **总部视图** using the existing `roles` / `requires` gating fields on `NavItem` / `NavLeaf` (do not invent a new gating mechanism). Recommended visibility:

| Group | Section | Visible when `user.role IN` |
|-------|---------|------------------------------|
| 门店视图 | 订货请求 | store_clerk, store_manager, product_lead, operations_lead, supply_chain_lead, admin, owner |
| 门店视图 | 报损 | store_clerk, store_manager, supply_chain_lead, admin, owner |
| 门店视图 | 门店间调货 | store_manager, supply_chain_lead, admin, owner |
| 门店视图 | 我的待办 | all authenticated |
| 总部视图 | 审批 / 配货发货 | supply_chain_lead, admin, owner |
| 总部视图 | 经营看板 (BI) | product_lead, operations_lead, supply_chain_lead, admin, owner |
| 总部视图 | 主数据 / 管理控制台 | admin, owner (master-data per existing `requires`) |

Existing legacy nav entries (单据中心 / 库存 / 结算) keep their current gating; this brief only **adds** the supply-chain grouping and the role union they depend on. Routes for 订货请求 / 调货 / 报损 / 我的待办 are created by Brief 01a — link to those paths, do **not** invent route strings. Only wire targets that exist in `ui/src/app/router.tsx` at implementation time; gate-but-hide any not-yet-merged section behind a feature-visible-when-registered check rather than a dead link.

### 4. Role landing (`ui/src/app/router.tsx` index redirect)

After login, redirect to a role-appropriate home: store roles → 我的待办 or 订货请求 (whichever exists); HQ/supply-chain roles → 经营看板. Keep this as a single resolver function (e.g. `resolveLandingRoute(role)`), not scattered `<Navigate>` literals. Fall back to `/dashboard` for unknown roles.

## Hard constraints

1. Additive only: do not remove legacy roles or break the existing admin-console permission matrix screen.
2. Gate from `user.role` only. Do not assume `user_store_memberships` / `actorScope` are exposed to the browser; if a membership-aware label is needed, file it as a backend dependency in Open Questions.
3. Define role→portal gating **once** (a single `portal-gating.ts` or equivalent), reused by sidebar + router + landing. No per-component role checks.
4. Do not invent permission keys or new backend endpoints. Use the existing `PermissionKey` union and `requires` mechanism where a permission already exists; otherwise gate by role.
5. Only link nav to routes actually registered in `router.tsx` at implementation time.
6. `ui/src-vue/**` is untouched. No backend Go changes.

## Don't touch

- Backend Go code
- `ui/src-vue/**`
- Existing M1 master-data / inventory feature internals (except importing shared types)
- The auth refresh flow

## Acceptance checklist

1. ✅ All five seeded supply-chain users (`store_clerk_a` / `store_manager_a` / `product_lead_a` / `operations_lead_a` / `supply_chain_lead_a`) log in without falling back to raw role strings or a blank sidebar.
2. ✅ A `store_clerk` sees the 门店视图 sections and does **not** see 总部 approval / BI / master-data sections.
3. ✅ A `supply_chain_lead` sees 总部视图 (approvals / allocation / BI) per the table.
4. ✅ `owner` / `admin` see everything they saw before plus the supply-chain grouping; legacy roles (buyer/seller/...) render unchanged.
5. ✅ Role display labels render in Chinese for all new roles in the topbar user menu.
6. ✅ Post-login landing route differs by role (store → 待办/订货, HQ → 看板) via a single resolver.
7. ✅ Portal gating is defined in exactly one module and imported by sidebar + router + landing.
8. ✅ `cd ui && npm run typecheck && npm run build` pass; no new ESLint warnings.
9. ✅ At least 2 Playwright specs: store-role portal visibility, and HQ-role portal visibility (assert hidden sections stay hidden).

## Deliverable format

Return one `unified diff patch` covering all changed files (`a/` `b/` prefixes). Do not write files directly. End with `Verification Notes` + `Open Questions`.

## Reference docs

- `docs/supply-chain-extension.md` §1 (roles)
- `tasks/delegations/01a-frontend-supply-chain-documents.md` (role-mirror cleanup notes, route paths)
- `ui/src/types/api.ts`
- `ui/src/shell/sidebar/nav-items.ts`
- `ui/src/shell/topbar/user-menu.tsx`
- `ui/src/app/router.tsx`
- `ui/src/lib/rbac/permissions.ts`
- `backend/wire.go` (`seedSupplyChainData` — authoritative seeded roles)
- `backend/internal/interfaces/rest/controllers/admin_console.go` (permission matrix shape)
