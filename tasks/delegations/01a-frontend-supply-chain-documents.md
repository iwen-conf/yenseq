# Brief 01a — Frontend: Supply-chain documents + Approval inbox (trimmed, v3)

**Assignee:** Gemini
**Type:** Frontend implementation
**Estimated scope:** ~4 React 19 route modules + state hooks + form components
**Prereqs:** None (backend REST is ready for the trimmed scope)
**Supersedes:** the original Brief 01

## What changed vs the previous cut

This brief stays trimmed to the APIs that exist **today**:
- ❌ No workflow instance trace page — backend still exposes only `GET /workflow/tasks` (pending only)
- ❌ No visible `superseded` rows in the inbox — sibling OR tasks simply disappear after refresh
- ❌ No creator-visible reject comment text — current document detail payloads do not expose it
- ❌ No sidebar gating from browser-visible `actorScope` / `user_store_memberships` — `/api/v1/me` returns the raw `User` object only

Newly re-verified against the repo:
- `ui/src/types/api.ts`, `ui/src/shell/topbar/user-menu.tsx`, and `ui/src/shell/sidebar/nav-items.ts` still mirror legacy roles (`buyer` / `seller` / `warehouse_clerk`). This brief must extend those client-side role mirrors before wiring supply-chain page gates.

## Background

Backend has shipped three new supply-chain document types + workflow engine + scope middleware. The React 19 frontend has finished M0 (shell/auth/router/RBAC/i18n) and M1 (master data + inventory). This brief is the **dispatchable** M2 slice: ship the three new documents plus the pending-task inbox, using only contracts the backend already exposes.

## Goal (1 sentence)

Three users in three browser tabs (`store_clerk` / `store_manager` / `supply_chain_lead`) can collaboratively run one `order_request` from creation through fulfillment using only the APIs the backend exposes today.

## In scope

### Pages (under `ui/src/features/`)

1. **`supply-chain/order-requests/`** — list + draft editor + detail
2. **`supply-chain/store-transfers/`** — list + draft editor + detail
3. **`supply-chain/stock-damages/`** — list + draft editor + detail
4. **`workflow/inbox/`** — 我的待办（lists pending `workflow_tasks` assigned to current user, approve/reject actions)

### Shared

5. **`shared/document-status-badge.tsx`** — unified status badge from document status enum
6. **`gating.ts`** inside the feature — one place for supply-chain role gating + nav visibility
7. **`ui/src/lib/api/resources/supply-chain.ts`** — typed REST client wrappers using the existing `client.ts` + `envelope` pattern

### REST endpoints already on the backend

```
POST   /api/v1/order-requests
GET    /api/v1/order-requests
GET    /api/v1/order-requests/:id
POST   /api/v1/order-requests/:id/resubmit
POST   /api/v1/store-transfers
GET    /api/v1/store-transfers
GET    /api/v1/store-transfers/:id
POST   /api/v1/store-transfers/:id/resubmit
POST   /api/v1/stock-damages
GET    /api/v1/stock-damages
GET    /api/v1/stock-damages/:id
POST   /api/v1/stock-damages/:id/resubmit
GET    /api/v1/workflow/definitions
GET    /api/v1/workflow/tasks
POST   /api/v1/workflow/tasks/:id/approve
POST   /api/v1/workflow/tasks/:id/reject
```

Confirm exact request/response shapes from `backend/internal/interfaces/rest/controllers/supply_chain.go` before coding.

## Role + nav gating

The Sidebar must derive visibility from `GET /api/v1/me` (`user.role`) plus the existing permission profile. Do not assume `user_store_memberships` or `actorScope` are exposed to the browser yet. If membership-aware labels are required, add a dedicated backend endpoint first and make it an explicit dependency of this brief.

Current repo note:
- `GET /api/v1/me` unwraps to the raw `User` object, not `{ user: ... }`
- the existing admin-console permission matrix still enumerates legacy roles only
- therefore the new supply-chain sections in this brief are **role-driven first**; use the existing permission profile opportunistically where it already exists, but do not invent new permission keys or block implementation on backend RBAC expansion

Recommended section visibility table:

