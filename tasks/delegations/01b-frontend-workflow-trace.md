# Brief 01b — Frontend: Workflow instance trace + creator-visible reject context

**Assignee:** Gemini
**Type:** Frontend implementation
**Status:** **DEFERRED — DO NOT DISPATCH YET**
**Estimated scope:** ~2 route modules + 1 timeline component + creator reject UX integration
**Prereqs:** Backend must first ship the endpoints in §"Backend dependencies" below

## Why this is deferred

Codex's review of v1 found the workflow-history UI wanted to consume APIs that don't exist:

- `GET /workflow/tasks` only returns **pending** tasks for the current user (`workflow_repository.ListPendingByCandidate`)
- No endpoint lists tasks by instance, by document, or by status
- No endpoint returns the workflow instance itself (current node, history, status timeline)
- No document detail response carries reject comments or workflow status

Building this UI without those endpoints would force fake / mock data, which we explicitly forbid. So this brief is held until backend ships the read contract.

## Backend dependencies (must merge before dispatching 01b)

The following endpoints must exist on the backend and return shapes consistent with `docs/api.md` conventions:

```
GET    /api/v1/workflow/instances/:id
       → { instance: WorkflowInstance, definition_snapshot: WorkflowDefinition, tasks: WorkflowTask[] }
GET    /api/v1/workflow/instances/by-document?biz_type=&biz_id=
       → same shape
GET    /api/v1/order-requests/:id      (extend response)
GET    /api/v1/store-transfers/:id     (extend response)
GET    /api/v1/stock-damages/:id       (extend response)
       → each adds: { workflow_instance_id, last_reject_comment, last_reject_at, last_reject_by_user_name }
```

`WorkflowTask` JSON shape must include `status` (pending|done|superseded|canceled|rejected), `action`, `comment`, `acted_by_user_name`, `acted_at`.

This work is **not** part of 01b — it should be filed as a separate Codex brief (`08-backend-workflow-history.md`) when claude prepares Phase 4 dispatch. 01b only consumes those endpoints.

## Goal (1-sentence)

Anyone viewing a workflow-bound document detail page can see the full approval timeline (who approved/rejected when, with what comment), and creators see the latest reject reason inline so they know what to fix before resubmitting.

## In scope (when un-deferred)

### Pages

1. **`workflow/instances/:id/`** — standalone instance detail page (chronological timeline of all tasks)
2. **`supply-chain/order-requests/:id/`** — extend Brief 01a's detail page to embed the timeline below the action buttons
3. **`supply-chain/store-transfers/:id/`** — same extension
4. **`supply-chain/stock-damages/:id/`** — same extension

### Shared

5. **`shared/approval-timeline.tsx`** — vertical timeline rendering tasks with status icons + action + comment + actor + timestamp
6. **`shared/reject-context-banner.tsx`** — banner shown to creator when document is `draft` after rejection; displays the actual reject comment

## UX rules

1. Timeline renders newest-first within each node; pending tasks shown with a pulsing indicator
2. Superseded tasks render greyed with a hover tooltip "已被其他审批人完成"
3. For an OR-join node, all sibling tasks render at the same vertical position with a connector
4. Reject banner shows: reviewer name, timestamp (relative), and the comment in a quote block; a "重新提交" button calling `/resubmit`
5. Anonymous workflow steps (system / scheduled) display as such; do not crash on null `acted_by_user_name`

## Out of scope

- Editing workflow definitions (forbidden)
- Re-running rejected tasks against a new definition snapshot
- Email/push notification of rejection (Brief 06/07a covers in-app notification)

## Acceptance checklist (when un-deferred)

1. ✅ A completed order_request shows a full timeline with at least 3 nodes; each node lists its candidates and the one who acted
2. ✅ An OR-join node renders correctly with both candidates and clearly marks which one acted vs which is superseded
3. ✅ A rejected document shows the reject banner with the actual comment text on the creator's detail page
4. ✅ Clicking "重新提交" on the banner calls `/resubmit` and clears the banner
5. ✅ The standalone `/workflow/instances/:id` page works directly when accessed from a notification link (Brief 07a)
6. ✅ `cd ui && npm run typecheck && npm run build` pass
7. ✅ ≥2 Playwright specs: (a) timeline rendering with mixed approve/reject/superseded, (b) reject → see banner → resubmit

## Deliverable format

`unified diff patch`. End with `Verification Notes` + `Open Questions`.

## When to revisit

- After backend brief `08-backend-workflow-history.md` merges
- Or when user explicitly asks "do the workflow trace UI now"

## Reference docs

- `tasks/delegations/01a-frontend-supply-chain-documents.md` (consume its shared components)
- `docs/supply-chain-extension.md` §4 (workflow engine semantics)
- `backend/internal/domain/entities/workflow_task.go` (canonical task shape — frontend type mirror)
