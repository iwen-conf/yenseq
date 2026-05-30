# Brief 13 — Frontend: 配货 / 发货 / 收货 actions + shipment timeline (v1)

**Assignee:** Gemini
**Type:** Frontend implementation (extends existing supply-chain detail pages)
**Estimated scope:** extend order_request + store_transfer detail pages with 配货/发货/收货 actions + a shipment status timeline component + a typed shipment REST client + role gating
**Prereqs:** **Brief 01a** (builds the order_request / store_transfer list + detail pages this brief extends) AND **Brief 16** (supply-chain role mirror on the client) MUST land first. Backend **Brief 12** exposes the shipment REST surface this brief consumes.

## Background

Brief 01a shipped the three supply-chain documents (order_request, store_transfer, stock_damage) as list + draft editor + detail pages under `ui/src/features/supply-chain/`, plus the `workflow/inbox/` pending-task page, the `shared/document-status-badge.tsx`, a feature-local `gating.ts`, and the typed REST client at `ui/src/lib/api/resources/supply-chain.ts`. Brief 16 cleaned up the client-side role mirror so `supply_chain_lead` / `store_manager` / `store_clerk` render correctly.

Backend Brief 12 turns the old invisible "approve → goods appear" collapse into a visible `allocating → shipped → received` shipment state machine: when a workflow approval lands, the parent document (order_request or store_transfer) moves to `allocating` and a shipment row is created. 供应链 then ships, the 门店 then receives, and only on receipt does inventory actually move and the document reach `fulfilled`. This brief surfaces those steps in the UI.

## Goal (1 sentence)

On the order_request and store_transfer detail pages, a `supply_chain_lead` can 配货 then 发货, a `store_manager`/`store_clerk` of the receiving store can then 收货, and every user sees a shipment status timeline reflecting `allocating → shipped → received`.

## Lifecycle / state machine (mirror of backend Brief 12)

| Parent doc status | Shipment status | Action shown | Allowed role | Effect after success |
|-------------------|-----------------|--------------|--------------|----------------------|
| `submitted`       | (no shipment)   | none (awaiting workflow) | — | — |
| `allocating`      | `allocating`    | 配货 (optional) + 发货 | `supply_chain_lead` | 发货 → shipment `shipped`, doc `shipped` |
| `shipped`         | `shipped`       | 收货 | `store_manager` / `store_clerk` of `to_store` | 收货 → shipment `received`, doc `fulfilled` |
| `fulfilled`       | `received`      | none (timeline complete) | — | — |

## Shipment REST surface (consumed, from Brief 12 — confirm exact shapes in `controllers/supply_chain.go` before coding)

```
GET    /api/v1/shipments
GET    /api/v1/shipments/:id
POST   /api/v1/shipments/:id/allocate   # optional pick detail
POST   /api/v1/shipments/:id/ship        # supply_chain_lead
POST   /api/v1/shipments/:id/receive     # store_manager / store_clerk of to_store
```

Shipments are NOT created from the client (no `POST /shipments`) — they appear after workflow approval. Resolve a document's shipment via `GET /api/v1/shipments?biz_type=order_request&biz_id=:id` (or whatever filter Brief 12 ships) or via a `shipment` field embedded in the document detail response if Brief 12 adds one — confirm before coding and note the choice in Verification Notes.

## In scope

### Files (under `ui/src/features/supply-chain/`)

1. **`ui/src/lib/api/resources/supply-chain.ts`** — EXTEND (do not recreate) with typed wrappers `listShipments` / `getShipment` / `allocateShipment` / `shipShipment` / `receiveShipment`, reusing the existing `client.ts` + `envelope` pattern from Brief 01a.
2. **`shared/shipment-timeline.tsx`** — a presentational timeline component rendering the three steps (`配货中` / `已发货` / `已收货`) with timestamps + actor labels, the current step highlighted, future steps muted.
3. **order_request detail page** — add a 配货/发货/收货 action region + the shipment timeline, gated by role + current shipment status.
4. **store_transfer detail page** — same action region + timeline; show source store (`from_store`) → receiving store (`to_store`).
5. **`gating.ts`** (the existing feature-local file from Brief 01a) — EXTEND with `canAllocateShipment(role)` / `canShipShipment(role)` / `canReceiveShipment(role, toStoreId, …)`; do not scatter role checks across components.

### Role gating

| Action | Allowed when |
|--------|--------------|
| 配货 (`allocate`) | `user.role === 'supply_chain_lead'` (+ `admin`/`owner`) |
| 发货 (`ship`)     | `user.role === 'supply_chain_lead'` (+ `admin`/`owner`) |
| 收货 (`receive`)  | `user.role IN ('store_manager','store_clerk')` for the shipment's `to_store` (+ `admin`/`owner`) |

`to_store` membership awareness: `GET /api/v1/me` returns the raw `User` object only (no `user_store_memberships` / `actorScope` in the browser — same limitation Brief 01a documented). So gate 收货 by role first; the backend remains the authority on store scope and will return `FORBIDDEN` if the user is not in `to_store`. Surface that `FORBIDDEN` as a friendly inline error. Do NOT invent a client-side membership check or block on a backend RBAC expansion.