| Section | Visible when |
|---------|--------------|
| 订货请求 | `user.role IN ('store_clerk','store_manager','product_lead','operations_lead','supply_chain_lead','admin','owner')` |
| 门店间调货 | `user.role IN ('store_manager','supply_chain_lead','admin','owner')` |
| 报损 | `user.role IN ('store_clerk','store_manager','supply_chain_lead','admin','owner')` |
| 我的待办 | 所有已登录用户 |

Do **not** scatter these checks across components. Define them once in a feature-local `gating.ts` and reuse them in router/sidebar/page actions.

## UX rules

1. **Draft autosave**: every form persists draft to `localStorage` keyed by `userId + docType + tempId`. On reload, prompt `继续编辑草稿?` before discarding.
2. **Submit confirmation**: show a structured preview (商品 / 数量 / 总金额 / 收件门店) before final `POST`. No silent submits.
3. **OR-join inbox hint**: when a workflow task is one of multiple candidates for a node, display a small `OR` hint on the card. After another candidate acts, this user's sibling task simply disappears from the pending list on refresh.
4. **Reject feedback**: rejecting a task requires a comment (min 5 chars) posted to `/reject`. On reject, the creator-side document detail should show status `draft` and a generic banner such as `此单据被驳回，请编辑后重新提交`; the actual reject comment text is out of scope here.
5. **No optimistic writes for approve/reject**: wait for the server response, then refetch. Final approvals have inventory side effects.
6. **Role mirror cleanup is in scope**: update the frontend role union / topbar labels / nav role gating so seeded supply-chain users render correctly instead of falling back to raw strings or hidden sections.

## State management

- Use TanStack Query for server cache and invalidation.
- Keep document lists local to the feature; only `currentUser` + permission profile stay in global auth/shell state.
- Workflow inbox polls every 30 s while focused and pauses on blur.
- Do **not** assume notification SSE or a workflow history stream in this brief.

## Out of scope

- Workflow instance trace UI / reject-comment timeline (`01b`)
- Notification bell (`07a`)
- Scan/photo widgets (`05`)
- Fixed-asset pages (`03`)
- Freight columns / panel (`06` / `07b`)
- Visual workflow definition editor

## Don't touch

- `ui/src-vue/**`
- Backend Go code
- Existing M1 master-data feature internals except for importing shared types/utilities

## Acceptance checklist

1. ✅ Supply-chain roles can log in without breaking the frontend role union / user-menu labels / sidebar role gating.
2. ✅ A `store_clerk` of store A can create an `order_request` with 3 items and submit it.
3. ✅ That submission appears in store A `store_manager` inbox; approving advances the workflow.
4. ✅ After `store_manager` approval, both `product_lead` and `operations_lead` see the OR task in their inboxes.
5. ✅ When `product_lead` approves, `operations_lead`'s pending item disappears on next refresh; no fake `superseded` row is required.
6. ✅ If `total_amount_cents > 1_000_000`, the next pending task appears in `owner` inbox after biz review.
7. ✅ `supply_chain_lead` final approval triggers the existing inventory write path (verify via inventory delta).
8. ✅ `store_clerk` of store B cannot see store A order requests.
9. ✅ Rejecting any task returns the document to `draft` and the creator sees a generic resubmit banner + `/resubmit` action.
10. ✅ All four pages have loading / empty / error states.
11. ✅ New routes are registered in `ui/src/app/router.tsx` and reachable from the sidebar/nav.
12. ✅ `cd ui && npm run typecheck && npm run build` pass.
13. ✅ At least 3 Playwright specs cover: happy path, reject + resubmit, and cross-store isolation.

## Deliverable format

Return one `unified diff patch` covering all changed files. Do not write files directly. End with `Verification Notes` and `Open Questions`.

## Reference docs

- `docs/supply-chain-extension.md`
- `docs/rewrite-frontend/03-architecture.md` / `06-state-management.md` / `07-routing-auth.md` / `10-forms-validation.md`
- `backend/internal/interfaces/rest/controllers/supply_chain.go`
- `ui/src/lib/api/resources/auth.ts`
- `ui/src/lib/rbac/permissions.ts`
- `ui/src/app/router.tsx`
