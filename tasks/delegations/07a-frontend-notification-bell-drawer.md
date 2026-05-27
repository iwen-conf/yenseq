# Brief 07a — Frontend: Notification bell + drawer

**Assignee:** Gemini
**Type:** Frontend feature (topbar + drawer)
**Estimated scope:** bell component + drawer + small liveSync invalidation helper
**Prereqs:** Brief 06 merged

## Why this split exists

The old Brief 07 mixed two different scopes:
- notification bell + drawer, which is dispatchable after Brief 06
- freight-panel embedding, which is blocked on real React purchase/sales/store-transfer detail pages

This brief owns the first piece only.

## Background

Brief 06 supplies `/api/v1/notifications`, `/api/v1/notifications/unread-count`, and possibly generic `/api/v1/sync/events` invalidation hints. Notification correctness is API-driven; the current backend does **not** already provide a user-targeted notification SSE payload contract.

## Goal (1 sentence)

Every authenticated user sees a topbar bell with an unread badge, can open a drawer to review unread/all notifications, mark them read, and jump to document pages that actually exist at dispatch time.

## In-scope components

### 1. `<NotificationBell />`
Location: `ui/src/shell/topbar/notification-bell.tsx`

- renders a bell icon with unread badge (`99+` cap)
- polls `/api/v1/notifications/unread-count` every 60 s as fallback
- optionally listens to `/api/v1/sync/events` and refetches on relevant scope hints
- toggles `<NotificationDrawer />`
- hides the badge when count is `0`

### 2. `<NotificationDrawer />`
Location: `ui/src/features/notifications/drawer.tsx`

- tabs: `未读` / `全部`
- grouped sections by `source_type`
- item layout: title, summary, relative time, unread dot
- click item => mark read, then navigate **only if** a real resolver exists
- action bar: `全部已读`, source-type chips
- empty state: friendly empty copy
- paginated/infinite-scroll `全部` tab

### 3. Small invalidation helper

There is no existing `useLiveSync` / notification-stream helper in `ui/src`. If you use `/api/v1/sync/events`, create a small wrapper such as `useLiveSync()` or `useNotificationInvalidation()` over `EventSource('/api/v1/sync/events')`.

Treat that stream as an invalidation hint only, not as a user-targeted notification payload channel.

## URL resolution

Only add resolvers for routes that are expected to exist after the briefs in this batch merge:

```ts
const resolvers = {
  OrderRequest: (id: string) => `/supply-chain/order-requests/${id}`,
  StoreTransfer: (id: string) => `/supply-chain/store-transfers/${id}`,
  StockDamage: (id: string) => `/supply-chain/stock-damages/${id}`,
}
```

For `biz_ref.type` values without a real page at dispatch time (for example `FreightRecord`, asset pages, workflow instance pages), keep a fallback toast such as `尚未实现该通知目标页面` and leave the drawer usable.

## Hard constraints

1. No polling storm: the bell polls unread-count only; the full feed is fetched when the drawer is open.
2. If `/api/v1/sync/events` is used, treat it as cache invalidation only. The current bus sends generic scopes, not per-user notification payloads.
3. Mark-read / mark-all-read may update UI optimistically, but must revert on server error.
4. Add proper a11y: `aria-label`, dismissable drawer, focus trap, `Esc` close.
5. Keep strings under the normal locale/i18n path.
6. Do not assume a bundle-analyzer tool exists; verify bundle impact from normal Vite build output.

## Out of scope

- Freight panel / freight summary UI (`07b`)
- Backend changes
- Browser/OS push notifications
- Workflow instance detail page (`01b`)
- Resolver targets that still do not exist in the app

## Don't touch

- Backend Go code
- `ui/src-vue/**`

## Acceptance checklist

1. ✅ Bell renders in the topbar; badge hides at `0` and caps at `99+`.
2. ✅ Creating or advancing a workflow-bound document in another session updates the badge after one invalidation/refetch cycle without manual reload.
3. ✅ Clicking a notification marks it read and navigates when a resolver exists.
4. ✅ `全部已读` clears the unread tab and resets the badge.
5. ✅ Notifications for unresolved `biz_ref.type` values show a fallback toast instead of navigating to a fake URL.
6. ✅ Disconnecting the sync stream degrades gracefully to polling; reconnecting resyncs the badge.
7. ✅ `cd ui && npm run typecheck && npm run build` pass, and Vite build output shows no unexpected heavyweight dependency introduced by the bell/drawer path.
8. ✅ At least 3 Playwright specs cover unread-count refresh, click-through navigation for existing resolvers, and unresolved-biz fallback behavior.

## Deliverable format

`unified diff patch`. End with `Verification Notes` + `Open Questions`.

## Reference docs

- `tasks/delegations/06-backend-freight-notification.md`
- `ui/src/app/router.tsx`
- `backend/internal/interfaces/rest/controllers/live_sync.go`
- `backend/internal/interfaces/rest/livesync/hub.go`