## UX rules

1. **No optimistic writes.** 配货/发货/收货 each wait for the server response, then refetch the document + shipment via TanStack Query invalidation. These mutations have inventory side effects (发货 writes the OUT movement, 收货 writes the IN movement / drives the inbound).
2. **Confirmation before 发货 and 收货.** Show a structured confirm (商品 / 数量 / 源门店→收货门店 for transfers; 商品 / 数量 / 收货门店 for order_request) before the POST. No silent dispatch/receipt.
3. **Timeline is always visible once a shipment exists.** Render `配货中 → 已发货 → 已收货` with the reached steps stamped (time + actor) and the active step emphasized. Before any shipment exists (doc still `submitted`), show a muted "等待审批通过后进入配货" hint instead.
4. **Action buttons are state- AND role-gated.** A `supply_chain_lead` sees 发货 only while the shipment is `allocating`; a `store_manager` sees 收货 only while `shipped`. Hide (don't merely disable) actions the current role can never take.
5. **Carrier / tracking optional.** 发货 may accept optional `carrier` + `tracking_no` inputs (matching Brief 12's columns); leave them blank-friendly.
6. **Loading / empty / error states** on the new action region and timeline, consistent with Brief 01a's detail pages.

## State management

- TanStack Query for the shipment cache; invalidate the parent document query + the shipment query on every successful action.
- Reuse the auth/shell `currentUser` for role gating; do not add new global state.
- No SSE / no shipment-history stream assumptions — poll/refetch on action and on detail mount only.

## Out of scope

- Backend shipment logic (Brief 12)
- Notification bell / freight panel (Brief 06 / 07)
- stock_damage detail (no shipment)
- Workflow instance trace UI (Brief 01b)
- Any new sidebar section — 配货/发货/收货 live INSIDE the existing order_request / store_transfer detail pages; no new nav entry in `ui/src/shell/sidebar/nav-items.ts` and no new top-level route in `ui/src/app/router.tsx` (the detail routes already exist from Brief 01a). Only touch nav/router if Brief 01a did not already register the detail route — if so, register it the same way and note it.

## Don't touch

- `ui/src-vue/**`
- Backend Go code
- Brief 01a's list / draft-editor internals beyond importing its shared types, status badge, and gating module
- M1 master-data feature internals

## Acceptance checklist

1. ✅ After a workflow approval, the order_request detail page shows the doc as `allocating` with a `配货中` timeline step and (for `supply_chain_lead`) a 发货 action.
2. ✅ `supply_chain_lead` 发货 moves the timeline to `已发货`, the doc to `shipped`, and hides 发货.
3. ✅ `store_manager`/`store_clerk` of the receiving store sees 收货 only while `shipped`; 收货 moves the timeline to `已收货` and the doc to `fulfilled`.
4. ✅ The same flow works for store_transfer, showing `from_store → to_store`.
5. ✅ A `supply_chain_lead` does NOT see 收货; a `store_clerk` does NOT see 配货/发货 (hidden, not disabled).
6. ✅ A user lacking `to_store` membership who attempts 收货 gets the backend `FORBIDDEN` surfaced as a friendly inline error (no client-side membership guess).
7. ✅ 发货 and 收货 each require a confirmation preview; no optimistic writes — UI refetches after server success.
8. ✅ The shipment timeline renders reached steps with timestamp + actor and emphasizes the active step; pre-shipment shows the muted awaiting-approval hint.
9. ✅ Optional carrier / tracking inputs on 发货 are accepted and shown on the timeline when present.
10. ✅ Loading / empty / error states exist on the action region and timeline.
11. ✅ `cd ui && npm run typecheck && npm run build` pass.
12. ✅ At least 3 Playwright specs cover: full allocating→shipped→received happy path (order_request), the store_transfer variant, and role/scope gating (supply_chain_lead cannot receive; non-`to_store` clerk is rejected).

## Deliverable format

Return ONE `unified diff patch` with `a/` `b/` prefixes covering all changed files. Do not write files directly. End with `Verification Notes` (typecheck/build/Playwright results) and `Open Questions`.

Put in Open Questions any ambiguity about how a document's shipment is resolved (list filter vs embedded field) and the exact shipment response shape — and flag the dependency that Brief 01a + Brief 16 must be merged first.

## Reference docs

- `tasks/delegations/01a-frontend-supply-chain-documents.md` (the order_request / store_transfer detail pages + gating.ts + REST client this brief EXTENDS)
- `tasks/delegations/12-backend-allocation-shipment.md` (the shipment REST surface + state machine)
- `tasks/delegations/16-*` (supply-chain client role mirror — prereq)
- `ui/src/lib/api/resources/supply-chain.ts` (REST client to extend)
- `ui/src/app/router.tsx` / `ui/src/shell/sidebar/nav-items.ts` (only if Brief 01a's detail route is missing)
- `backend/internal/interfaces/rest/controllers/supply_chain.go` (confirm exact shipment request/response shapes)
- `docs/rewrite-frontend/06-state-management.md` / `10-forms-validation.md`
