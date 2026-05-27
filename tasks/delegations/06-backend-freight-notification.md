# Brief 06 — Backend: Freight ledger + User notification API (v2)

**Assignee:** Codex
**Type:** Backend additive
**Estimated scope:** freight table + notification-state table + REST endpoints + workflow/audit integration
**Prereqs:** None

## Background

This brief combines two operational additions:
1. **Freight records** for purchase / sales / transfer documents
2. **A unified notification feed** built from pending workflow tasks, creator-side rejections, and overdue freight

The backend already has workflow state, audit logs, and a generic `/api/v1/sync/events` channel. This brief must stay aligned with those real primitives.

## Goal (1 sentence)

Documents can record freight rows with payment status and summaries, and every user can poll `/notifications` plus `/notifications/unread-count` for an attention feed that stays correct without relying on an imaginary user-targeted SSE bus.

## Part A — Freight records

### Table

```sql
CREATE TABLE freight_records (
    id              VARCHAR(64) PRIMARY KEY,
    no              VARCHAR(64) NOT NULL UNIQUE,
    biz_type        VARCHAR(32) NOT NULL,
    biz_id          VARCHAR(64) NOT NULL,
    org_node_id     VARCHAR(64) NOT NULL REFERENCES org_nodes(id),
    carrier         VARCHAR(128),
    tracking_no     VARCHAR(128),
    amount_cents    BIGINT NOT NULL,
    payment_status  VARCHAR(32) NOT NULL DEFAULT 'unpaid',
    paid_at         TIMESTAMPTZ,
    payer_user_id   VARCHAR(36) REFERENCES users(id),
    remark          VARCHAR(1024),
    attachment_url  VARCHAR(512),
    created_by      VARCHAR(36) NOT NULL REFERENCES users(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ
);
CREATE INDEX idx_freight_biz        ON freight_records(biz_type, biz_id);
CREATE INDEX idx_freight_org        ON freight_records(org_node_id);
CREATE INDEX idx_freight_pay_status ON freight_records(payment_status);
CREATE INDEX idx_freight_deleted_at ON freight_records(deleted_at);
```

All list / summary / detail queries ignore rows with `deleted_at IS NOT NULL` by default.

### REST surface

```
POST   /api/v1/freight-records
GET    /api/v1/freight-records
GET    /api/v1/freight-records/:id
PATCH  /api/v1/freight-records/:id
POST   /api/v1/freight-records/:id/mark-paid
DELETE /api/v1/freight-records/:id           # soft delete only
GET    /api/v1/freight-records/summary
```

The summary endpoint returns `{ key, count, total_amount_cents, unpaid_amount_cents }` rows.

### Document-detail integration

Extend document detail GETs for purchase inbound / sales outbound / store transfer with:

```json
"freight_summary": {
  "count": 0,
  "total_cents": 0,
  "unpaid_cents": 0
}
```

Do **not** inline the full freight list into document detail responses.

## Part B — Notifications

### Concept

The feed is a derived view over:
1. pending workflow tasks assigned to the current user
2. creator-side document rejections
3. overdue unpaid freight created by the current user

Persist only per-user state (`read` / `dismissed`); do not duplicate source rows into a standalone notifications table.

### State table

```sql
CREATE TABLE notification_states (
    id           VARCHAR(64) PRIMARY KEY,
    user_id      VARCHAR(36) NOT NULL REFERENCES users(id),
    source_type  VARCHAR(32) NOT NULL,
    source_id    VARCHAR(64) NOT NULL,
    read_at      TIMESTAMPTZ,
    dismissed_at TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, source_type, source_id)
);
CREATE INDEX idx_notif_state_user_read ON notification_states(user_id, read_at);
```

### REST surface

```
GET    /api/v1/notifications
GET    /api/v1/notifications/unread-count
POST   /api/v1/notifications/:source_type/:source_id/read
POST   /api/v1/notifications/:source_type/:source_id/dismiss
POST   /api/v1/notifications/mark-all-read
```

Canonical response shape:

