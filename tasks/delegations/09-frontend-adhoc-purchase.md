# Brief 09 — Frontend: Ad-hoc purchase / item registration pages (v1)

**Assignee:** Gemini
**Type:** Frontend implementation
**Estimated scope:** one React 19 feature folder (list + draft editor + detail) + typed REST client + TanStack Query hooks + feature-local gating + route/nav registration
**Prereqs:**
- Brief 08 (backend `ad_hoc_purchase` document) must ship its REST surface first.
- **Brief 16 owns the client-side role-mirror expansion.** `ui/src/types/api.ts` today still has only legacy roles (`owner | admin | buyer | seller | warehouse_clerk | auditor`); the supply-chain roles (`store_clerk`, `store_manager`, `supply_chain_lead`, etc.) are NOT in the union. Depend on Brief 16 for the role union — do **not** re-do the role-mirror cleanup here. Gate using the union Brief 16 provides; if a needed role string is not yet in the union when you implement, accept `UserRole | string` (as `nav-items.ts` already does) and leave a note rather than redefining the union.

## Background

Backend (Brief 08) ships a new supply-chain document type `ad_hoc_purchase` that flows through the same workflow engine as `order_request` / `store_transfer` / `stock_damage`. It carries a `kind` discriminator: `purchase` (drives an inbound stock movement on final approval) and `registration` (record-only "物品登记"). The React 19 frontend already shipped M2 supply-chain documents + approval inbox in Brief 01a. This brief adds the ad-hoc-purchase pages following that exact pattern — it does **not** re-implement the inbox, status badge, or draft-autosave primitives, it reuses them.

## Goal (1 sentence)

A scoped user can create an ad-hoc-purchase document (choosing 临时采购 / 物品登记 via the `kind` selector), submit it with a structured preview, watch it move through the existing 我的待办 inbox, and see it return to draft with a resubmit action when rejected — all using the contracts Brief 08 exposes.

## In scope

### Pages (under `ui/src/features/supply-chain/ad-hoc-purchases/`)

1. **list** — table of ad-hoc purchases (No / kind / store / status badge / total / created), with `status` filter, loading / empty / error states.
2. **draft editor** — `kind` selector (`purchase` | `registration`), store selector (respecting scope), line-item rows (product / quantity / unit price / remark), `reason` (required), `remark`. Draft autosave to `localStorage`.
3. **detail** — read-only document view with status badge, line items, total, and the `/resubmit` action when status is `draft`.

### Shared / wiring

4. **`ui/src/lib/api/resources/ad-hoc-purchases.ts`** — typed REST client using the existing `api` client + `Envelope` / `unwrap` / `ListEnvelope` pattern (mirror `master-data.ts` and the Brief 01a `supply-chain.ts` client).
5. **feature-local `gating.ts`** (extend the existing supply-chain `gating.ts` from Brief 01a if present; otherwise add ad-hoc rules there) — one place for role gating + nav visibility. Do not scatter role checks across components.
6. Register routes in **`ui/src/app/router.tsx`** and add a nav entry in **`ui/src/shell/sidebar/nav-items.ts`** under the `documents`/supply-chain section.

### REST endpoints (from Brief 08)

```
POST   /api/v1/ad-hoc-purchases          # body: { kind, store_id, reason, remark, items: [{ product_id, quantity, unit_price_cents?, remark? }] }
GET    /api/v1/ad-hoc-purchases?status=&limit=
GET    /api/v1/ad-hoc-purchases/:id
POST   /api/v1/ad-hoc-purchases/:id/resubmit
```

Approval / rejection happen through the **existing** 我的待办 inbox (`/api/v1/workflow/tasks` + `/approve` + `/reject`) shipped in Brief 01a — do not build a new inbox. Confirm exact request/response shapes from `backend/internal/interfaces/rest/controllers/supply_chain.go` (the Brief 08 additions) before coding.

## Role + nav gating

Define visibility once in the feature-local `gating.ts`. Recommended (consistent with Brief 01a's role-driven approach and Brief 08's approval chain — store-level creators + supply-chain executor):

| Section | Visible when |
|---------|--------------|
| 临时采购/物品登记 | `user.role IN ('store_clerk','store_manager','supply_chain_lead','admin','owner')` |