```json
{
  "source_type": "workflow_task",
  "source_id": "wftk_xxx",
  "title": "店长初审：订货单 OR-2025-0001",
  "summary": "门店东区一店提交了 5 项商品的订货请求",
  "biz_ref": { "type": "OrderRequest", "id": "or_xxx" },
  "actor": { "user_id": "...", "name": "李华" },
  "occurred_at": "2026-05-27T08:00:00Z",
  "read": false,
  "dismissed": false
}
```

### Aggregation rules

- `workflow_task`: current user's pending tasks only. When a task becomes `done` / `superseded` / `canceled`, it naturally drops out of the unread set.
- `document_rejected`: derive from current rejection signals (`order_request.rejected`, `store_transfer.rejected`, `stock_damage.rejected`) and include workflow-task comments when available. Do not assume a generic `audit_logs.action='reject'` row exists.
- `freight_overdue`: derive on read from non-deleted freight rows where `payment_status='unpaid'`, `created_by=current_user`, and age exceeds the configured threshold.

## Realtime / cache invalidation

Current livesync only emits generic scope events. Either (a) extend the bus/event schema to carry `topic`, `target_user_ids`, and a minimal notification payload, or (b) make this brief polling-only and defer targeted push to a follow-up brief. Do not describe user-scoped notification pushes as if the existing bus already supports them.

Default expectation for this brief: choose **(b)** unless you deliberately expand the liveSync bus in the same patch.
- `/notifications` and `/notifications/unread-count` remain the source of truth.
- Generic `/api/v1/sync/events` may still be published as a cache-invalidation hint when workflow / rejection / freight state changes.
- Frontend correctness must survive with polling only.

## Attachment handling

Reuse `POST /api/v1/settlements/attachments` as a generic file-store endpoint only. The freight record stores the returned URL string; no new `biz_type` handling is required at upload time.

## Hard constraints

1. Add a soft-delete marker to `freight_records` and require all default queries to ignore deleted rows.
2. Every new repository read method and list endpoint must enforce `ActorScope` below the controller layer.
3. A single workflow task may surface at most one notification row per user.
4. Mark-read is idempotent.
5. `/notifications/unread-count` must be cheap (single SQL / no full feed assembly in Go).
6. The existing workflow engine and audit schema are read-only dependencies; do not rewrite them.
7. If you do not extend the liveSync event schema, do not fake a per-user notification topic in the brief text or tests.

## Don't touch

- Frontend code
- Existing workflow engine internals
- Existing `audit_logs` schema
- The settlement attachment endpoint contract beyond reusing it as storage

## Acceptance checklist

1. ✅ AutoMigrate creates `freight_records` and `notification_states`; DDL stays Postgres-ready.
2. ✅ Creating freight for a `PurchaseInbound` works, and summary aggregation is correct.
3. ✅ `mark-paid` flips `payment_status`, stamps `paid_at`, and records audit.
4. ✅ Soft delete hides the row from default list / summary reads.
5. ✅ Purchase / sales / transfer detail responses include `freight_summary` with correct totals.
6. ✅ Scope isolation holds: store A freight rows are not visible to store B clerk.
7. ✅ A workflow task generated by a submitted order request appears in the assignee's `/notifications` feed.
8. ✅ `/notifications/unread-count` remains correct under load.
9. ✅ Completing / superseding the underlying workflow task makes that notification disappear from the unread set automatically.
10. ✅ Creator-side rejection notifications are derived from the current `order_request.rejected` / `store_transfer.rejected` / `stock_damage.rejected` signals.
11. ✅ Overdue freight notifications only appear for non-deleted unpaid rows older than the configured threshold.
12. ✅ If you keep generic `/sync/events`, tests verify notification-affecting writes publish a refetch-worthy scope event; if you extend the bus, tests verify the richer schema end-to-end.
13. ✅ `go test ./...` passes with coverage for scope, idempotency, and all three notification sources.

## Deliverable format

`unified diff patch`. End with `Open Questions` for any response-shape ambiguity.

## Reference docs

- `docs/supply-chain-extension.md`
- `backend/internal/usecase/workflow/`
- `backend/internal/interfaces/rest/livesync/hub.go`
- `backend/internal/interfaces/rest/controllers/live_sync.go`
- `backend/internal/interfaces/rest/controllers/settlement_attachment.go`