Gating reads `GET /api/v1/me` (`user.role`) exactly as Brief 01a does. Do not assume `actorScope` / `user_store_memberships` are exposed to the browser. Use the role union from Brief 16 (Prereq); fall back to `UserRole | string` if a role string is not yet present.

## UX rules

1. **`kind` selector is explicit and load-bearing**: surface 临时采购 (`purchase`) vs 物品登记 (`registration`) as a clear toggle/segmented control at the top of the editor. Show an inline note that 临时采购 会在终审后生成入库（增加库存），物品登记 仅留痕不影响库存 — so the user understands the inventory consequence before submitting.
2. **Draft autosave**: reuse the Brief 01a pattern — persist to `localStorage` keyed by `userId + 'ad_hoc_purchase' + tempId`; on reload prompt `继续编辑草稿?` before discarding.
3. **Submit confirmation**: structured preview (kind / 商品 / 数量 / 单价 / 总金额 / 门店) before final `POST`. No silent submits. The preview must restate the inventory consequence for `kind=purchase`.
4. **Reject feedback**: rejection happens in the inbox (existing). On the creator-side detail, a rejected doc shows status `draft` + generic banner `此单据被驳回，请编辑后重新提交` + a `/resubmit` action. The reject comment text is out of scope.
5. **No optimistic writes** for create/resubmit — wait for the server response then refetch; `kind=purchase` approvals have inventory side effects downstream.
6. **Reuse, don't fork** the Brief 01a `document-status-badge.tsx` and shared form widgets.

## State management

- TanStack Query for server cache + invalidation; query keys scoped to the feature (`['ad-hoc-purchases', ...]`).
- Keep the document list local to the feature; only `currentUser` + permission profile stay in global auth/shell state.
- No notification SSE / workflow history assumptions in this brief.

## Out of scope

- The 我的待办 inbox (Brief 01a, reuse it).
- Workflow instance trace / reject-comment timeline (Brief 01b).
- Notification bell (Brief 07a), freight panel (Brief 07b / 06).
- Scan/photo widgets (Brief 05).
- The client-side role-mirror union expansion (Brief 16 — Prereq).
- Any backend change.

## Don't touch

- `ui/src-vue/**`
- Backend Go code
- Existing M1/M2 feature internals except importing shared types/utilities and extending the shared supply-chain `gating.ts` / `nav-items.ts` / `router.tsx` additively.

## Acceptance checklist

1. ✅ A `store_clerk` of store A can create a `kind=purchase` ad-hoc purchase with 2 items and submit it via the structured preview.
2. ✅ A `kind=registration` document can be created and submitted; the editor clearly communicates it does not affect inventory.
3. ✅ The submitted document appears in the appropriate approver's existing 我的待办 inbox; approving advances the workflow.
4. ✅ Final `supply_chain_lead` approval of a `kind=purchase` doc is reflected (status `approved`); a `kind=registration` approval shows `approved` with no inventory change shown.
5. ✅ Rejecting in the inbox returns the document to `draft`; the creator-side detail shows the generic resubmit banner + `/resubmit` action.
6. ✅ Store B clerk cannot see store A ad-hoc purchases in the list.
7. ✅ All three views have loading / empty / error states.
8. ✅ The new route is registered in `ui/src/app/router.tsx` and reachable from the sidebar (gated per `gating.ts`).
9. ✅ Role gating lives only in the feature-local `gating.ts`, reusing the Brief 16 role union (or `UserRole | string` fallback).
10. ✅ `cd ui && npm run typecheck && npm run build` pass.
11. ✅ At least 3 Playwright specs cover: purchase happy path, registration (no-inventory) path, and reject + resubmit.

## Deliverable format

Return one `unified diff patch` with `a/` `b/` prefixes covering all changed files. Do not write files directly. End with `Verification Notes` (commands run + results) and `Open Questions`.

## Reference docs

- `tasks/delegations/01a-frontend-supply-chain-documents.md` (the pattern this brief follows)
- `tasks/delegations/08-backend-adhoc-purchase.md` (REST contract source)
- `ui/src/lib/api/resources/master-data.ts` (client style: `api` + `Envelope` + `unwrap`)
- `ui/src/shell/sidebar/nav-items.ts` (nav registration + `roles?: (UserRole | string)[]`)
- `ui/src/app/router.tsx`
- `backend/internal/interfaces/rest/controllers/supply_chain.go`
