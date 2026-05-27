# Per-change annotation

## tasks/delegations/00-overview.md
1. Result section: `Dispatch Recommendation` and `Recommended split/merge changes`.
2. Applied snippets:
   - `Split 07 and dispatch only the bell/drawer piece after 06; keep freight-panel integration for a later brief once real React purchase/sales/store-transfer detail pages exist.`
   - `Do not dispatch the current text unchanged. Patch 01, 02, 03, 04, 05, 06, and 07 first; none are truly READY as written.`
3. Before/after: removed `00b` from the inventory, rewrote the batch order to the A-F sequence, and made the pack explicitly reflect the user cut (`00b` deleted, old `01` deleted, old `07` split into `07a` / `07b`).

## tasks/delegations/01a-frontend-supply-chain-documents.md
1. Result section: `01 — Frontend M2: Supply-chain documents + Approval inbox` P0 #1, P0 #2, P1 #3.
2. Applied snippets:
   - `The Sidebar must derive visibility from GET /api/v1/me (user.role) plus the existing permission profile. Do not assume user_store_memberships or actorScope are exposed to the browser yet. If membership-aware labels are required, add a dedicated backend endpoint first and make it an explicit dependency of this brief.`
   - `Remove workflow/instances/ from this brief unless backend first exposes GET /api/v1/workflow/instances/:id and GET /api/v1/workflow/instances/:id/tasks. In the current backend, /api/v1/workflow/tasks is a pending-task inbox only, so the UI should treat “other OR approver already acted” as “task disappears after refresh”, not as a guaranteed visible superseded row.`
   - `For this brief, require the reject form to send a comment, but only surface creator-visible reject comments after the backend exposes workflow-task history or reject metadata on document detail. Otherwise, keep the creator-side banner out of scope and limit the UI to draft + resubmit.`
3. Before/after: tightened 01a to pending-task-only UX, corrected `/api/v1/me` assumptions, removed fake history/superseded/reject-comment behavior, and added the newly re-verified frontend role-mirror work so the brief is dispatchable against the current app.

## tasks/delegations/02-backend-fixed-asset.md
1. Result section: `02 — Backend: Fixed-asset lifecycle module` P1 #1, P1 #2, P1 #3, P1 #4.
2. Applied snippets:
   - `Follow the current backend layout: repository implementations live under backend/internal/infrastructure/persistence/sqlite/repository/, and schema/seed wiring lives in backend/wire.go + sqlite.InitSchema. Do not introduce a new flat sqlite/*.go repository layout or a migration convention that the repo does not already use.`
   - `assets.code is user-provided and only needs uniqueness in this brief. It is not coupled to Brief 04, which covers product SKU coding only. Any asset barcode auto-generation is future work.`
   - `Every new repository read method (GetByID, List, GetByCode, timeline/event queries) must accept *auth.ActorScope and apply scope below the handler layer. Do not leave scope enforcement to controllers.`
   - `Treat this brief as the temporary source of truth and add a short appendix that defines lifecycle invariants (assignment, return, repair start/complete, scrap eligibility). Do not cite docs/asset-management.md as an available specification.`
3. Before/after: kept the correct repo layout and lifecycle invariants, but removed the rejected shared-tree appendix dependency by inlining an asset-only category contract directly into Brief 02.

## tasks/delegations/03-frontend-fixed-asset.md
1. Result section: `03 — Frontend: Fixed-asset pages` P0 #1, P1 #2, P1 #3.
2. Applied snippets:
   - `Until backend/DTO adds asset-specific permission keys, gate asset actions by explicit role checks (store_clerk, store_manager, supply_chain_lead, admin, owner) plus asset ownership rules. If new permission keys are preferred, make them a backend dependency of this brief instead of assuming they already exist.`
   - `Remove asset photo upload from this brief, or add it only after Brief 02 defines an asset_photos persistence contract and upload path. Using <input type="file"> alone is not enough if the backend cannot store the result.`
   - `Do not depend on Brief 01 components. If a generic status badge/timeline exists after merge, reuse it opportunistically; otherwise ship asset-specific components in this brief.`
3. Before/after: kept asset UI role-driven and photo-free, and added the newly re-verified frontend role-mirror update requirement so the feature can compile and gate correctly in the current app.

## tasks/delegations/04-backend-category-coding.md
1. Result section: `04 — Backend: Product category tree + SKU coding rule` P0 #1, P1 #2, P1 #3.
2. Applied snippets:
   - `Hook SKU generation into the current write surfaces: CreateProduct / UpdateProduct, repository create/update, and shared.GetOrCreateProduct(...) for chat-driven product creation. Do not reference a nonexistent product_service.Create.`
   - `Implement the one-shot category backfill in the existing startup pattern (sqlite.InitSchema / backend/wire.go), or introduce a real migration framework as a separate brief. Do not assume a migrations/0001_*.go convention that is not already present.`
   - `Backward compatibility must explicitly cover CreateProduct, UpdateProduct, product import/template flows, list/search behavior, and shared.GetOrCreateProduct(...) in conversation + document usecases. category_name must remain functional across that whole surface during the migration window.`
3. Before/after: rewired the brief around the repo's real product write paths and boot flow, removed the fictional migration/service abstractions, and expanded backward-compatibility obligations to import + chat/document creation.

## tasks/delegations/05-frontend-scanner-camera.md
1. Result section: `05 — Frontend: Barcode scanner + photo upload widgets` P1 #1, P1 #2, P2 #3.
2. Applied snippets:
   - `Manual verification should be summarized in a Verification Notes / Open Questions section of the result, not “submitted in the PR comment”. This delegation channel returns a patch only.`
   - `Replace “bundle analyzer confirms ...” with “verify from Vite build output that @zxing/browser stays behind a dynamic import and is emitted as a separate chunk”. If a bundle analyzer is mandatory, add it as an explicit dependency of this brief.`
   - `If a demo route is required, gate it with import.meta.env.DEV and document the route registration explicitly. Otherwise, provide a local test page or story-style harness instead of assuming a /dev/widgets convention already exists.`
3. Before/after: removed PR-comment / bundle-analyzer / implicit `/dev/*` assumptions and converted the brief to the current repo/tooling reality.

## tasks/delegations/06-backend-freight-notification.md
1. Result section: `06 — Backend: Freight ledger + User notification API` P0 #1, P1 #2, P0 #3, P1 #4.
2. Applied snippets:
   - `Add a soft-delete marker to freight_records (deleted_at TIMESTAMPTZ or status VARCHAR(32) NOT NULL DEFAULT 'active') and require all list/summary/detail queries to ignore deleted rows by default. Without that, the DELETE contract is undefined.`
   - `Derive creator-facing rejection notifications from the current rejection signals: order_request.rejected, store_transfer.rejected, stock_damage.rejected, plus workflow-task comments when available. Do not assume a generic audit_logs.action='reject' row exists.`
   - `Current livesync only emits generic scope events. Either (a) extend the bus/event schema to carry topic, target_user_ids, and a minimal notification payload, or (b) make this brief polling-only and defer targeted push to a follow-up brief. Do not describe user-scoped notification pushes as if the existing bus already supports them.`
   - `Reuse POST /api/v1/settlements/attachments as a generic file-store endpoint only. The freight record stores the returned URL string; no new biz_type handling is required at upload time.`
3. Before/after: defined soft delete explicitly, corrected rejection-source derivation, demoted SSE to polling/invalidation truthfully, and aligned attachment handling with the existing settlement endpoint.

## tasks/delegations/07a-frontend-notification-bell-drawer.md
1. Result section: `07 — Frontend: Notification bell + Inbox drawer` P0 #1, P1 #2, P1 #3, P1 #4.
2. Applied snippets:
   - `Split this brief into two parts: (A) notification bell + drawer, dispatchable after Brief 06; (B) freight-panel integration, dispatchable only after real React purchase/sales/store-transfer detail pages exist. The current app does not have those embedding targets.`
   - `Only add resolvers for routes that exist at dispatch time. For missing pages, keep the fallback toast and mention those unresolved biz types explicitly in the acceptance checklist instead of hardcoding non-existent URLs.`
   - `Assume no existing client helper and scope this brief to creating a small useLiveSync / useNotificationStream wrapper over EventSource('/api/v1/sync/events'). Do not depend on an M0 abstraction that is not present in the repo.`
   - `Replace the analyzer-specific requirement with a Vite-build-output check, or add bundle-analysis tooling as an explicit dependency of the brief before dispatch.`
3. Before/after: created a dispatchable bell/drawer-only brief that uses API truth + optional generic sync invalidation, limits resolvers to real pages, and removes blocked freight-panel work.

## tasks/delegations/07b-frontend-freight-panel.md
1. Result section: `07 — Frontend: Notification bell + Inbox drawer` P0 #1.
2. Applied snippet:
   - `Split this brief into two parts: (A) notification bell + drawer, dispatchable after Brief 06; (B) freight-panel integration, dispatchable only after real React purchase/sales/store-transfer detail pages exist. The current app does not have those embedding targets.`
3. Before/after: extracted the blocked freight-panel scope into a dependency note instead of leaving it mixed into a dispatchable brief.


```diff
diff --git a/tasks/delegations/00-overview.md b/tasks/delegations/00-overview.md
index afc629d..1fcae41 100644
--- a/tasks/delegations/00-overview.md
+++ b/tasks/delegations/00-overview.md
@@ -1,83 +1,88 @@
-# cloudpsi 全量供应链版本委派总览（v2）
+# cloudpsi 全量供应链版本委派总览（v3）
 
-本目录是给 Codex / Gemini 的任务包。每份 brief 都自包含（不依赖对话历史），可直接通过 `aitask task delegate` 下发或人工粘贴使用。
+本目录是给 Codex / Gemini 的任务包。每份 brief 都自包含，不依赖对话历史，可直接通过 `aitask task delegate` 下发或人工粘贴使用。
 
-**v2 由 Codex 评审 v1 后重写**，已修正全部 P0/P1 问题：所有钩子点、文件布局、API、RBAC capability、livesync 能力、工具链都对齐到 repo 当前真实状态。
+**v3 是当前 dispatch baseline**：它落实了 Codex 的 review verdict，并执行了用户的明确裁剪：
+- 删除共享树约定附录 `00b-shared-tree-convention.md`
+- 保留 `01a` + `01b`，删除已被拆分替代的旧 `01-frontend-m2-supply-chain.md`
+- 将旧 `07` 拆为 `07a`（bell + drawer，可派发）和 `07b`（freight panel，当前阻塞）
 
-## 当前项目状态（2026-05-27 锚定）
+## 当前仓库真实状态（2026-05-28 已复核）
 
 后端已落地：
-- 多门店组织（`org_nodes` / `stores` / `user_store_memberships`）
-- Data Scope 中间件 + GORM Scope（`internal/infrastructure/persistence/sqlite/scope_resolver.go` + `scopes/`）
-- Workflow 引擎（OR-join + 条件路由）；**注意：history endpoints 尚未暴露，只有 pending tasks listing**
-- 三类新单据：`order_requests` / `store_transfers` / `stock_damages` + REST 路由
-- 现有进销存（采购入库 / 销售出库 / 退货 / 盘点 / 调整 / 结算 / 审计）
-- `audit_changes` 表已建但**尚无写入者**（要字段级 diff 须 usecase 主动调）
-- 网盘 inject（`lzc-manifest.yml` `injects` 段已配置）
+- 多门店组织、`ActorScope`、repo-level scope resolver
+- Workflow 引擎 + 订货/调货/报损 REST + pending-task inbox
+- 供应链角色和 workflow seed（`store_clerk` / `store_manager` / `product_lead` / `operations_lead` / `supply_chain_lead`）
+- `GET /api/v1/me` 只返回 **raw `User` object**，不会给前端暴露 `user_store_memberships` 或 browser-visible `actorScope`
+- `/api/v1/sync/events` 只推送 **generic scope arrays**；当前 livesync 没有 per-user notification topic/payload
+- `POST /api/v1/settlements/attachments` 是通用附件存储端点，返回 `{ url, name, size }`
 
-前端已落地（React 19 + Vite 8 + Tailwind v4 + shadcn/ui）：
-- M0：脚手架 / 路由 / API Client / RBAC（`PERMISSION_KEYS` 见 `ui/src/lib/rbac/permissions.ts`）/ OIDC / 本地登录
-- M1：主数据（products / supplier / customer / warehouse）+ 库存视图
-- 采购/销售/调货等**单据详情页仍是占位**
+前端已落地：
+- React 19 + Vite 8 shell / auth / router / API client / admin-console profile
+- M1 主数据 + 库存页面
+- `ui/src/app/router.tsx` 中采购/销售文档仍是 placeholder route，尚无资产路由
+- `ui/src/types/api.ts`、`ui/src/shell/topbar/user-menu.tsx`、`ui/src/shell/sidebar/nav-items.ts` 仍以旧角色集 `owner|admin|buyer|seller|warehouse_clerk|auditor` 为主；任何基于供应链角色的前端 brief 都必须把这些 client-side role mirrors 一并补齐
 
-## 11 份委派 brief
+## 10 份 brief
 
 | # | 文件 | 工种 | 模型 | 状态 | 前置依赖 |
 |---|------|------|------|------|---------|
-| 00b | `00b-shared-tree-convention.md` | 设计约定 | — | READY | 无 |
-| 01a | `01a-frontend-supply-chain-documents.md` | 前端单据 + 待办（瘦身） | Gemini | READY | 无 |
-| 01b | `01b-frontend-workflow-trace.md` | 前端 workflow 追溯 | Gemini | **DEFERRED** | 后端先暴露 history endpoints |
-| 02 | `02-backend-fixed-asset.md` | 后端固定资产 | Codex | READY | 00b |
+| 00 | `00-overview.md` | 总览 / 批次编排 | — | READY | 无 |
+| 01a | `01a-frontend-supply-chain-documents.md` | 前端单据 + 待办（trimmed） | Gemini | READY | 无 |
+| 01b | `01b-frontend-workflow-trace.md` | 前端 workflow trace / reject context | Gemini | **DEFERRED** | 后端先补 history/detail endpoints |
+| 02 | `02-backend-fixed-asset.md` | 后端固定资产 | Codex | READY | 无 |
 | 03 | `03-frontend-fixed-asset.md` | 前端固定资产 | Gemini | READY | 02 |
-| 04 | `04-backend-category-coding.md` | 后端分类树 + SKU 编码 | Codex | READY | 00b |
-| 05 | `05-frontend-scanner-camera.md` | 前端扫码 + 拍照 | Gemini | READY | 无 |
-| 06 | `06-backend-freight-notification.md` | 后端运费 + 通知 | Codex | READY | 无 |
-| 07a | `07a-frontend-notification-bell.md` | 前端通知铃铛 + 抽屉 | Gemini | READY | 06 |
-| 07b | `07b-frontend-freight-panel.md` | 前端运费面板嵌入 | Gemini | **DEFERRED** | 真实采购/销售/调货详情页 |
+| 04 | `04-backend-category-coding.md` | 后端商品分类树 + SKU 编码 | Codex | READY | 无 |
+| 05 | `05-frontend-scanner-camera.md` | 前端扫码 + 拍照 widgets | Gemini | READY | 无 |
+| 06 | `06-backend-freight-notification.md` | 后端运费台账 + 通知 API | Codex | READY | 无 |
+| 07a | `07a-frontend-notification-bell-drawer.md` | 前端通知铃铛 + 抽屉 | Gemini | READY | 06 |
+| 07b | `07b-frontend-freight-panel.md` | 前端运费 panel 嵌入 | Gemini | **BLOCKED** | 真实 React purchase/sales/store-transfer 详情页 |
 
-## 推荐推进顺序
+## 推荐推进顺序（对应 review verdict 的 A-F）
 
-**Phase 0 — 共享约定（5 分钟）**
-- 00b 由 claude 在 dispatch 前 review 一遍，作为 02 / 04 的隐含依赖
+**Step A — 先用这批修正后的文本，不再沿用旧 brief**
+- 01a 已移除不存在的 workflow history / `superseded` 列表 / creator-side reject comment contract，并改正 `/api/v1/me` 假设
+- 06 已补上 freight soft-delete contract，并把 notification correctness 收敛到 API + polling / generic sync invalidation
+- 02 与 04 现在各自内联自己的 tree/coding rules；**不要**再引入新的共享 appendix
 
-**Phase 1 — 后端基础（Codex 串行）**
-1. 04 分类树 + 编码（基础设施）
-2. 02 固定资产（依赖 00b 树约定）
-3. 06 运费 + 通知 API
+**Step B — 后端基础（Codex 串行）**
+1. 04 商品分类树 + SKU 编码
+2. 02 固定资产
+3. 06 运费台账 + 通知 API
 
-**Phase 2 — 前端 widgets（Gemini 并行/串行）**
-4. 05 扫码 + 拍照（独立组件）
-5. 01a 单据 + 待办（瘦身版，可与 05 串行）
+**Step C — 前端基础 widgets（Gemini）**
+4. 05 扫码 + 拍照 widgets
 
-**Phase 3 — 前端业务页**
+**Step D — 先派 trimmed 单据前端**
+5. 01a 单据 + pending-task inbox（仅基于当前 backend APIs）
+
+**Step E — 资产前端**
 6. 03 固定资产前端（等 02 合并）
-7. 07a 通知铃铛 + 抽屉（等 06 合并）
 
-**Phase 4 — DEFERRED（不在本轮 dispatch）**
-- 01b workflow 追溯：先让 06 之后的 brief 给后端补 `GET /workflow/instances/:id` / `/workflow/instances/:id/tasks`
-- 07b 运费面板：等真实采购/销售/调货 React 详情页落地
+**Step F — 通知拆分执行**
+7. 07a 通知 bell + drawer（等 06 合并）
+8. 01b 保持 deferred，等后端补 workflow instance / task history read contract
+9. 07b 保持 blocked，等真实 React purchase/sales/store-transfer detail pages 存在后再发
 
-实际并发：Gemini 一条流（05 → 01a → 03 → 07a），Codex 一条流（04 → 02 → 06）。03 必须等 02 合并；07a 必须等 06 合并。
+推荐并发：
+- Codex：`04 -> 02 -> 06`
+- Gemini：`05 -> 01a -> 03 -> 07a`
 
-## 全局约束（每份 brief 都隐含遵守）
+## 全局约束
 
-1. **沟通语言**：工具调用与外部模型对话用 English；交付给用户的中文总结由 claude 翻译。
-2. **代码风格**：精简、零冗余；注释和文档非必要不写。
-3. **沙箱**：Codex / Gemini 禁止直接写文件系统，必须以 `unified diff patch` 返回。
-4. **不动既有功能**：每份 brief 明确"不动 X"段，严格遵守。
-5. **Postgres-ready DDL**：所有新 DDL 必须 `TIMESTAMPTZ` / `JSONB` / `DECIMAL(18,4)` / 命名 FK / 命名索引。
-6. **Scope 强制**：任何新增 Repo 方法的 `GetByID`/`List`/`GetByCode` 都必须接 `*auth.ActorScope`；scope 在 repo 层应用，不在 controller。
-7. **网盘 inject**：所有文件相关前端代码用浏览器标准 API（`<input type="file">` / `showOpenFilePicker()`），禁止写懒猫专属适配。
-8. **依据来源**：以项目代码 + 官方文档为准，禁止凭一般知识猜测。
-9. **结果输出**：手工验证或工具不足的内容写到 `Verification Notes`，不假设 PR comment 渠道。
+1. **返回格式**：所有 agent 仍以 `unified diff patch` 交付，不直接改工作树。
+2. **代码依据**：以当前 repo 代码为准，不引用对话推断。
+3. **Postgres-ready DDL**：所有新增 DDL 保持 `TIMESTAMPTZ` / `JSONB` / `DECIMAL(18,4)` / named FK / named index 兼容。
+4. **Scope discipline**：任何新增 repo read method 的 scope enforcement 放在 repo/usecase，不放 controller 拼 SQL。
+5. **无共享树附录**：02 和 04 各自自洽；不要再偷偷引入 `00b` 的等价物。
+6. **前端角色镜像**：凡是 brief 需要使用供应链角色，必须把 `ui/src/types/api.ts`、topbar role label、sidebar/nav role gating 一起更新。
+7. **结果记录**：手工验证、工具不足、浏览器兼容 caveat 一律写入 `Verification Notes` / `Open Questions`。
 
 ## 项目内文档锚
 
 - `docs/supply-chain-extension.md` —— 多门店 / scope / workflow 设计权威
-- `docs/domain.md` —— 领域模型
 - `docs/api.md` —— REST 命名约定
-- `docs/permissions.md` —— RBAC capability 矩阵
 - `docs/rewrite-frontend/` —— 前端架构与状态规约
-- `ui/src/lib/rbac/permissions.ts` —— **真实可用的 PERMISSION_KEYS 全集**（重写 v2 的事实依据）
-- `backend/internal/infrastructure/persistence/sqlite/schema.go::InitSchema` —— **真实的 AutoMigrate 入口**
-- `backend/internal/interfaces/rest/livesync/hub.go` —— **真实的 livesync 事件 schema**（当前只能广播 scope，无 user-targeted topic）
+- `ui/src/lib/rbac/permissions.ts` —— 当前真实的 `PERMISSION_KEYS`
+- `backend/internal/infrastructure/persistence/sqlite/schema.go::InitSchema` —— 当前 schema bootstrap 入口
+- `backend/internal/interfaces/rest/livesync/hub.go` —— 当前 livesync 事件结构（generic scopes only）
diff --git a/tasks/delegations/00b-shared-tree-convention.md b/tasks/delegations/00b-shared-tree-convention.md
deleted file mode 100644
index 99fc580..0000000
--- a/tasks/delegations/00b-shared-tree-convention.md
+++ /dev/null
@@ -1,97 +0,0 @@
-# Brief 00b — Shared tree convention
-
-**Type:** Cross-cutting design appendix
-**Used by:** Brief 02 (asset_categories), Brief 04 (product_categories)
-**Authority:** This document; aligns with `backend/internal/domain/entities/org_node.go` precedent
-**Status:** READY — claude will review before dispatching 02/04
-
-## Why this exists
-
-`org_nodes` already uses Adjacency list + materialized `path`. Brief 02 (`asset_categories`) and Brief 04 (`product_categories`) both introduce another tree. Without a shared convention, they will diverge on `code` segment rules, `path` separator, depth handling, reparent semantics, and soft-delete behavior — making future reporting and UI reuse painful.
-
-This appendix defines one shared schema shape and one shared mutation contract. Both briefs **must** follow it.
-
-## Shared DDL shape (Postgres-ready)
-
-```sql
-CREATE TABLE <name>_categories (
-    id          VARCHAR(64) PRIMARY KEY,
-    parent_id   VARCHAR(64) REFERENCES <name>_categories(id),
-    code        VARCHAR(64) NOT NULL,
-    name        VARCHAR(128) NOT NULL,
-    path        VARCHAR(512) NOT NULL,
-    depth       INT NOT NULL,
-    status      VARCHAR(32) NOT NULL DEFAULT 'active',   -- active | inactive
-    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
-    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
-    UNIQUE (parent_id, code)
-);
-CREATE INDEX idx_<name>_cat_parent ON <name>_categories(parent_id);
-CREATE INDEX idx_<name>_cat_path   ON <name>_categories(path varchar_pattern_ops);
-```
-
-Each brief may add columns beyond these (Brief 04 adds `coding_prefix`, `sku_sequence`, `sku_padding`, `sku_separator`). Don't rename the shared columns.
-
-## Semantics
-
-### `code`
-
-- ASCII slug: `[A-Z0-9_-]{1,64}`, uppercase preferred
-- Unique under one parent; not unique globally (so two leaves can both be called `MISC` under different parents)
-
-### `path`
-
-- Built from segment `code` values, joined by `/`, leading `/`
-- Example: `/EL/SMALL/RC` for a 3-level branch with codes EL → SMALL → RC
-- Always rebuilt from `parent.path + '/' + self.code` on create / reparent
-- Indexed with `varchar_pattern_ops` to support `WHERE path LIKE '/EL/%'` subtree queries
-
-### `depth`
-
-- Root = 0
-- Maintained on insert; rewritten on reparent
-- Hard cap: depth ≤ 5 (enforce in service layer; reject deeper inserts)
-
-### Reparent
-
-- Moving subtree X under new parent Y: recompute `path` and `depth` for every descendant in one transaction
-- Cycle prevention: reject if Y is in X's current subtree (`Y.path LIKE X.path + '%'`)
-
-### Delete
-
-- **Soft delete only**: set `status='inactive'`; never `DELETE FROM`
-- Reject inactivation if any descendant is `active` (must inactivate leaves first)
-- Reject inactivation if any business row still references the node (Brief 02: assets; Brief 04: products); return domain error `<name>_category_in_use`
-- Repository `List` defaults to `status='active'`; admin endpoints may pass an `include_inactive=true` flag
-
-## Repository contract
-
-Each tree's repository must expose:
-
-```go
-type CategoryRepository interface {
-    Create(ctx context.Context, cat *Category) error
-    GetByID(ctx context.Context, scope *auth.ActorScope, id string) (*Category, error)
-    GetByCode(ctx context.Context, scope *auth.ActorScope, parentID string, code string) (*Category, error)
-    ListSubtree(ctx context.Context, scope *auth.ActorScope, rootID string, includeInactive bool) ([]Category, error)
-    ListChildren(ctx context.Context, scope *auth.ActorScope, parentID string, includeInactive bool) ([]Category, error)
-    Update(ctx context.Context, cat *Category) error
-    Reparent(ctx context.Context, id string, newParentID string) error
-    SetStatus(ctx context.Context, id string, status string) error
-}
-```
-
-Notes:
-- Asset/product trees are **company-global** (no `org_node_id`); `ActorScope` is accepted for uniformity and future RBAC, but current implementations may ignore it (don't filter by scope) until per-store category visibility becomes a product requirement
-- `Reparent` and `SetStatus` mutate `path`/`depth`/`status` atomically inside one transaction
-
-## Migration hook
-
-Both briefs add the new entity to the existing `sqlite.InitSchema` model slice. **Do not** introduce a `migrations/` package or runner. One-shot backfills (e.g. brief 04's `category_name → category_id` migration) live as a function called from `wire.go` after `InitSchema` returns, gated by an idempotency check (skip if any rows already have the target column populated).
-
-## What this convention does NOT cover
-
-- Permission model (each brief decides whether category CRUD is admin-only or scoped)
-- UI tree component behavior (Brief 03 / future product-master frontend decides)
-- Cross-tree references (no foreign keys between `asset_categories` and `product_categories`)
-- Versioning / history (out of scope — append `audit_logs` rows from the service if needed)
diff --git a/tasks/delegations/01-frontend-m2-supply-chain.md b/tasks/delegations/01-frontend-m2-supply-chain.md
deleted file mode 100644
index e7929d1..0000000
--- a/tasks/delegations/01-frontend-m2-supply-chain.md
+++ /dev/null
@@ -1,130 +0,0 @@
-# Brief 01 — Frontend M2: Supply-chain documents + Approval inbox
-
-**Assignee:** Gemini
-**Type:** Frontend implementation
-**Estimated scope:** ~6-8 React 19 route modules + state hooks + form components
-**Prereqs:** None (backend REST is ready)
-
-## Background
-
-`cloudpsi` is a multi-store PSI system. Backend has shipped:
-- Three new business documents: order requests / store-to-store transfers / stock damage reports
-- A workflow engine (OR-join + conditional routing + field-level audit)
-- 6 roles: `store_clerk` / `store_manager` / `product_lead` / `operations_lead` / `supply_chain_lead` / `owner|admin`
-
-The React 19 frontend has finished M0 (shell/auth/router/RBAC) and M1 (master data + inventory). This brief is M2: ship the three new documents plus the approval inbox, so store_clerk → store_manager → biz_review → supply_chain_execute is end-to-end usable in the browser.
-
-## Goal (1-sentence)
-
-Three users in three browser tabs (store_clerk / store_manager / supply_chain_lead) can collaboratively complete one `order_request` from creation through fulfillment without hitting the legacy Vue UI.
-
-## In scope
-
-### Pages (under `ui/src/features/`)
-
-1. **`supply-chain/order-requests/`** — list + draft editor + detail
-2. **`supply-chain/store-transfers/`** — list + draft editor + detail
-3. **`supply-chain/stock-damages/`** — list + draft editor + detail
-4. **`workflow/inbox/`** — "我的待办" tasks page (lists pending `workflow_tasks` assigned to current user, approve/reject actions)
-5. **`workflow/instances/`** — workflow instance trace page (read-only, shows node history, who approved when, current state)
-
-### Shared
-
-6. **`shared/document-status-badge.tsx`** — unified status badge consuming workflow instance status
-7. **`shared/approval-timeline.tsx`** — vertical timeline of completed/pending/superseded tasks
-8. **`api/supply-chain.ts`** — typed REST client wrappers for endpoints below
-
-### REST endpoints already on the backend
-
-```
-POST   /api/v1/order-requests
-GET    /api/v1/order-requests
-GET    /api/v1/order-requests/:id
-POST   /api/v1/order-requests/:id/resubmit
-POST   /api/v1/store-transfers
-GET    /api/v1/store-transfers
-GET    /api/v1/store-transfers/:id
-POST   /api/v1/store-transfers/:id/resubmit
-POST   /api/v1/stock-damages
-GET    /api/v1/stock-damages
-GET    /api/v1/stock-damages/:id
-POST   /api/v1/stock-damages/:id/resubmit
-GET    /api/v1/workflow/definitions
-GET    /api/v1/workflow/tasks                 # 我的待办
-POST   /api/v1/workflow/tasks/:id/approve
-POST   /api/v1/workflow/tasks/:id/reject
-```
-
-Confirm exact request/response shapes from `backend/internal/interfaces/rest/controllers/supply_chain.go` before coding — do not guess from this brief.
-
-## Role-scoped sidebar
-
-The Sidebar must show different sections based on the current user's role + scope (resolved from `/api/v1/auth/me` + `user_store_memberships`):
-
-| Role | Visible sections |
-|------|------------------|
-| `store_clerk` | 订货请求（仅本店）、待办、库存查询 |
-| `store_manager` | 订货请求 + 报损（本店）、待办、库存 |
-| `product_lead` / `operations_lead` | 待办（业务审）、订货请求只读全公司、报表 |
-| `supply_chain_lead` | 待办（执行）、订货请求全公司、调货全公司、采购入库联动 |
-| `owner` / `admin` | 全部 |
-
-Do **not** hardcode role lists in the Sidebar — drive it from a single `canSeeSection(role, scope, section)` predicate so it is testable in isolation.
-
-## UX rules
-
-1. **Draft autosave**: every form persists draft to `localStorage` keyed by `userId + docType + tempId`. On reload, ask "继续编辑草稿?" before discarding.
-2. **Submit confirmation**: show a structured preview (商品 / 数量 / 总金额 / 收件门店) before final `POST`. No silent submits.
-3. **OR-join task display**: when a node has multiple candidates (e.g. `biz_review` produces tasks for both `product_lead` and `operations_lead`), the inbox shows the task with a "OR" badge and explains "其他候选审批后此项会消失".
-4. **Reject feedback**: rejecting a task requires a comment (min 5 chars). On reject the source document goes back to `draft`; the original creator sees a banner with reject comments and a "重新提交" button calling `/resubmit`.
-5. **No optimistic writes for approve/reject**: hit the server, wait, then update — these change inventory state via the supply_chain_execute terminal node and must reflect reality.
-
-## State management
-
-- Per-page **TanStack Query** (or whatever the M0 chose — check `ui/src/lib/`) for server cache; invalidate the relevant query key on approve/reject.
-- Global **app shell store** for `currentUser` + `actorScope` only; do not put document lists in global state.
-- Workflow inbox polls every 30 s when the page is focused; pauses on blur.
-
-## Out of scope
-
-- AI Text-to-SQL query bar (separate module)
-- Notification bell in topbar (brief 07)
-- Scan/photo upload widgets (brief 05; this brief just leaves a "TODO: barcode" placeholder slot in the order-request item editor)
-- Fixed-asset documents (brief 03)
-- Freight records column on documents (brief 06/07 will add it)
-- Visual workflow definition editor (explicitly forbidden by `docs/supply-chain-extension.md` §0)
-
-## Don't touch
-
-- `ui/src-vue/**` (legacy Vue UI — do not edit; will be removed in a later milestone)
-- `ui/src/features/auth/**` (already done in M0)
-- `ui/src/features/master-data/**` (already done in M1; only consume its product/store/warehouse types)
-- Any backend Go code
-
-## Acceptance checklist
-
-1. ✅ A `store_clerk` of store A can create an `order_request` with 3 items and submit it.
-2. ✅ That submission shows up in `store_manager` of store A's inbox; approving advances the workflow.
-3. ✅ After `store_manager` approval, **both** `product_lead` and `operations_lead` see one pending task each labeled "OR".
-4. ✅ When `product_lead` approves, `operations_lead`'s task switches to `superseded` (greyed out, "已被其他审批人完成").
-5. ✅ If `total_amount_cents > 1_000_000`, after biz_review the next task goes to `owner` (verify conditional routing wired correctly).
-6. ✅ `supply_chain_lead` approving the final node triggers inventory write via existing `purchase_inbound` usecase (verify by checking inventory page shows the delta).
-7. ✅ `store_clerk` of store B cannot see store A's order requests (Data Scope isolation).
-8. ✅ Rejecting any task returns the document to `draft` and shows the comment to the creator; clicking "重新提交" calls `/resubmit` successfully.
-9. ✅ All five pages have loading / empty / error states (no naked spinners or thrown errors).
-10. ✅ `cd ui && npm run typecheck && npm run build` pass.
-11. ✅ Add at least 3 Playwright specs under `ui/e2e/`: (a) full happy-path collaboration, (b) reject + resubmit, (c) data-scope isolation between two stores.
-
-## Deliverable format
-
-Return one `unified diff patch` covering all changed files. Do **not** write files directly. After the patch, list any open questions in a separate "Open Questions" section.
-
-## Reference docs (read first, before writing code)
-
-- `docs/supply-chain-extension.md` (authoritative on roles, workflow JSON, scope)
-- `docs/rewrite-frontend/03-architecture.md`
-- `docs/rewrite-frontend/06-state-management.md`
-- `docs/rewrite-frontend/07-routing-auth.md`
-- `docs/rewrite-frontend/10-forms-validation.md`
-- `docs/permissions.md`
-- `backend/internal/interfaces/rest/controllers/supply_chain.go` (request/response source of truth)
diff --git a/tasks/delegations/01a-frontend-supply-chain-documents.md b/tasks/delegations/01a-frontend-supply-chain-documents.md
index cfda228..f318127 100644
--- a/tasks/delegations/01a-frontend-supply-chain-documents.md
+++ b/tasks/delegations/01a-frontend-supply-chain-documents.md
@@ -1,28 +1,29 @@
-# Brief 01a — Frontend: Supply-chain documents + Approval inbox (trimmed)
+# Brief 01a — Frontend: Supply-chain documents + Approval inbox (trimmed, v3)
 
 **Assignee:** Gemini
 **Type:** Frontend implementation
 **Estimated scope:** ~4 React 19 route modules + state hooks + form components
-**Prereqs:** None (backend REST is ready)
+**Prereqs:** None (backend REST is ready for the trimmed scope)
 **Supersedes:** the original Brief 01
 
-## What changed vs v1
+## What changed vs the previous cut
 
-v1 over-promised. Cut for this brief:
-- ❌ Workflow instance trace page — backend exposes only `GET /workflow/tasks` (pending only); deferred to Brief 01b
-- ❌ "OR-join superseded badge" — no API returns superseded task lists; tasks just disappear from your inbox
-- ❌ Creator-side reject banner with stored comment — current document responses don't expose reject comments; deferred to Brief 01b
-- ❌ Sidebar gated on `actor_scope` / `user_store_memberships` — `/api/v1/me` returns only the `User` record today; gate on `user.role` + the existing `PERMISSION_KEYS`
+This brief stays trimmed to the APIs that exist **today**:
+- ❌ No workflow instance trace page — backend still exposes only `GET /workflow/tasks` (pending only)
+- ❌ No visible `superseded` rows in the inbox — sibling OR tasks simply disappear after refresh
+- ❌ No creator-visible reject comment text — current document detail payloads do not expose it
+- ❌ No sidebar gating from browser-visible `actorScope` / `user_store_memberships` — `/api/v1/me` returns the raw `User` object only
 
-These cuts are not work to skip — they're work that needs backend contract changes first. Brief 01b lists what backend must ship before that UI can land.
+Newly re-verified against the repo:
+- `ui/src/types/api.ts`, `ui/src/shell/topbar/user-menu.tsx`, and `ui/src/shell/sidebar/nav-items.ts` still mirror legacy roles (`buyer` / `seller` / `warehouse_clerk`). This brief must extend those client-side role mirrors before wiring supply-chain page gates.
 
 ## Background
 
-Backend has shipped three new document types + workflow engine + scope middleware. The React 19 frontend has finished M0 (shell/auth/router/RBAC/i18n) and M1 (master data + inventory). This brief is the **trimmed** M2: ship the three new documents plus the pending-task inbox, all driven by existing API contracts only.
+Backend has shipped three new supply-chain document types + workflow engine + scope middleware. The React 19 frontend has finished M0 (shell/auth/router/RBAC/i18n) and M1 (master data + inventory). This brief is the **dispatchable** M2 slice: ship the three new documents plus the pending-task inbox, using only contracts the backend already exposes.
 
-## Goal (1-sentence)
+## Goal (1 sentence)
 
-Three users in three browser tabs (store_clerk / store_manager / supply_chain_lead) can collaboratively run one `order_request` from creation through fulfillment using only the APIs the backend exposes today.
+Three users in three browser tabs (`store_clerk` / `store_manager` / `supply_chain_lead`) can collaboratively run one `order_request` from creation through fulfillment using only the APIs the backend exposes today.
 
 ## In scope
 
@@ -31,12 +32,13 @@ Three users in three browser tabs (store_clerk / store_manager / supply_chain_le
 1. **`supply-chain/order-requests/`** — list + draft editor + detail
 2. **`supply-chain/store-transfers/`** — list + draft editor + detail
 3. **`supply-chain/stock-damages/`** — list + draft editor + detail
-4. **`workflow/inbox/`** — "我的待办" (lists pending `workflow_tasks` assigned to current user, approve/reject actions)
+4. **`workflow/inbox/`** — 我的待办（lists pending `workflow_tasks` assigned to current user, approve/reject actions)
 
 ### Shared
 
 5. **`shared/document-status-badge.tsx`** — unified status badge from document status enum
-6. **`api/supply-chain.ts`** — typed REST client wrappers (use existing `ui/src/lib/api/client.ts` + `envelope` pattern, mirror `auth.ts` style)
+6. **`gating.ts`** inside the feature — one place for supply-chain role gating + nav visibility
+7. **`ui/src/lib/api/resources/supply-chain.ts`** — typed REST client wrappers using the existing `client.ts` + `envelope` pattern
 
 ### REST endpoints already on the backend
 
@@ -61,78 +63,82 @@ POST   /api/v1/workflow/tasks/:id/reject
 
 Confirm exact request/response shapes from `backend/internal/interfaces/rest/controllers/supply_chain.go` before coding.
 
-## Role + permission gating
+## Role + nav gating
 
-The Sidebar derives section visibility from `GET /api/v1/me` (returns `{ user: { role, ... } }`) plus the existing `PERMISSION_KEYS` profile (already loaded by M0 — see `ui/src/lib/rbac/permissions.ts`).
+The Sidebar must derive visibility from `GET /api/v1/me` (`user.role`) plus the existing permission profile. Do not assume `user_store_memberships` or `actorScope` are exposed to the browser yet. If membership-aware labels are required, add a dedicated backend endpoint first and make it an explicit dependency of this brief.
 
-| Section | Visibility predicate |
-|---------|---------------------|
+Current repo note:
+- `GET /api/v1/me` unwraps to the raw `User` object, not `{ user: ... }`
+- the existing admin-console permission matrix still enumerates legacy roles only
+- therefore the new supply-chain sections in this brief are **role-driven first**; use the existing permission profile opportunistically where it already exists, but do not invent new permission keys or block implementation on backend RBAC expansion
+
+Recommended section visibility table:
+
+| Section | Visible when |
+|---------|--------------|
 | 订货请求 | `user.role IN ('store_clerk','store_manager','product_lead','operations_lead','supply_chain_lead','admin','owner')` |
 | 门店间调货 | `user.role IN ('store_manager','supply_chain_lead','admin','owner')` |
 | 报损 | `user.role IN ('store_clerk','store_manager','supply_chain_lead','admin','owner')` |
-| 我的待办 | always visible |
-
-**Do not** invent new permission keys like `create_order_request` — use role checks until backend adds them. If a permission-key migration happens later, this gating is the one place to flip.
+| 我的待办 | 所有已登录用户 |
 
-Action-button gating inside each page uses the same predicate; do not duplicate the table — define it once in a `gating.ts` file inside the feature.
+Do **not** scatter these checks across components. Define them once in a feature-local `gating.ts` and reuse them in router/sidebar/page actions.
 
 ## UX rules
 
-1. **Draft autosave**: every form persists draft to `localStorage` keyed by `userId + docType + tempId`. On reload, prompt "继续编辑草稿?" before discarding.
+1. **Draft autosave**: every form persists draft to `localStorage` keyed by `userId + docType + tempId`. On reload, prompt `继续编辑草稿?` before discarding.
 2. **Submit confirmation**: show a structured preview (商品 / 数量 / 总金额 / 收件门店) before final `POST`. No silent submits.
-3. **OR-join in inbox**: when a workflow task is one of multiple candidates for a node, display a small "OR" hint on the card. After approving/rejecting OR after refreshing, sibling tasks simply disappear from the inbox (no separate "superseded" badge — backend doesn't expose that state in the pending list).
-4. **Reject feedback**: rejecting a task requires a comment (min 5 chars) posted to `/reject`. On reject, the **creator's document detail** shows status `draft` and offers a "重新提交" button calling `/resubmit`. The reject comment itself is **not** displayed to the creator in this brief (no backend field); show a generic banner "此单据被驳回，请编辑后重新提交".
-5. **No optimistic writes for approve/reject**: hit the server, wait, then update — approve at terminal node triggers inventory write via existing `purchase_inbound` usecase.
+3. **OR-join inbox hint**: when a workflow task is one of multiple candidates for a node, display a small `OR` hint on the card. After another candidate acts, this user's sibling task simply disappears from the pending list on refresh.
+4. **Reject feedback**: rejecting a task requires a comment (min 5 chars) posted to `/reject`. On reject, the creator-side document detail should show status `draft` and a generic banner such as `此单据被驳回，请编辑后重新提交`; the actual reject comment text is out of scope here.
+5. **No optimistic writes for approve/reject**: wait for the server response, then refetch. Final approvals have inventory side effects.
+6. **Role mirror cleanup is in scope**: update the frontend role union / topbar labels / nav role gating so seeded supply-chain users render correctly instead of falling back to raw strings or hidden sections.
 
 ## State management
 
-- Use TanStack Query for server cache (confirm M0 chose this — check `ui/src/lib/`). Invalidate the relevant query key on approve/reject.
-- Global app shell store holds only `currentUser` + the RBAC profile (already wired by M0).
-- Workflow inbox polls every 30 s when focused; pauses on blur. **Do not** assume an SSE-driven push for tasks in this brief.
+- Use TanStack Query for server cache and invalidation.
+- Keep document lists local to the feature; only `currentUser` + permission profile stay in global auth/shell state.
+- Workflow inbox polls every 30 s while focused and pauses on blur.
+- Do **not** assume notification SSE or a workflow history stream in this brief.
 
 ## Out of scope
 
-- AI Text-to-SQL bar (separate)
-- Notification bell (Brief 07a)
-- Scan/photo widgets (Brief 05 — leaves a callable slot)
-- Fixed-asset documents (Brief 03)
-- Freight columns / panel (Brief 06/07b)
-- Visual workflow definition editor (forbidden by `docs/supply-chain-extension.md` §0)
-- Workflow instance trace UI (Brief 01b)
-- Creator-visible reject comment text (Brief 01b)
+- Workflow instance trace UI / reject-comment timeline (`01b`)
+- Notification bell (`07a`)
+- Scan/photo widgets (`05`)
+- Fixed-asset pages (`03`)
+- Freight columns / panel (`06` / `07b`)
+- Visual workflow definition editor
 
 ## Don't touch
 
-- `ui/src-vue/**` (legacy)
-- `ui/src/features/auth/**`
-- `ui/src/features/master-data/**` (consume types only)
+- `ui/src-vue/**`
 - Backend Go code
+- Existing M1 master-data feature internals except for importing shared types/utilities
 
 ## Acceptance checklist
 
-1. ✅ A `store_clerk` of store A can create an `order_request` with 3 items and submit it.
-2. ✅ That submission appears in `store_manager` of store A's inbox; approving advances the workflow.
-3. ✅ After `store_manager` approval, **both** `product_lead` and `operations_lead` see the OR task in their inboxes (OR hint visible).
-4. ✅ When `product_lead` approves, `operations_lead`'s inbox item disappears on next refresh; no error.
-5. ✅ If `total_amount_cents > 1_000_000`, after biz_review the next pending task goes only to `owner` (verify by inspecting which inbox it appears in).
-6. ✅ `supply_chain_lead` approving the final node triggers inventory write via existing `purchase_inbound` usecase (verify by checking the inventory page delta).
-7. ✅ `store_clerk` of store B cannot see store A's order requests (Data Scope — server returns scoped list).
-8. ✅ Rejecting any task returns the source document to `draft` and the creator sees a generic banner with a "重新提交" button calling `/resubmit`.
-9. ✅ All four pages have loading / empty / error states (no naked spinners, no thrown errors).
-10. ✅ New routes registered in `ui/src/app/router.tsx` and reachable from the sidebar.
-11. ✅ `cd ui && npm run typecheck && npm run build` pass.
-12. ✅ Add at least 3 Playwright specs under `ui/e2e/`: (a) full happy-path collaboration across 3 sessions, (b) reject + resubmit, (c) data-scope isolation between two stores.
+1. ✅ Supply-chain roles can log in without breaking the frontend role union / user-menu labels / sidebar role gating.
+2. ✅ A `store_clerk` of store A can create an `order_request` with 3 items and submit it.
+3. ✅ That submission appears in store A `store_manager` inbox; approving advances the workflow.
+4. ✅ After `store_manager` approval, both `product_lead` and `operations_lead` see the OR task in their inboxes.
+5. ✅ When `product_lead` approves, `operations_lead`'s pending item disappears on next refresh; no fake `superseded` row is required.
+6. ✅ If `total_amount_cents > 1_000_000`, the next pending task appears in `owner` inbox after biz review.
+7. ✅ `supply_chain_lead` final approval triggers the existing inventory write path (verify via inventory delta).
+8. ✅ `store_clerk` of store B cannot see store A order requests.
+9. ✅ Rejecting any task returns the document to `draft` and the creator sees a generic resubmit banner + `/resubmit` action.
+10. ✅ All four pages have loading / empty / error states.
+11. ✅ New routes are registered in `ui/src/app/router.tsx` and reachable from the sidebar/nav.
+12. ✅ `cd ui && npm run typecheck && npm run build` pass.
+13. ✅ At least 3 Playwright specs cover: happy path, reject + resubmit, and cross-store isolation.
 
 ## Deliverable format
 
-Return one `unified diff patch` covering all changed files. Do not write files directly. End with `Verification Notes` (anything you tested manually) and `Open Questions` (any backend response shape that contradicts this brief).
+Return one `unified diff patch` covering all changed files. Do not write files directly. End with `Verification Notes` and `Open Questions`.
 
 ## Reference docs
 
-- `docs/supply-chain-extension.md` (roles, workflow JSON, scope)
+- `docs/supply-chain-extension.md`
 - `docs/rewrite-frontend/03-architecture.md` / `06-state-management.md` / `07-routing-auth.md` / `10-forms-validation.md`
-- `docs/permissions.md`
-- `backend/internal/interfaces/rest/controllers/supply_chain.go` (request/response source of truth)
-- `ui/src/lib/api/resources/auth.ts` (mirror this client style)
-- `ui/src/lib/rbac/permissions.ts` (PERMISSION_KEYS full list)
-- `ui/src/app/router.tsx` (register new routes here)
+- `backend/internal/interfaces/rest/controllers/supply_chain.go`
+- `ui/src/lib/api/resources/auth.ts`
+- `ui/src/lib/rbac/permissions.ts`
+- `ui/src/app/router.tsx`
diff --git a/tasks/delegations/02-backend-fixed-asset.md b/tasks/delegations/02-backend-fixed-asset.md
index b31fda3..56585a1 100644
--- a/tasks/delegations/02-backend-fixed-asset.md
+++ b/tasks/delegations/02-backend-fixed-asset.md
@@ -1,77 +1,99 @@
-# Brief 02 — Backend: Fixed-asset lifecycle module (v2)
+# Brief 02 — Backend: Fixed-asset lifecycle module (v3)
 
 **Assignee:** Codex
 **Type:** Backend feature (new domain)
-**Estimated scope:** 6 new entities + 6 repos + 5 services + REST controllers + 3 workflow definitions seed
-**Prereqs:** `00b-shared-tree-convention.md`
+**Estimated scope:** 6 new entities + repos + services + REST controllers + workflow seeds
+**Prereqs:** None
 
-## What changed vs v1
+## What changed vs the previous draft
 
-Codex's review of v1 caught these:
-- ❌ Wrong file layout — current repo lives under `infrastructure/persistence/sqlite/repository/`, not flat `sqlite/*.go`
-- ❌ No `migrations/*.go` convention exists; schema goes through `sqlite.InitSchema`
-- ❌ Wrong dependency on Brief 04 for asset barcode — Brief 04 is product-SKU only
-- ❌ Asset capabilities cited as existing in RBAC — they don't
-- ❌ Cited `docs/asset-management.md` that doesn't exist
-
-This v2 fixes all of the above.
+- This brief no longer depends on `00b-shared-tree-convention.md`; the asset-category contract is self-contained here.
+- Repository layout, schema bootstrap, and boot wiring stay aligned with the current repo (`sqlite/repository/`, `sqlite.InitSchema`, `backend/wire.go`).
+- `assets.code` remains user-provided in this brief; it is **not** coupled to Brief 04.
+- This brief itself is the temporary source of truth for asset lifecycle invariants until a dedicated product doc exists.
 
 ## Background
 
-`cloudpsi` is a multi-store PSI system; supply-chain extension (multi-store + workflow engine) has landed. Fixed assets were explicitly deferred. Build this module from zero against the existing patterns.
-
-## Goal (1-sentence)
+`cloudpsi` already has multi-store scope + workflow infrastructure, but fixed assets were deferred. Build the asset module from zero against the current backend patterns.
 
-A `supply_chain_lead` can register an asset, a user can claim it (workflow-approved), anyone can submit a repair (workflow-approved with cost-based escalation), and `admin`/`owner` can scrap it (workflow-approved) — every state change is auditable.
+## Goal (1 sentence)
 
-## Domain lifecycle invariants (canonical — this brief is the source of truth)
+A `supply_chain_lead` can register an asset, a user can claim it through workflow approval, anyone can submit a repair that escalates by cost, and `admin` / `owner` can scrap it — every state change is auditable and scope-safe.
 
-Since `docs/asset-management.md` doesn't exist yet, this brief defines:
+## Domain lifecycle invariants (canonical for this brief)
 
 | Transition | Source status | Target status | Trigger |
 |------------|---------------|---------------|---------|
 | Register | (n/a) | `in_stock` | `POST /assets` |
-| Claim approved | `in_stock` | `assigned` | `asset_claim` workflow terminal node |
-| Return | `assigned` | `in_stock` | `POST /asset-claims/:id/return` (no approval) |
-| Repair start | `in_stock` or `assigned` | `under_repair` | `asset_repair` workflow terminal node |
+| Claim approved | `in_stock` | `assigned` | `asset_claim` workflow terminal hook |
+| Return | `assigned` | `in_stock` | `POST /asset-claims/:id/return` |
+| Repair start | `in_stock` or `assigned` | `under_repair` | `asset_repair` workflow terminal hook |
 | Repair complete | `under_repair` | prior status (`in_stock` or `assigned`) | `POST /asset-repairs/:id/complete` |
-| Scrap approved | any except `retired` | `retired` | `asset_scrap` workflow terminal node |
+| Scrap approved | any except `retired` | `retired` | `asset_scrap` workflow terminal hook |
+
+A `retired` asset rejects further claim/repair/scrap submissions with domain error `asset_retired`.
+
+## Asset category contract (self-contained; no shared appendix)
+
+Use an adjacency-list tree plus materialized `path` for **asset categories only**:
+
+```sql
+CREATE TABLE asset_categories (
+    id          VARCHAR(64) PRIMARY KEY,
+    parent_id   VARCHAR(64) REFERENCES asset_categories(id),
+    code        VARCHAR(64) NOT NULL,
+    name        VARCHAR(128) NOT NULL,
+    path        VARCHAR(512) NOT NULL,
+    depth       INT NOT NULL,
+    status      VARCHAR(32) NOT NULL DEFAULT 'active',
+    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
+    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
+    UNIQUE (parent_id, code)
+);
+CREATE INDEX idx_asset_cat_parent ON asset_categories(parent_id);
+CREATE INDEX idx_asset_cat_path   ON asset_categories(path varchar_pattern_ops);
+```
 
-A `retired` asset rejects all further claim/repair/scrap submissions with domain error `asset_retired`.
+Required semantics:
+- `code` is an ASCII segment, unique under one parent.
+- `path` is built from `code` segments with a leading `/` (example: `/IT/LAPTOP/DEV`).
+- `depth` is root=`0`; reject inserts deeper than 5 levels.
+- Reparent rewrites `path` + `depth` for the full subtree inside one transaction and rejects cycles.
+- Delete is soft only (`status='inactive'`); reject inactivation if active descendants exist or if any active asset still references the category.
 
 ## Entities
 
 | Entity | File | Purpose |
 |--------|------|---------|
-| `AssetCategory` | `backend/internal/domain/entities/asset_category.go` | Multi-level category (follow `00b-shared-tree-convention.md` shape) |
+| `AssetCategory` | `backend/internal/domain/entities/asset_category.go` | Asset-only category tree |
 | `Asset` | `backend/internal/domain/entities/asset.go` | The physical item with lifecycle status |
-| `AssetEvent` | `backend/internal/domain/entities/asset_event.go` | Append-only timeline of state changes |
+| `AssetEvent` | `backend/internal/domain/entities/asset_event.go` | Append-only status timeline |
 | `AssetClaim` | `backend/internal/domain/entities/asset_claim.go` | Workflow-tracked claim request |
 | `AssetRepair` | `backend/internal/domain/entities/asset_repair.go` | Workflow-tracked repair ticket |
 | `AssetScrap` | `backend/internal/domain/entities/asset_scrap.go` | Workflow-tracked retirement request |
 
 ## Postgres-ready DDL
 
-`asset_categories` follows `00b-shared-tree-convention.md` exactly (substitute `<name>` = `asset`). The 5 other tables:
+Besides `asset_categories`, create the following tables:
 
 ```sql
 CREATE TABLE assets (
-    id              VARCHAR(64)  PRIMARY KEY,
-    code            VARCHAR(64)  NOT NULL UNIQUE,         -- 资产编号（人读 + 扫码）
+    id              VARCHAR(64) PRIMARY KEY,
+    code            VARCHAR(64) NOT NULL UNIQUE,
     name            VARCHAR(128) NOT NULL,
-    category_id     VARCHAR(64)  NOT NULL REFERENCES asset_categories(id),
-    org_node_id     VARCHAR(64)  NOT NULL REFERENCES org_nodes(id),
-    store_id        VARCHAR(64)  REFERENCES stores(id),   -- 当前归属门店（NULL = 公司总仓）
-    holder_user_id  VARCHAR(36)  REFERENCES users(id),    -- 当前持有人（assigned 时必填）
-    status          VARCHAR(32)  NOT NULL,                -- in_stock | assigned | under_repair | retired
+    category_id     VARCHAR(64) NOT NULL REFERENCES asset_categories(id),
+    org_node_id     VARCHAR(64) NOT NULL REFERENCES org_nodes(id),
+    store_id        VARCHAR(64) REFERENCES stores(id),
+    holder_user_id  VARCHAR(36) REFERENCES users(id),
+    status          VARCHAR(32) NOT NULL,
     purchase_date   DATE,
     purchase_cost_cents BIGINT,
-    supplier_id     VARCHAR(64)  REFERENCES suppliers(id),
+    supplier_id     VARCHAR(64) REFERENCES suppliers(id),
     warranty_until  DATE,
     spec_json       JSONB,
     remark          VARCHAR(1024),
-    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
-    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
+    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
+    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
 );
 CREATE INDEX idx_assets_status   ON assets(status);
 CREATE INDEX idx_assets_org      ON assets(org_node_id);
@@ -82,11 +104,11 @@ CREATE INDEX idx_assets_category ON assets(category_id);
 CREATE TABLE asset_events (
     id            VARCHAR(64) PRIMARY KEY,
     asset_id      VARCHAR(64) NOT NULL REFERENCES assets(id),
-    event_type    VARCHAR(32) NOT NULL,                   -- acquired | assigned | returned | repair_started | repair_completed | scrapped
+    event_type    VARCHAR(32) NOT NULL,
     from_status   VARCHAR(32),
     to_status     VARCHAR(32) NOT NULL,
     actor_user_id VARCHAR(36) NOT NULL,
-    biz_ref_type  VARCHAR(32),                            -- AssetClaim | AssetRepair | AssetScrap | (NULL = direct admin write)
+    biz_ref_type  VARCHAR(32),
     biz_ref_id    VARCHAR(64),
     payload_json  JSONB,
     occurred_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
@@ -101,7 +123,7 @@ CREATE TABLE asset_claims (
     org_node_id   VARCHAR(64) NOT NULL REFERENCES org_nodes(id),
     expected_return_date DATE,
     purpose       VARCHAR(1024),
-    status        VARCHAR(32) NOT NULL,                   -- draft|submitted|approved|fulfilled|canceled|rejected
+    status        VARCHAR(32) NOT NULL,
     created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
     updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
 );
@@ -118,7 +140,7 @@ CREATE TABLE asset_repairs (
     estimated_cost_cents BIGINT,
     actual_cost_cents    BIGINT,
     status        VARCHAR(32) NOT NULL,
-    prior_asset_status VARCHAR(32),                       -- 记录维修前状态，便于完成时回写
+    prior_asset_status VARCHAR(32),
     created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
     updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
 );
@@ -139,99 +161,70 @@ CREATE TABLE asset_scraps (
 CREATE INDEX idx_asset_scraps_status ON asset_scraps(status);
 ```
 
-`assets.code` is user-provided in this brief; uniqueness is enforced at DB level. Auto-generation of asset codes is **future work**, not coupled to Brief 04 (which is product-SKU only).
+`assets.code` is user-provided in this brief. Enforce uniqueness only; any asset barcode auto-generation is future work.
 
 ## File layout (current repo convention)
 
 ```
 backend/internal/domain/entities/
-  asset_category.go
-  asset.go
-  asset_event.go
-  asset_claim.go
-  asset_repair.go
-  asset_scrap.go
-
 backend/internal/domain/repositories/
-  asset_category_repository.go
-  asset_repository.go
-  asset_event_repository.go
-  asset_claim_repository.go
-  asset_repair_repository.go
-  asset_scrap_repository.go
-
 backend/internal/infrastructure/persistence/sqlite/repository/
-  asset_category_repository.go
-  asset_repository.go
-  asset_event_repository.go
-  asset_claim_repository.go
-  asset_repair_repository.go
-  asset_scrap_repository.go
-
 backend/internal/usecase/asset/
-  service.go               # façade
-  category_service.go      # CRUD asset categories per 00b
-  registry_service.go      # create asset / list / get / lookup-by-code
-  claim_service.go         # submit + workflow terminal hook → assign
-  repair_service.go        # submit + workflow terminal hook → start + manual complete
-  scrap_service.go         # submit + workflow terminal hook → retire
-
 backend/internal/interfaces/rest/controllers/asset.go
 backend/internal/interfaces/rest/router/routes/asset.go
-backend/internal/infrastructure/persistence/sqlite/schema.go   # add 6 new entities to InitSchema model slice
-backend/wire.go                                                # assemble repos + services
+backend/internal/infrastructure/persistence/sqlite/schema.go
+backend/wire.go
 ```
 
-Schema bootstrap follows the existing pattern in `backend/internal/infrastructure/persistence/sqlite/schema.go::InitSchema` — add the 6 new entities to the `models` slice. **Do not** introduce a `migrations/` package.
+Schema bootstrap follows the current pattern: add the 6 entities to `sqlite.InitSchema` and wire any idempotent seed helper from `backend/wire.go`. Do **not** introduce a `migrations/` package.
 
 ## Workflow definitions to seed
 
-Three definitions, seeded into the existing `workflow_definitions` table via a `seedAssetWorkflows(db)` function called from `wire.go` after `InitSchema` (idempotent: skip rows where `(code, version)` already exists):
+Seed three workflow definitions through an idempotent helper called from `wire.go` after `InitSchema`:
 
-1. **`asset_claim` v1**:
-   - `store_manager_review` (role=store_manager, scope=same_store)
-   - → `admin_review` (role=admin, scope=global)
-   - → `__end__` → terminal hook: write `asset_events('assigned')`, set `assets.holder_user_id`, `status='assigned'`
+1. **`asset_claim` v1**
+   - `store_manager_review` (`role=store_manager`, `scope=same_store`)
+   - `admin_review` (`role=admin`, `scope=global`)
+   - terminal hook writes `asset_events('assigned')`, sets `assets.holder_user_id`, and flips `status='assigned'`
 
-2. **`asset_repair` v1**:
-   - `store_manager_review` (role=store_manager, scope=same_store)
-   - conditional: if `context.estimated_cost_cents > 100000` → `admin_review` (role=admin) → `__end__`
-   - else → `__end__`
-   - Terminal hook: record `prior_asset_status` on the repair row, write `asset_events('repair_started')`, set `assets.status='under_repair'`
-   - Manual `POST /asset-repairs/:id/complete`: writes `asset_events('repair_completed')`, restores `assets.status` from `prior_asset_status`
+2. **`asset_repair` v1**
+   - `store_manager_review`
+   - conditional `estimated_cost_cents > 100000` => `admin_review`
+   - terminal hook records `prior_asset_status`, writes `asset_events('repair_started')`, sets `assets.status='under_repair'`
+   - `POST /asset-repairs/:id/complete` writes `asset_events('repair_completed')` and restores `assets.status` from `prior_asset_status`
 
-3. **`asset_scrap` v1**:
-   - `store_manager_review` (role=store_manager, scope=same_store)
-   - → `admin_review` (role=admin, scope=global)
-   - → `owner_approve` (role=owner, scope=global)
-   - → `__end__` → terminal hook: write `asset_events('scrapped')`, set `assets.status='retired'`
+3. **`asset_scrap` v1**
+   - `store_manager_review`
+   - `admin_review`
+   - `owner_approve`
+   - terminal hook writes `asset_events('scrapped')`, sets `assets.status='retired'`
 
 ## REST surface (under `/api/v1`)
 
 ```
-GET    /asset-categories                          # tree (scope-accepting but global tree)
+GET    /asset-categories
 POST   /asset-categories
 PATCH  /asset-categories/:id
-POST   /asset-categories/:id/reparent             # body: { new_parent_id }
-POST   /asset-categories/:id/inactivate           # soft delete
+POST   /asset-categories/:id/reparent
+POST   /asset-categories/:id/inactivate
 
 POST   /assets
-GET    /assets                                    # scoped list
-GET    /assets/:id                                # detail + recent events (top 50)
-GET    /assets/by-code/:code                      # 扫码查询入口
-PATCH  /assets/:id                                # 基础信息修改（admin only）
+GET    /assets
+GET    /assets/:id
+GET    /assets/by-code/:code
+PATCH  /assets/:id
 
 POST   /asset-claims
 GET    /asset-claims
 GET    /asset-claims/:id
 POST   /asset-claims/:id/resubmit
-POST   /asset-claims/:id/return                   # 归还（无审批）
+POST   /asset-claims/:id/return
 
 POST   /asset-repairs
 GET    /asset-repairs
 GET    /asset-repairs/:id
 POST   /asset-repairs/:id/resubmit
-POST   /asset-repairs/:id/complete                # body: { actual_cost_cents, completion_note }
+POST   /asset-repairs/:id/complete
 
 POST   /asset-scraps
 GET    /asset-scraps
@@ -239,60 +232,78 @@ GET    /asset-scraps/:id
 POST   /asset-scraps/:id/resubmit
 ```
 
-Asset list/detail responses include the category `path` for display, the current holder's `user_name`, and the current store's `name` (joined denormalized on response, not stored).
+Asset list/detail responses include category `path`, current holder `user_name`, and current store `name` in the response payload.
 
 ## Asset detail response shape (frontend dependency)
 
 ```json
 {
-  "asset": { "id":"...", "code":"...", "name":"...", "status":"...", "category":{"id":"...","path":"/EL/SMALL","name":"小家电"}, "holder":{"user_id":"...","name":"..."}, "store":{"id":"...","name":"..."}, ... },
-  "events": [ { "id":"...","event_type":"assigned","from_status":"in_stock","to_status":"assigned","actor":{"user_id":"...","name":"..."},"biz_ref_type":"AssetClaim","biz_ref_id":"...","occurred_at":"..." }, ... ]
+  "asset": {
+    "id": "...",
+    "code": "...",
+    "name": "...",
+    "status": "...",
+    "category": {"id": "...", "path": "/IT/LAPTOP", "name": "笔记本"},
+    "holder": {"user_id": "...", "name": "..."},
+    "store": {"id": "...", "name": "..."}
+  },
+  "events": [
+    {
+      "id": "...",
+      "event_type": "assigned",
+      "from_status": "in_stock",
+      "to_status": "assigned",
+      "actor": {"user_id": "...", "name": "..."},
+      "biz_ref_type": "AssetClaim",
+      "biz_ref_id": "...",
+      "occurred_at": "..."
+    }
+  ]
 }
 ```
 
 ## Hard constraints
 
-1. **Scope at repository layer**: every read method (`GetByID`, `List`, `GetByCode`, event timeline) accepts `*auth.ActorScope` and filters there. No `store_id IN ?` in controllers.
-2. **Status invariant**: `assets.status` transitions only via the repository method `RecordEvent(ctx, asset, evt)` that updates `assets` row + inserts `asset_events` row in one transaction. Never UPDATE `assets.status` outside this method.
-3. **Workflow integration**: claim/repair/scrap submission calls `workflow.Engine.Start(...)` with `BizRef{Type:"AssetClaim"...}` etc. Terminal node handlers live in the asset service, not in the workflow engine.
-4. **Audit**: every status transition writes to existing `audit_logs` with an asset-specific action constant (e.g. `asset_claim.approved`, `asset_repair.completed`).
-5. **AutoMigrate**: add 6 new entities to the existing `InitSchema` model slice; the `assets` table needs a constraint or check that `holder_user_id IS NOT NULL WHEN status='assigned'` enforced in the service layer (don't add a CHECK constraint that SQLite-Postgres dialect differences would break).
-6. **No barcode generation**: `assets.code` is user-provided; service validates uniqueness only.
+1. Every new repository read method (`GetByID`, `List`, `GetByCode`, timeline/event queries) must accept `*auth.ActorScope` and apply scope below the handler layer. Do not leave scope enforcement to controllers.
+2. `assets.status` transitions only through one transactional path that updates `assets` and inserts `asset_events` together.
+3. Workflow terminal hooks live in the asset services, not in the workflow engine internals.
+4. Audit every status transition into the existing `audit_logs` with asset-specific action constants.
+5. Add the 6 entities to `sqlite.InitSchema`; do not invent a new migration runner.
+6. `assets.code` is user-provided and only needs uniqueness in this brief. It is not coupled to Brief 04, which covers product SKU coding only. Any asset barcode auto-generation is future work.
+7. This brief is the temporary source of truth for the asset lifecycle invariants above. Do not cite a non-existent `docs/asset-management.md` as if it already existed.
+8. Do not create or depend on a new shared tree appendix; 02 and 04 must remain independently dispatchable.
 
 ## Don't touch
 
 - Existing PSI usecases (`purchase_inbound` etc.)
 - Workflow engine internals
+- Frontend code
 - `lzc-manifest.yml`
-- Frontend
-- `ui/` (any path)
 
 ## Acceptance checklist
 
 1. ✅ `go test ./...` passes from a fresh checkout.
-2. ✅ Fresh boot calls `InitSchema` and creates all 6 new tables on SQLite; no schema warnings.
-3. ✅ Same DDL applies cleanly on Postgres 14 (manual verification — submit psql output in `Verification Notes`).
-4. ✅ `wire.go` seeds 3 workflow_definitions rows for `asset_claim` / `asset_repair` / `asset_scrap`; running boot twice doesn't duplicate.
-5. ✅ `POST /asset-claims` as `store_clerk` creates the claim and starts the workflow, generating a `store_manager_review` pending task.
-6. ✅ Approving the final node of `asset_claim` updates `assets.holder_user_id` + `assets.status='assigned'` + inserts one `asset_events('assigned')` row, all in one transaction (verify by injecting a transient DB error and checking nothing committed).
-7. ✅ `POST /asset-repairs` with `estimated_cost_cents=200000` routes to `admin_review` (verify in unit test).
-8. ✅ `POST /asset-repairs/:id/complete` restores the prior status correctly (test for both `in_stock` and `assigned` prior states).
-9. ✅ `POST /asset-scraps` final approval sets `status='retired'`. Subsequent `POST /asset-claims` on that asset returns domain error `asset_retired`.
-10. ✅ A `store_clerk` of store B cannot see assets whose `store_id = store_A.id` (scope test).
-11. ✅ Reparent: moving a category subtree updates `path` and `depth` for every descendant; cycle attempt (move parent under its child) returns 4xx with `category_cycle`.
-12. ✅ Category inactivate: rejecting inactivation of a category with active products returns `asset_category_in_use`.
-13. ✅ Unit tests cover: happy path / rejection / scope isolation for each of claim/repair/scrap; transactional atomicity of `RecordEvent`; conditional routing on repair cost.
+2. ✅ Fresh boot creates all 6 new tables through `InitSchema`; running boot twice does not duplicate workflow seed rows.
+3. ✅ Same DDL applies cleanly on Postgres 14 (manual verification in `Verification Notes`).
+4. ✅ `POST /asset-claims` as `store_clerk` starts workflow and generates a `store_manager_review` pending task.
+5. ✅ Final approval of `asset_claim` updates `holder_user_id`, flips `status='assigned'`, and inserts one `asset_events('assigned')` row in one transaction.
+6. ✅ `POST /asset-repairs` with `estimated_cost_cents=200000` routes to `admin_review`.
+7. ✅ `POST /asset-repairs/:id/complete` restores the prior status correctly for both `in_stock` and `assigned` cases.
+8. ✅ Final approval of `asset_scrap` sets `status='retired'`; a later claim attempt returns `asset_retired`.
+9. ✅ A `store_clerk` of store B cannot see assets whose `store_id` belongs to store A.
+10. ✅ Reparent updates `path` + `depth` for the full subtree and rejects cycles.
+11. ✅ Inactivation rejects categories with active descendants or active assets and returns `asset_category_in_use`.
+12. ✅ Tests cover happy path / rejection / scope isolation for claim, repair, scrap, and the transactional `asset_events` path.
 
 ## Deliverable format
 
-`unified diff patch`. End with `Verification Notes` (Postgres apply output, manual scenario walks) + `Open Questions`.
+`unified diff patch`. End with `Verification Notes` + `Open Questions`.
 
 ## Reference docs
 
-- `tasks/delegations/00b-shared-tree-convention.md` (category shape)
-- `docs/supply-chain-extension.md` (workflow + scope rules)
-- `backend/internal/domain/entities/order_request.go` + `backend/internal/usecase/orderrequest/service.go` (precedent — copy structure)
-- `backend/internal/infrastructure/persistence/sqlite/repository/order_request_repository.go` (scoped repo pattern)
-- `backend/internal/infrastructure/persistence/sqlite/schema.go::InitSchema` (where to add models)
-- `backend/internal/usecase/workflow/service.go` (engine usage)
-- `backend/wire.go` (where to wire repos + seed workflows)
+- `docs/supply-chain-extension.md`
+- `backend/internal/usecase/orderrequest/service.go`
+- `backend/internal/infrastructure/persistence/sqlite/repository/order_request_repository.go`
+- `backend/internal/infrastructure/persistence/sqlite/schema.go`
+- `backend/internal/usecase/workflow/service.go`
+- `backend/wire.go`
diff --git a/tasks/delegations/03-frontend-fixed-asset.md b/tasks/delegations/03-frontend-fixed-asset.md
index bcfd3aa..f748ad0 100644
--- a/tasks/delegations/03-frontend-fixed-asset.md
+++ b/tasks/delegations/03-frontend-fixed-asset.md
@@ -1,47 +1,62 @@
-# Brief 03 — Frontend: Fixed-asset pages (v2)
+# Brief 03 — Frontend: Fixed-asset pages (v3)
 
 **Assignee:** Gemini
 **Type:** Frontend implementation
 **Estimated scope:** ~5 route modules under `ui/src/features/assets/`
 **Prereqs:** Brief 02 merged
 
-## What changed vs v1
+## What changed vs the earlier rewrite
 
-Codex's review found:
-- ❌ Cited `create_asset_claim` / `manage_assets` capabilities that don't exist in `ui/src/lib/rbac/permissions.ts` or backend `AdminConsolePermissionProfile`
-- ❌ Photo upload was in scope, but Brief 02 has no asset_photo persistence contract
-- ❌ Routes weren't required to be registered in `ui/src/app/router.tsx`
+This brief still keeps the v2 corrections:
+- no invented asset-specific permission keys
+- no asset photo upload until the backend has a persistence contract
+- explicit route registration in `ui/src/app/router.tsx`
 
-This v2 gates by **role** + **holder identity**, drops photo upload to a follow-up, requires explicit route registration.
+Newly re-verified against the repo:
+- the frontend role mirrors are still legacy-only in `ui/src/types/api.ts`, `ui/src/shell/topbar/user-menu.tsx`, and `ui/src/shell/sidebar/nav-items.ts`
+- update those mirrors as part of this brief before wiring role-based asset gating
+- keep asset-specific shared components local to this feature; do **not** depend on Brief 01 components
 
 ## Background
 
-Brief 02 ships the backend fixed-asset module. This brief is the React 19 UI.
+Brief 02 ships the backend fixed-asset module. This brief delivers the React 19 UI.
 
-## Goal (1-sentence)
+## Goal (1 sentence)
 
-A user can browse the asset registry filtered to their scope, view an asset's full timeline, submit claim/repair/scrap requests with approval previews, and look up an asset by barcode.
+A user can browse the asset registry under their scope, view an asset timeline, submit claim/repair/scrap requests with approval previews, and look up an asset by barcode.
 
 ## In-scope pages (under `ui/src/features/assets/`)
 
-1. **`registry/`** — list + category-tree filter on left + table on right (columns: code / name / category path / status / holder / store)
-2. **`registry/[id]/`** — detail: basic info + status badge + event timeline + action buttons (gated)
-3. **`registry/new/`** — admin-only registration form (basic info + spec_json JSON editor; **no photo upload in this brief**)
+1. **`registry/`** — list + category-tree filter + table (code / name / category path / status / holder / store)
+2. **`registry/[id]/`** — detail: basic info + status badge + event timeline + action buttons
+3. **`registry/new/`** — admin-only registration form (`spec_json` editor; **no photo upload in this brief**)
 4. **`claims/`** + **`claims/[id]/`** — list + draft editor + detail
-5. **`repairs/`** + **`repairs/[id]/`** — list + draft editor + detail with "完成维修" form (vendor + actual_cost)
+5. **`repairs/`** + **`repairs/[id]/`** — list + draft editor + detail + 完成维修 form
 6. **`scraps/`** + **`scraps/[id]/`** — list + draft editor + detail
-7. **`categories/`** — admin-only category tree CRUD (inline add/edit/inactivate; drag-to-reparent skipped, "移动" button opens a parent picker dialog instead)
+7. **`categories/`** — admin-only category tree CRUD (add/edit/inactivate + parent-picker reparent dialog)
 
 ## Shared components
 
-- **`<AssetStatusBadge status="..." />`** — color-coded badge
-- **`<AssetEventTimeline events={...} />`** — vertical timeline
-- **`<CategoryTreePicker />`** — generic tree selector consuming `/asset-categories`; reused in registry filter, asset form, reparent dialog
-- **`<BarcodeLookupInput onLookup={code => ...} />`** — text input + "扫码" button placeholder (Brief 05 wires the actual scanner when shipped)
+- **`<AssetStatusBadge status="..." />`**
+- **`<AssetEventTimeline events={...} />`**
+- **`<CategoryTreePicker />`** consuming `/asset-categories`
+- **`<BarcodeLookupInput />`** with a scan trigger slot (Brief 05 wires the actual scanner)
+- **`ui/src/features/assets/gating.ts`** centralizing role + ownership rules
 
 ## API client
 
-Under `ui/src/lib/api/resources/assets.ts`, mirror `auth.ts` style (envelope + AxiosRequestConfig + typed wrappers around Brief 02's REST surface).
+Add `ui/src/lib/api/resources/assets.ts`, mirroring `auth.ts` style (`envelope` + `AxiosRequestConfig` + typed wrappers around Brief 02's REST surface).
+
+## Role mirror prerequisite (in scope)
+
+Before asset routing/gating compiles cleanly, extend the client-side role mirrors to include:
+- `store_clerk`
+- `store_manager`
+- `product_lead`
+- `operations_lead`
+- `supply_chain_lead`
+
+Make those updates in the frontend role/type/nav helpers that still assume `buyer` / `seller` / `warehouse_clerk` only.
 
 ## UX rules
 
@@ -65,41 +80,40 @@ Under `ui/src/lib/api/resources/assets.ts`, mirror `auth.ts` style (envelope + A
 | 编辑基础信息 | `user.role IN ('admin','owner')` |
 | 类目 CRUD | `user.role IN ('admin','owner')` |
 
-If/when backend adds dedicated asset capabilities later, swap these checks for `PERMISSION_KEYS` lookups in one place — don't sprinkle role checks across components, centralize in `ui/src/features/assets/gating.ts`.
+If backend later adds dedicated asset capabilities, swap these checks in **one** place (`gating.ts`) instead of scattering permission logic across components.
 
 ### Other UX
 
-1. Submit confirmation preview before any `POST` mutation
-2. Form drafts persisted to localStorage; reload prompts recovery
-3. Retired asset detail shows all action buttons as disabled with tooltip "已报废，无法操作"
-4. Category tree filter supports subtree filtering (clicking a parent shows all descendants — driven by `path` LIKE on the server, or client-side filter on the loaded tree)
+1. Submit confirmation preview before every mutation.
+2. Drafts persist to `localStorage`; reload prompts recovery.
+3. Retired assets show disabled action buttons with tooltip `已报废，无法操作`.
+4. Category subtree filtering can be server-driven (`path LIKE`) or client-driven on the loaded tree; pick one and document it.
 
 ## Out of scope
 
-- Photo upload (deferred — requires Brief 02 to add `asset_photos` persistence first; track as a follow-up brief)
-- Barcode scanner actual implementation (Brief 05 — this brief just renders the trigger slot)
-- Asset depreciation / financial accounting
-- BI dashboards for asset utilization
+- Photo upload
+- Barcode scanner implementation itself (`05`)
+- Asset depreciation / accounting
+- BI dashboards
 
 ## Don't touch
 
 - `ui/src-vue/**`
-- Other M2 features
 - Backend Go code
 
 ## Acceptance checklist
 
-1. ✅ Admin can build a 3-level category tree via the UI, then register an asset under a leaf
-2. ✅ Registry list shows the asset; filter by category subtree works (clicking a parent shows descendants)
-3. ✅ `store_clerk` submits a claim → `store_manager` of the same store approves → `admin` approves → asset detail shows `holder=clerk`, `status=assigned`, timeline has 3 new event rows in correct order
-4. ✅ Submitting a repair with `estimated_cost_cents > 100000` routes through `admin_review` (verified by which inbox the pending task lands in)
-5. ✅ "完成维修" form posts `actual_cost_cents`, asset returns to its prior status (`in_stock` or `assigned`) — verify both prior states
-6. ✅ Scrap workflow 3-step approval ends with `status='retired'`; subsequent claim attempt UI button is disabled
-7. ✅ `<BarcodeLookupInput>` calls `/api/v1/assets/by-code/:code` and navigates to the detail page on hit; shows toast on miss
-8. ✅ Pages render correctly under each of the 6 roles; gating verified manually + 1 Playwright spec
-9. ✅ All routes registered in `ui/src/app/router.tsx` and visible in the sidebar nav per role
-10. ✅ `cd ui && npm run typecheck && npm run build` pass
-11. ✅ ≥2 Playwright specs: (a) claim happy path across 3 sessions, (b) admin can register + edit + scrap
+1. ✅ The frontend role union / role labels / nav helpers are updated so supply-chain roles render correctly.
+2. ✅ Admin can build a 3-level asset category tree and register an asset under a leaf.
+3. ✅ Registry filtering by category subtree works.
+4. ✅ `store_clerk` submits a claim -> same-store `store_manager` approves -> `admin` approves -> asset detail shows `holder=clerk`, `status=assigned`, and a correct event timeline.
+5. ✅ A repair with `estimated_cost_cents > 100000` routes to `admin_review`.
+6. ✅ Completing a repair restores the prior asset status for both `in_stock` and `assigned` cases.
+7. ✅ Scrap workflow ends with `status='retired'`; subsequent claim UI is disabled.
+8. ✅ `<BarcodeLookupInput>` calls `/api/v1/assets/by-code/:code`, navigates on hit, and shows toast on miss.
+9. ✅ Routes are registered in `ui/src/app/router.tsx` and reachable from sidebar/nav.
+10. ✅ `cd ui && npm run typecheck && npm run build` pass.
+11. ✅ At least 2 Playwright specs cover admin register/scrap and multi-user claim flow.
 
 ## Deliverable format
 
@@ -107,9 +121,8 @@ If/when backend adds dedicated asset capabilities later, swap these checks for `
 
 ## Reference docs
 
-- `tasks/delegations/02-backend-fixed-asset.md` (API surface + response shapes)
-- `ui/src/features/master-data/products/` (precedent — copy CRUD + tree patterns)
-- `ui/src/lib/rbac/permissions.ts` (canonical PERMISSION_KEYS)
-- `ui/src/lib/api/resources/auth.ts` (mirror API client style)
-- `ui/src/app/router.tsx` (register new routes here)
+- `tasks/delegations/02-backend-fixed-asset.md`
+- `ui/src/features/master-data/products/`
+- `ui/src/lib/api/resources/auth.ts`
+- `ui/src/app/router.tsx`
 - `docs/rewrite-frontend/03-architecture.md` / `06-state-management.md`
diff --git a/tasks/delegations/04-backend-category-coding.md b/tasks/delegations/04-backend-category-coding.md
index c3cb1da..664e3a2 100644
--- a/tasks/delegations/04-backend-category-coding.md
+++ b/tasks/delegations/04-backend-category-coding.md
@@ -1,20 +1,32 @@
-# Brief 04 — Backend: Product category tree + SKU coding rule
+# Brief 04 — Backend: Product category tree + SKU coding rule (v2)
 
 **Assignee:** Codex
 **Type:** Backend refactor + new module
-**Estimated scope:** 1 new table + 1 migration of `products.category_name` + 1 coding-rule service
-**Prereqs:** None (but ideally lands after brief 02 if brief 02 introduces shared category patterns; if 02 hasn't merged yet, this brief defines the canonical pattern and 02 follows it)
+**Estimated scope:** 1 new category table + product backfill + SKU coding service
+**Prereqs:** None
 
-## Background
+## Why this rewrite exists
 
-Current `products` table has a single string column `category_name` (`backend/internal/domain/entities/product.go:11`). The user wants:
+The old text over-promised in three places:
+- it referenced a nonexistent `product_service.Create`
+- it invented a `migrations/0001_*.go` pattern that this repo does not use
+- it only protected `POST /products`, while the real repo also writes products through import flows and `shared.GetOrCreateProduct(...)`
 
-1. **Multi-level category tree** (e.g. `电器/小家电/电饭煲`) for filtering / reporting
-2. **SKU coding rule**: auto-generate `sku_code` from category + sequence (e.g. `EL-SMALL-RC-0001`)
+This brief is self-contained. Do **not** depend on a shared category-tree appendix.
 
-## Goal (1-sentence)
+## Verified current write surfaces
 
-Products are categorized via a multi-level tree (Adjacency list + materialized `path` like `org_nodes`), and creating a product without an explicit `sku_code` auto-generates one according to the configured coding rule for that category branch.
+Products are currently written through:
+- `CreateProduct` / `UpdateProduct` in `backend/internal/interfaces/rest/controllers/master_data.go`
+- `ImportProducts` in `backend/internal/interfaces/rest/controllers/master_data_import.go`
+- `shared.GetOrCreateProduct(...)` in `backend/internal/usecase/shared/documents.go`
+- chat/document usecases that call `shared.GetOrCreateProduct(...)`
+
+Schema/bootstrap currently flows through `sqlite.InitSchema` plus idempotent helpers in `backend/wire.go`.
+
+## Goal (1 sentence)
+
+Products are categorized via a multi-level tree, and creating a product without an explicit `sku_code` auto-generates one from the category branch according to a stable coding rule without breaking legacy `category_name` paths.
 
 ## In-scope changes
 
@@ -22,100 +34,111 @@ Products are categorized via a multi-level tree (Adjacency list + materialized `
 
 ```sql
 CREATE TABLE product_categories (
-    id           VARCHAR(64) PRIMARY KEY,
-    parent_id    VARCHAR(64) REFERENCES product_categories(id),
-    code         VARCHAR(64) NOT NULL,           -- 段编码：EL / SMALL / RC
-    name         VARCHAR(128) NOT NULL,
-    path         VARCHAR(512) NOT NULL,          -- /electronics/small/rice-cooker
-    depth        INT NOT NULL,
-    coding_prefix VARCHAR(32),                   -- 该节点贡献给 SKU 的前缀段（可空时回退到 code）
-    sku_sequence INT NOT NULL DEFAULT 0,         -- 该叶节点已分配序号（用于自增）
-    sku_padding  INT NOT NULL DEFAULT 4,         -- 序号补零位数
-    sku_separator VARCHAR(4) NOT NULL DEFAULT '-',
-    status       VARCHAR(32) NOT NULL DEFAULT 'active',
-    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
-    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
+    id             VARCHAR(64) PRIMARY KEY,
+    parent_id      VARCHAR(64) REFERENCES product_categories(id),
+    code           VARCHAR(64) NOT NULL,
+    name           VARCHAR(128) NOT NULL,
+    path           VARCHAR(512) NOT NULL,
+    depth          INT NOT NULL,
+    coding_prefix  VARCHAR(32),
+    sku_sequence   INT NOT NULL DEFAULT 0,
+    sku_padding    INT NOT NULL DEFAULT 4,
+    sku_separator  VARCHAR(4) NOT NULL DEFAULT '-',
+    status         VARCHAR(32) NOT NULL DEFAULT 'active',
+    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
+    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
     UNIQUE (parent_id, code)
 );
 CREATE INDEX idx_product_cat_parent ON product_categories(parent_id);
 CREATE INDEX idx_product_cat_path   ON product_categories(path varchar_pattern_ops);
 ```
 
+`path` is category-local. This brief may choose its own code/path semantics; do not assume Brief 02 asset categories are identical.
+
 ### Products table change
 
-Add new column `category_id VARCHAR(64) REFERENCES product_categories(id)`. **Keep** `category_name` for backward compatibility during migration; mark it as derived (denormalized from `product_categories.name` at write time).
+Add `category_id VARCHAR(64) REFERENCES product_categories(id)` and keep `category_name` for backward compatibility during the migration window.
 
-Migration logic on app boot (run once):
-1. For each distinct `products.category_name` value, create a root-level `product_categories` row with `code = slugify(name)` and `coding_prefix = uppercase first 2 letters`.
-2. Update `products.category_id` to point at the new row.
+Backfill pattern:
+1. Add the new schema through the existing `sqlite.InitSchema` model set.
+2. Run an idempotent helper from `backend/wire.go` after `InitSchema`.
+3. For each distinct legacy `products.category_name`, create or reuse a root-level `product_categories` row and backfill `products.category_id`.
 
-The migration is **one-shot** (idempotent: skip rows whose `category_id` is already set). Implement it in a dedicated `migrations/0001_product_categories.go`-style file invoked from `wire.go` boot.
+Do **not** introduce a `migrations/` package unless that is spun out as a separate brief.
 
-### SKU coding rule
+### SKU coding service
 
 ```go
-// internal/domain/sku/coder.go
 package sku
 
 type Coder interface {
-    // Returns a unique sku code for a product in the given category.
-    // Concatenates coding_prefix from root → leaf with separator, then appends zero-padded sequence.
-    // Transactionally bumps product_categories.sku_sequence on the leaf.
     NextCode(ctx context.Context, categoryID string) (string, error)
 }
 ```
 
-Hook this into `product_service.Create`: if the request omits `sku_code`, call `Coder.NextCode(category_id)`. If the request provides `sku_code`, validate uniqueness and pass through.
+The generated SKU concatenates category prefixes from root -> leaf and a zero-padded sequence, transactionally bumping `product_categories.sku_sequence` on the leaf.
+
+### Hook points (use the real repo, not imaginary services)
+
+Hook category + SKU behavior into the current write surfaces:
+- `CreateProduct` / `UpdateProduct`
+- repository create/update paths where validation belongs
+- `ImportProducts`
+- `shared.GetOrCreateProduct(...)` for chat/document-driven product creation
+
+Do not reference a nonexistent `product_service.Create`.
 
 ### REST surface
 
 ```
-GET    /api/v1/product-categories                # tree
+GET    /api/v1/product-categories
 POST   /api/v1/product-categories
 PATCH  /api/v1/product-categories/:id
-DELETE /api/v1/product-categories/:id           # soft-delete (status=inactive); only if no products reference it
-POST   /api/v1/product-categories/:id/peek-next  # preview next auto SKU (no commit)
+DELETE /api/v1/product-categories/:id
+POST   /api/v1/product-categories/:id/peek-next
 ```
 
-Existing `POST /api/v1/products` accepts an optional `category_id` (new) in addition to legacy `category_name`. If both are provided, `category_id` wins and `category_name` is overwritten from the category record. If only `category_name` is provided, fall back to legacy behavior (no auto SKU). If only `category_id` is provided, derive `category_name` server-side.
+Existing `POST /api/v1/products` accepts optional `category_id` alongside legacy `category_name`.
+- If both are present, `category_id` wins and `category_name` is derived from the category row.
+- If only `category_name` is present, keep legacy behavior and do not auto-break chat/import paths.
+- If `category_id` is present and `sku_code` is omitted, generate `sku_code`.
 
 ## Hard constraints
 
-1. **Postgres-ready DDL**: `TIMESTAMPTZ`, named FKs, indexed `path`.
-2. **Migration safety**: must be idempotent and run inside a transaction. If it fails midway, rollback cleanly.
-3. **Sequence allocation race**: bumping `sku_sequence` and inserting the product must share one DB transaction with row-level lock (`SELECT ... FOR UPDATE` on Postgres; use GORM transaction + advisory technique on SQLite where row-lock isn't real).
-4. **Scope**: category tree is global (no `org_node_id`); listing categories does not require scope filtering. Product list still scoped via existing scope wiring.
-5. **Backward compatibility**: do not break existing chat-录单 usecase. It currently creates products with just `category_name`; that path must keep working (logs a deprecation warning but does not error).
-6. **Test coverage**: unit tests for `Coder.NextCode` (sequence increments correctly, concurrency safe), migration idempotency, and the product-create path with/without `category_id`.
+1. Use the current backend layout: `sqlite.InitSchema` + `backend/wire.go`. Do not assume a `migrations/0001_*.go` convention that is not already present.
+2. Hook SKU/category behavior into the current write surfaces: `CreateProduct` / `UpdateProduct`, repository create/update, and `shared.GetOrCreateProduct(...)` for chat-driven product creation. Do not reference a nonexistent `product_service.Create`.
+3. Backward compatibility must explicitly cover `CreateProduct`, `UpdateProduct`, product import/template flows, list/search behavior, and `shared.GetOrCreateProduct(...)` in conversation + document usecases. `category_name` must remain functional across that whole surface during the migration window.
+4. Sequence allocation and product insert must be concurrency-safe inside one transaction.
+5. Category tree is global; do not add `org_node_id` to it.
+6. Do not silently add a shared convention dependency with Brief 02.
 
 ## Don't touch
 
-- `org_nodes` table (different concern; categories live in their own table)
-- `audit_log` schema
-- Frontend
+- Frontend code
+- `org_nodes`
 - Existing supply-chain entities
 
 ## Acceptance checklist
 
-1. ✅ `AutoMigrate` creates `product_categories` on first boot; existing data migration populates `category_id` for every product row.
-2. ✅ Boot is idempotent — running twice produces no duplicates and no errors.
-3. ✅ `POST /product-categories` with parent_id creates a child; `path` and `depth` are computed correctly.
-4. ✅ `POST /products` with `category_id` and **no** `sku_code` returns a product whose `sku_code` matches the configured pattern (e.g. `EL-SMALL-RC-0001`).
-5. ✅ Two concurrent product creations in the same category get sequential SKUs (no collision; verify with a concurrency test).
-6. ✅ `POST /product-categories/:id/peek-next` returns what the next SKU would be without consuming a sequence number.
-7. ✅ DELETE on a category that has products returns 409 with `category_in_use` domain error.
-8. ✅ Existing chat-录单 path that uses only `category_name` still creates products and shows up in the legacy category filter.
-9. ✅ Unit tests + integration tests pass; `go test ./...` green.
-10. ✅ DDL verified against Postgres 14 (manual `CREATE TABLE` apply).
+1. ✅ `AutoMigrate` creates `product_categories`, and the idempotent boot helper backfills `category_id` for legacy rows.
+2. ✅ Boot can run twice without duplicate categories or failed backfills.
+3. ✅ Creating nested categories computes `path` + `depth` correctly.
+4. ✅ `POST /products` with `category_id` and no `sku_code` returns a generated SKU in the configured pattern.
+5. ✅ Two concurrent product creations in the same category receive sequential non-colliding SKUs.
+6. ✅ `POST /product-categories/:id/peek-next` previews without consuming sequence.
+7. ✅ Deleting/inactivating a category in use returns a domain conflict.
+8. ✅ `CreateProduct`, `UpdateProduct`, `ImportProducts`, and `shared.GetOrCreateProduct(...)` all keep legacy `category_name` behavior working during migration.
+9. ✅ Product list/search and import/template flows still behave correctly after the backfill.
+10. ✅ `go test ./...` passes, including concurrency and migration-idempotency coverage.
 
 ## Deliverable format
 
-`unified diff patch`. End with an "Open Questions" section. Specifically call out: any ambiguity around how legacy `category_name` should behave after migration.
+`unified diff patch`. End with `Open Questions`, especially around how long legacy `category_name` should remain writable.
 
 ## Reference docs
 
-- `docs/supply-chain-extension.md` §2.1 (Adjacency + path pattern reference for `org_nodes`)
-- `docs/domain.md` (existing product entity)
-- `backend/internal/domain/entities/product.go` (current shape)
-- `backend/internal/domain/entities/org_node.go` (tree pattern to mirror)
-- `backend/internal/usecase/conversation/` (chat-录单 path that must keep working)
+- `backend/internal/interfaces/rest/controllers/master_data.go`
+- `backend/internal/interfaces/rest/controllers/master_data_import.go`
+- `backend/internal/usecase/shared/documents.go`
+- `backend/internal/infrastructure/persistence/sqlite/schema.go`
+- `backend/wire.go`
diff --git a/tasks/delegations/05-frontend-scanner-camera.md b/tasks/delegations/05-frontend-scanner-camera.md
index e99d3c8..626a982 100644
--- a/tasks/delegations/05-frontend-scanner-camera.md
+++ b/tasks/delegations/05-frontend-scanner-camera.md
@@ -1,133 +1,80 @@
-# Brief 05 — Frontend: Barcode scanner + photo upload widgets
+# Brief 05 — Frontend: Barcode scanner + photo upload widgets (v2)
 
 **Assignee:** Gemini
 **Type:** Frontend feature (cross-cutting shared widgets)
-**Estimated scope:** 2 reusable React 19 components + 1 dialog wrapper + Playwright smoke test
-**Prereqs:** None (uses standard browser APIs + existing lzc inject)
+**Estimated scope:** 2 reusable React 19 components + 1 upload hook + smoke tests
+**Prereqs:** None
 
 ## Background
 
-`cloudpsi` runs inside the LazyCat browser environment, which already injects a custom file picker (see `lzc-manifest.yml` `injects` section — it hooks `<input type="file">` and `showOpenFilePicker()`). Per `docs/supply-chain-extension.md` §8.2, the frontend MUST use standard browser APIs and MUST NOT write LazyCat-specific code — the inject handles "本地 / 网盘" branching transparently.
+`cloudpsi` runs inside the LazyCat browser environment, but the frontend must still use standard browser APIs only. The inject configured in `lzc-manifest.yml` will intercept `<input type="file">` / `showOpenFilePicker()`; this brief must not add any LazyCat-specific branch.
 
-This brief delivers two reusable widgets:
+This brief delivers:
+1. a reusable barcode scanner button with native `BarcodeDetector` first and JS fallback second
+2. a reusable photo uploader based on standard file inputs + preview URLs
 
-1. **Barcode scanner**: uses the modern `BarcodeDetector` API where available, falls back to a webcam preview + a JS library only when the native API is missing.
-2. **Photo upload**: a standard `<input type="file" accept="image/*" capture="environment">` button + preview + multi-file support. The lzc inject handles the storage destination — this brief does not.
+## Goal (1 sentence)
 
-## Goal (1-sentence)
-
-Drop `<BarcodeScanButton onScan={code => ...} />` next to any text input to scan a 1D/2D code, and drop `<PhotoUploader value={files} onChange={setFiles} maxFiles={5} />` into any form to attach photos — both work in normal Chrome and inside the lzc browser without code changes.
+Any form can drop in `<BarcodeScanButton />` and `<PhotoUploader />` without special-case platform code, and the heavier scan fallback stays behind a dynamic import.
 
 ## In-scope components (under `ui/src/components/shared/`)
 
 ### 1. `<BarcodeScanButton />`
-
-```tsx
-type BarcodeScanButtonProps = {
-  formats?: BarcodeFormat[]   // default: ['code_128', 'ean_13', 'qr_code']
-  onScan: (code: string, format: BarcodeFormat) => void
-  onCancel?: () => void
-  triggerLabel?: ReactNode   // default: "扫码"
-  triggerVariant?: 'button' | 'icon'
-}
-```
-
-Implementation:
-- Renders a button/icon trigger that opens a modal dialog
-- Dialog requests `navigator.mediaDevices.getUserMedia({ video: { facingMode: 'environment' } })`
-- If `'BarcodeDetector' in window`: feed the video stream to a `BarcodeDetector` polling at 250 ms; on first hit, stop the stream and call `onScan`
-- If `BarcodeDetector` is missing: dynamically `import('@zxing/browser')` (only loaded on this path), use `BrowserMultiFormatReader` against the same video element
-- Show a viewfinder overlay (a centered rectangle frame) and a "取消" button
-- Handle permission denial gracefully (show "请允许摄像头权限" with a "再试一次" button)
-- Beep on successful scan (use `Web Audio API`, 100 ms beep — provide a global mute via localStorage `scanner.beep.muted`)
-
-Edge cases:
-- Webcam not available (desktop without camera): show a fallback text input "手动输入条码" and submit on Enter
-- Lighting too dim: not in scope, just let user retry
-- Multiple cameras: use `facingMode: 'environment'` — if not supported, pick the first available `videoinput`
+- opens a modal dialog
+- requests `getUserMedia({ video: { facingMode: 'environment' } })`
+- uses native `BarcodeDetector` when available
+- lazily imports `@zxing/browser` only when `BarcodeDetector` is unavailable
+- provides cancel / retry / permission-denied / manual-input fallbacks
+- emits a short Web Audio beep on success (with local mute flag)
 
 ### 2. `<PhotoUploader />`
+- hidden `<input type="file" multiple accept="image/*">`
+- validates count + file size
+- generates previews with `URL.createObjectURL`
+- supports delete + promote-to-first
+- revokes object URLs on unmount / removal
 
-```tsx
-type PhotoUploaderProps = {
-  value: PhotoFile[]
-  onChange: (next: PhotoFile[]) => void
-  maxFiles?: number           // default: 5
-  maxFileBytes?: number       // default: 5 * 1024 * 1024
-  accept?: string             // default: 'image/*'
-  capture?: 'environment' | 'user' | undefined  // default: 'environment' on touch devices, undefined elsewhere
-}
-type PhotoFile = { id: string; file: File; previewUrl: string; uploadStatus?: 'pending' | 'uploading' | 'uploaded' | 'failed'; remoteUrl?: string }
-```
-
-Implementation:
-- Renders a "添加照片" button that triggers a hidden `<input type="file" multiple accept="image/*" capture="...">`
-- On selection: validate count + size, generate previews via `URL.createObjectURL`, append to `value`
-- Display thumbnails with: ✕ delete, ↑ promote to first, status pill
-- Provide a `useUploadPhotos(endpoint)` hook that POSTs files via `multipart/form-data` to a configurable endpoint and rewrites `uploadStatus` + `remoteUrl` per file
-- Revoke object URLs on unmount
-
-### 3. Helper hook `<usePhotoBatchUpload>`
-
-```ts
-function usePhotoBatchUpload(endpoint: string): {
-  upload: (files: PhotoFile[]) => Promise<PhotoFile[]>
-  isUploading: boolean
-}
-```
-
-Used by form parents to actually POST the files when the user submits the form.
-
-## Out of scope
-
-- The actual upload endpoint on the backend (every consuming form decides where to POST — this brief only provides the client widget)
-- Image OCR / text extraction
-- Cropping / annotation tools
-- PDF preview (separate widget later if needed)
-- Drag-to-reorder thumbnails (just promote-to-first is enough)
-
-## Don't touch
-
-- `lzc-manifest.yml` (inject is already configured)
-- Backend code
-- `ui/src-vue/**`
+### 3. `usePhotoBatchUpload(endpoint)`
+- posts selected files via `multipart/form-data`
+- returns per-file upload status and final remote URLs
 
 ## Hard constraints
 
-1. **No LazyCat-specific code paths**. Use only browser standard APIs. The inject takes care of routing the file picker to 本地/网盘.
-2. **Lazy-load heavy deps**: `@zxing/browser` is only imported when `BarcodeDetector` is missing. The default bundle must not grow by more than ~5 KB gzipped just because the components are exported.
-3. **A11y**: scan button is keyboard accessible (`Enter` opens dialog, `Esc` closes); uploader supports drag-and-drop with proper `aria-*` labels.
-4. **Type safety**: full TypeScript types; no `any`. Reuse types where possible (`PhotoFile` lives in `ui/src/components/shared/photo-uploader/types.ts`).
-5. **Mobile**: works on iOS Safari (must request `playsInline` on the video element).
-6. **Tree-shakable**: each widget is exported from its own subdir so consumers `import` only what they use.
+1. No LazyCat-specific runtime branches.
+2. Keep `@zxing/browser` behind a dynamic import so the default bundle does not pay for it eagerly.
+3. Full TypeScript types; no `any`.
+4. Scan dialog remains keyboard-accessible (`Enter`, `Esc`) and iOS-friendly (`playsInline`).
+5. Each widget lives in its own export path so consumers can tree-shake what they do not use.
+6. If you add a demo route or harness, gate it explicitly with `import.meta.env.DEV`; do not assume a pre-existing `/dev/*` convention.
 
-## Integration points (informational only — those forms will land in their own briefs)
+## Out of scope
 
-- Brief 01: order-request item editor wants a `<BarcodeScanButton>` to look up product by barcode
-- Brief 03: asset registry/lookup wants `<BarcodeScanButton>` to find asset by code; asset registration form wants `<PhotoUploader>` for asset photos
-- Brief 06: damage report form may want `<PhotoUploader>` to attach damage photos
+- backend upload endpoints themselves
+- OCR / crop / annotation
+- PDF preview
+- drag-to-reorder thumbnails
 
 ## Acceptance checklist
 
-1. ✅ `<BarcodeScanButton>` opens a dialog, asks camera permission, and reports a scanned code in normal Chrome on a desktop with a webcam (manually verified — Codex/Gemini agent isn't expected to test this; submit screenshots in the PR comment).
-2. ✅ When `BarcodeDetector` is undefined (test by stubbing it out), the fallback path loads `@zxing/browser` lazily; a `chrome://inspect` network request confirms the bundle is only fetched on this path.
-3. ✅ Permission denial shows a recoverable error UI, not a thrown exception.
-4. ✅ `<PhotoUploader>` accepts up to N files, rejects oversize files with a clear error toast, generates previews, and supports delete + promote-to-first.
-5. ✅ `usePhotoBatchUpload` POSTs files to the configured endpoint with `multipart/form-data` and surfaces per-file upload status.
-6. ✅ A demo route at `/dev/widgets` (only enabled in dev) renders both widgets for manual smoke testing.
-7. ✅ Playwright spec covers: photo selection, preview render, delete; mocked barcode scan (since headless Chromium has no camera, stub `navigator.mediaDevices` and `BarcodeDetector` to verify the dialog state machine).
-8. ✅ `cd ui && npm run typecheck && npm run build` pass; bundle analyzer confirms `@zxing/browser` is in a separate chunk.
-9. ✅ No new ESLint warnings; no `any` types.
+1. ✅ Manual verification is summarized in `Verification Notes` / `Open Questions`, not a PR comment channel.
+2. ✅ `<BarcodeScanButton>` asks for camera permission and successfully reports a code in a normal browser environment.
+3. ✅ When `BarcodeDetector` is undefined, the fallback path lazily loads `@zxing/browser` and still completes the scan flow.
+4. ✅ Permission denial shows recoverable UI instead of throwing.
+5. ✅ `<PhotoUploader>` enforces count/size limits, renders previews, supports delete + promote-to-first.
+6. ✅ `usePhotoBatchUpload` posts multipart files and surfaces per-file status.
+7. ✅ If a dev-only harness is used, it is explicitly gated and registered; otherwise a local test page / harness is acceptable.
+8. ✅ Playwright covers the dialog state machine with mocked media APIs plus photo selection/delete preview behavior.
+9. ✅ `cd ui && npm run typecheck && npm run build` pass, and Vite build output confirms `@zxing/browser` remains behind a separate dynamic chunk.
+10. ✅ No new ESLint warnings; no leaked `MediaStream` tracks or unreclaimed object URLs.
 
 ## Deliverable format
 
-`unified diff patch`. List browser compatibility caveats in "Open Questions" if any (e.g., `BarcodeDetector` support matrix as of build date).
+`unified diff patch`. End with `Verification Notes` + `Open Questions`.
 
 ## Reference docs
 
-- LazyCat inject behavior: https://developer.lazycat.cloud/lazycat-file-picker-auto-intercept.html
-- `docs/supply-chain-extension.md` §8 (file inject constraints)
+- `docs/supply-chain-extension.md` §8
 - `docs/rewrite-frontend/08-ui-design-system.md`
 - `docs/rewrite-frontend/13-documents-inventory.md`
-- W3C `BarcodeDetector`: https://wicg.github.io/shape-detection-api/
-- `@zxing/browser`: https://github.com/zxing-js/browser
+- WICG `BarcodeDetector`
+- `@zxing/browser`
diff --git a/tasks/delegations/06-backend-freight-notification.md b/tasks/delegations/06-backend-freight-notification.md
index d875342..4ee53ce 100644
--- a/tasks/delegations/06-backend-freight-notification.md
+++ b/tasks/delegations/06-backend-freight-notification.md
@@ -1,22 +1,21 @@
-# Brief 06 — Backend: Freight ledger + User notification API
+# Brief 06 — Backend: Freight ledger + User notification API (v2)
 
 **Assignee:** Codex
 **Type:** Backend additive
-**Estimated scope:** 1 new freight table + 1 new notifications table + REST endpoints + integration with workflow engine
-**Prereqs:** None (supply-chain workflow + audit already shipped)
+**Estimated scope:** freight table + notification-state table + REST endpoints + workflow/audit integration
+**Prereqs:** None
 
 ## Background
 
-Two unrelated-feeling but actually-aligned additions:
+This brief combines two operational additions:
+1. **Freight records** for purchase / sales / transfer documents
+2. **A unified notification feed** built from pending workflow tasks, creator-side rejections, and overdue freight
 
-1. **Freight records**: purchases, sales, and store transfers carry shipping costs the user wants to track separately from the line items (so 报表 can split 商品成本 vs 运费). Today no schema captures this.
-2. **User notification center**: today, `workflow_tasks` is the source of truth for "who needs to approve what next". The frontend doesn't have a unified inbox + topbar bell + read/unread count abstraction. This brief wraps `workflow_tasks` (and a few other event sources) into a per-user notification API so the frontend (brief 07) can build a notification bell.
+The backend already has workflow state, audit logs, and a generic `/api/v1/sync/events` channel. This brief must stay aligned with those real primitives.
 
-Both belong to the same "operational surface" layer, and bundling them avoids whip-sawing the wire.go assembly twice.
+## Goal (1 sentence)
 
-## Goal (1-sentence)
-
-After this brief: every purchase/sales/transfer document can record N freight line items with carrier/amount/payment status, AND every user can `GET /notifications` to see a paginated feed of "things that need your attention" plus an unread count, with both data sources properly scoped.
+Documents can record freight rows with payment status and summaries, and every user can poll `/notifications` plus `/notifications/unread-count` for an attention feed that stays correct without relying on an imaginary user-targeted SSE bus.
 
 ## Part A — Freight records
 
@@ -26,63 +25,76 @@ After this brief: every purchase/sales/transfer document can record N freight li
 CREATE TABLE freight_records (
     id              VARCHAR(64) PRIMARY KEY,
     no              VARCHAR(64) NOT NULL UNIQUE,
-    biz_type        VARCHAR(32) NOT NULL,            -- PurchaseInbound | SalesOutbound | StoreTransfer
+    biz_type        VARCHAR(32) NOT NULL,
     biz_id          VARCHAR(64) NOT NULL,
-    org_node_id     VARCHAR(64) NOT NULL REFERENCES org_nodes(id),  -- 数据归属
+    org_node_id     VARCHAR(64) NOT NULL REFERENCES org_nodes(id),
     carrier         VARCHAR(128),
     tracking_no     VARCHAR(128),
     amount_cents    BIGINT NOT NULL,
-    payment_status  VARCHAR(32) NOT NULL DEFAULT 'unpaid',  -- unpaid | paid | reimbursed
+    payment_status  VARCHAR(32) NOT NULL DEFAULT 'unpaid',
     paid_at         TIMESTAMPTZ,
     payer_user_id   VARCHAR(36) REFERENCES users(id),
     remark          VARCHAR(1024),
-    attachment_url  VARCHAR(512),                    -- 凭证 URL（走现有附件上传）
+    attachment_url  VARCHAR(512),
     created_by      VARCHAR(36) NOT NULL REFERENCES users(id),
     created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
-    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
+    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
+    deleted_at      TIMESTAMPTZ
 );
-CREATE INDEX idx_freight_biz       ON freight_records(biz_type, biz_id);
-CREATE INDEX idx_freight_org       ON freight_records(org_node_id);
+CREATE INDEX idx_freight_biz        ON freight_records(biz_type, biz_id);
+CREATE INDEX idx_freight_org        ON freight_records(org_node_id);
 CREATE INDEX idx_freight_pay_status ON freight_records(payment_status);
+CREATE INDEX idx_freight_deleted_at ON freight_records(deleted_at);
 ```
 
+All list / summary / detail queries ignore rows with `deleted_at IS NOT NULL` by default.
+
 ### REST surface
 
 ```
-POST   /api/v1/freight-records                   # 录入
-GET    /api/v1/freight-records                   # 按 biz_type/biz_id/payment_status/org 过滤
+POST   /api/v1/freight-records
+GET    /api/v1/freight-records
 GET    /api/v1/freight-records/:id
-PATCH  /api/v1/freight-records/:id               # 改运费金额 / 状态 (admin / supply_chain_lead)
-POST   /api/v1/freight-records/:id/mark-paid     # 标记已付
-DELETE /api/v1/freight-records/:id               # 软删（仅 admin）
-GET    /api/v1/freight-records/summary           # ?biz_type=&from=&to=&group_by=carrier|biz_type|store
+PATCH  /api/v1/freight-records/:id
+POST   /api/v1/freight-records/:id/mark-paid
+DELETE /api/v1/freight-records/:id           # soft delete only
+GET    /api/v1/freight-records/summary
 ```
 
-The summary endpoint returns rows shaped `{ key, count, total_amount_cents, unpaid_amount_cents }`. Used by 报表 / dashboard.
+The summary endpoint returns `{ key, count, total_amount_cents, unpaid_amount_cents }` rows.
 
 ### Document-detail integration
 
-Existing document detail GETs (`/api/v1/purchase-inbounds/:id`, `/sales-outbounds/:id`, `/store-transfers/:id`) should include a `freight_summary: { count, total_cents, unpaid_cents }` field in the response (computed via subquery). Do **not** embed the full freight list — frontend fetches it separately when expanded.
+Extend document detail GETs for purchase inbound / sales outbound / store transfer with:
+
+```json
+"freight_summary": {
+  "count": 0,
+  "total_cents": 0,
+  "unpaid_cents": 0
+}
+```
+
+Do **not** inline the full freight list into document detail responses.
 
 ## Part B — Notifications
 
 ### Concept
 
-A "notification" is a derived view, not a stored entity for most cases — we project from:
+The feed is a derived view over:
+1. pending workflow tasks assigned to the current user
+2. creator-side document rejections
+3. overdue unpaid freight created by the current user
 
-1. **Pending workflow tasks** assigned to the user (the main source)
-2. **Document rejections** where the user is the creator (one row per rejected document)
-3. **Freight records becoming overdue** (a record older than N days still `unpaid`, where the user is the creator)
+Persist only per-user state (`read` / `dismissed`); do not duplicate source rows into a standalone notifications table.
 
-A small `notification_states` table tracks per-user read/dismissed state since the source events themselves are shared. Do **not** create a dedicated `notifications` table that duplicates the source rows.
-
-### Table (state only)
+### State table
 
 ```sql
 CREATE TABLE notification_states (
     id           VARCHAR(64) PRIMARY KEY,
     user_id      VARCHAR(36) NOT NULL REFERENCES users(id),
-    source_type  VARCHAR(32) NOT NULL,   -- workflow_task | document_rejected | freight_overdue
+    source_type  VARCHAR(32) NOT NULL,
     source_id    VARCHAR(64) NOT NULL,
     read_at      TIMESTAMPTZ,
     dismissed_at TIMESTAMPTZ,
@@ -95,23 +107,23 @@ CREATE INDEX idx_notif_state_user_read ON notification_states(user_id, read_at);
 ### REST surface
 
 ```
-GET    /api/v1/notifications                 # paginated; ?status=unread|all (default unread)
-GET    /api/v1/notifications/unread-count    # cheap header poll
+GET    /api/v1/notifications
+GET    /api/v1/notifications/unread-count
 POST   /api/v1/notifications/:source_type/:source_id/read
 POST   /api/v1/notifications/:source_type/:source_id/dismiss
-POST   /api/v1/notifications/mark-all-read   # batch
+POST   /api/v1/notifications/mark-all-read
 ```
 
-Each notification response item shape:
+Canonical response shape:
 
 ```json
 {
   "source_type": "workflow_task",
   "source_id": "wftk_xxx",
   "title": "店长初审：订货单 OR-2025-0001",
-  "summary": "门店「东区一店」店员李华提交了 5 项商品的订货请求，总金额 ¥3,250.00",
-  "biz_ref": { "type": "OrderRequest", "id": "or_xxx" },   // 用于前端跳转
-  "actor": { "user_id": "...", "name": "李华" },           // 触发该通知的人（可为 null）
+  "summary": "门店东区一店提交了 5 项商品的订货请求",
+  "biz_ref": { "type": "OrderRequest", "id": "or_xxx" },
+  "actor": { "user_id": "...", "name": "李华" },
   "occurred_at": "2026-05-27T08:00:00Z",
   "read": false,
   "dismissed": false
@@ -120,65 +132,64 @@ Each notification response item shape:
 
 ### Aggregation rules
 
-- `workflow_task`: pending tasks where `candidate_user_id == current_user` AND `status='pending'`. When the task transitions to `done`/`superseded`/`canceled`, it auto-disappears from the "unread" list (state row keeps for history).
-- `document_rejected`: derived from `audit_logs` entries `action='reject'` where the target document's `created_by` is current_user. One row per document; subsequent rejects on the same doc bump the timestamp but don't duplicate.
-- `freight_overdue`: derived on read — query `freight_records` where `payment_status='unpaid' AND created_at < now() - interval '14 days' AND created_by = current_user`. Threshold (14 days default) configurable via a system_setting key.
+- `workflow_task`: current user's pending tasks only. When a task becomes `done` / `superseded` / `canceled`, it naturally drops out of the unread set.
+- `document_rejected`: derive from current rejection signals (`order_request.rejected`, `store_transfer.rejected`, `stock_damage.rejected`) and include workflow-task comments when available. Do not assume a generic `audit_logs.action='reject'` row exists.
+- `freight_overdue`: derive on read from non-deleted freight rows where `payment_status='unpaid'`, `created_by=current_user`, and age exceeds the configured threshold.
+
+## Realtime / cache invalidation
 
-### Realtime push
+Current livesync only emits generic scope events. Either (a) extend the bus/event schema to carry `topic`, `target_user_ids`, and a minimal notification payload, or (b) make this brief polling-only and defer targeted push to a follow-up brief. Do not describe user-scoped notification pushes as if the existing bus already supports them.
 
-Reuse the existing `livesync` SSE bus (`backend/internal/.../livesync/`). On these events, publish a `notification` topic message scoped to the relevant user IDs:
+Default expectation for this brief: choose **(b)** unless you deliberately expand the liveSync bus in the same patch.
+- `/notifications` and `/notifications/unread-count` remain the source of truth.
+- Generic `/api/v1/sync/events` may still be published as a cache-invalidation hint when workflow / rejection / freight state changes.
+- Frontend correctness must survive with polling only.
 
-- Workflow task created → notify each `candidate_user_id`
-- Workflow task superseded / done → notify each affected user
-- Audit log `action=reject` on a document → notify the document creator
+## Attachment handling
 
-Frontend (brief 07) subscribes to `notification` topic for its bell badge.
+Reuse `POST /api/v1/settlements/attachments` as a generic file-store endpoint only. The freight record stores the returned URL string; no new `biz_type` handling is required at upload time.
 
 ## Hard constraints
 
-1. **Scope discipline**: every list endpoint applies ActorScope via `scopes/data_scope.go`. The notification feed implicitly filters by `user_id`, but the underlying workflow_tasks query MUST still respect scope (an admin sees their own tasks, not all).
-2. **No notification duplication**: a single workflow task is at most one row in the feed. Marking it "read" once does not resurface unless `status` changes.
-3. **Idempotent mark-read**: re-POSTing read on an already-read item is a no-op, 200 OK.
-4. **Postgres-ready DDL**: TIMESTAMPTZ, named FKs.
-5. **Migration**: new tables added to AutoMigrate; no destructive schema change to existing tables.
-6. **Performance**: `/unread-count` must be O(1) cheap (single SQL). Don't iterate all sources in Go.
-7. **livesync push** must NOT be required for correctness — the API endpoint is the source of truth, SSE is a real-time hint.
+1. Add a soft-delete marker to `freight_records` and require all default queries to ignore deleted rows.
+2. Every new repository read method and list endpoint must enforce `ActorScope` below the controller layer.
+3. A single workflow task may surface at most one notification row per user.
+4. Mark-read is idempotent.
+5. `/notifications/unread-count` must be cheap (single SQL / no full feed assembly in Go).
+6. The existing workflow engine and audit schema are read-only dependencies; do not rewrite them.
+7. If you do not extend the liveSync event schema, do not fake a per-user notification topic in the brief text or tests.
 
 ## Don't touch
 
-- Existing workflow engine internals
-- Existing `audit_logs` schema (only read)
 - Frontend code
-- File upload pipeline (freight `attachment_url` reuses existing settlement evidence upload endpoint — verify it can accept the new biz_type and reject gracefully if not, but do not add a new upload endpoint)
+- Existing workflow engine internals
+- Existing `audit_logs` schema
+- The settlement attachment endpoint contract beyond reusing it as storage
 
 ## Acceptance checklist
 
-### Freight
-
-1. ✅ AutoMigrate creates `freight_records`; DDL Postgres-compatible.
-2. ✅ Creating a freight record for a `PurchaseInbound` succeeds; freight summary endpoint groups it correctly.
-3. ✅ `mark-paid` flips `payment_status` and stamps `paid_at`; audit log row created.
-4. ✅ The purchase detail response now includes `freight_summary` with the right totals.
-5. ✅ Scope verified: store A's freight records are not visible to store B's clerk.
-
-### Notifications
-
-6. ✅ A `store_clerk` submitting an order request causes a `notification` (source_type=workflow_task) to be visible in the `store_manager`'s `/notifications`.
-7. ✅ `/unread-count` returns the right number under load (test with 100 pending tasks).
-8. ✅ Marking a workflow task done (via existing approve endpoint) causes that notification to drop from the unread list automatically (no extra state update needed).
-9. ✅ Document rejection inserts a `document_rejected` notification for the creator.
-10. ✅ `freight_overdue` notifications appear only for records older than the configured threshold (verify with test that adjusts the system_setting).
-11. ✅ livesync publishes a `notification` event on the relevant user channels (verified by an SSE integration test).
-12. ✅ `go test ./...` green; new unit tests cover scope + idempotency + the three notification sources.
+1. ✅ AutoMigrate creates `freight_records` and `notification_states`; DDL stays Postgres-ready.
+2. ✅ Creating freight for a `PurchaseInbound` works, and summary aggregation is correct.
+3. ✅ `mark-paid` flips `payment_status`, stamps `paid_at`, and records audit.
+4. ✅ Soft delete hides the row from default list / summary reads.
+5. ✅ Purchase / sales / transfer detail responses include `freight_summary` with correct totals.
+6. ✅ Scope isolation holds: store A freight rows are not visible to store B clerk.
+7. ✅ A workflow task generated by a submitted order request appears in the assignee's `/notifications` feed.
+8. ✅ `/notifications/unread-count` remains correct under load.
+9. ✅ Completing / superseding the underlying workflow task makes that notification disappear from the unread set automatically.
+10. ✅ Creator-side rejection notifications are derived from the current `order_request.rejected` / `store_transfer.rejected` / `stock_damage.rejected` signals.
+11. ✅ Overdue freight notifications only appear for non-deleted unpaid rows older than the configured threshold.
+12. ✅ If you keep generic `/sync/events`, tests verify notification-affecting writes publish a refetch-worthy scope event; if you extend the bus, tests verify the richer schema end-to-end.
+13. ✅ `go test ./...` passes with coverage for scope, idempotency, and all three notification sources.
 
 ## Deliverable format
 
-`unified diff patch`. List anything in this brief that conflicts with existing patterns under "Open Questions".
+`unified diff patch`. End with `Open Questions` for any response-shape ambiguity.
 
 ## Reference docs
 
-- `docs/supply-chain-extension.md` (Scope, audit patterns)
-- `docs/api.md`
-- `backend/internal/usecase/workflow/` (engine usage)
-- `backend/internal/.../livesync/` (existing SSE bus)
-- `backend/internal/domain/entities/audit_log.go` (reject source)
+- `docs/supply-chain-extension.md`
+- `backend/internal/usecase/workflow/`
+- `backend/internal/interfaces/rest/livesync/hub.go`
+- `backend/internal/interfaces/rest/controllers/live_sync.go`
+- `backend/internal/interfaces/rest/controllers/settlement_attachment.go`
diff --git a/tasks/delegations/07-frontend-notification-bell.md b/tasks/delegations/07-frontend-notification-bell.md
deleted file mode 100644
index a25a7e3..0000000
--- a/tasks/delegations/07-frontend-notification-bell.md
+++ /dev/null
@@ -1,126 +0,0 @@
-# Brief 07 — Frontend: Notification bell + Inbox drawer
-
-**Assignee:** Gemini
-**Type:** Frontend feature (topbar + drawer + freight column)
-**Estimated scope:** 1 bell component + 1 drawer + 1 freight panel + livesync integration
-**Prereqs:** Brief 06 (freight + notifications backend) merged
-
-## Background
-
-Brief 06 ships `/api/v1/notifications*` (unread feed + read/dismiss/mark-all-read), `/api/v1/notifications/unread-count`, and `/api/v1/freight-records*`. It also publishes `notification` topic messages on the existing livesync SSE bus.
-
-This brief wires that to the React 19 UI: a topbar bell with an unread badge, a side drawer that lists notifications with click-through to the source document, and a freight panel embedded in purchase/sales/transfer document details.
-
-## Goal (1-sentence)
-
-The user always knows how many things need their attention via a bell in the topbar; clicking the bell opens a drawer that lets them jump straight to the relevant document, mark items read, or batch-clear; and any purchase/sales/transfer document detail shows its associated freight records in a collapsible panel.
-
-## In-scope components
-
-### 1. `<NotificationBell />` (topbar, persistent)
-
-Location: `ui/src/shell/topbar/notification-bell.tsx`
-
-- Renders a bell icon with an unread badge (max display "99+")
-- Polls `/api/v1/notifications/unread-count` every 60 s as a fallback
-- Subscribes to the existing livesync SSE channel and increments/decrements on push events
-- Clicking the bell opens the `<NotificationDrawer>` (toggle, not navigate)
-- Hide the badge entirely when count is 0 (don't show "0")
-
-### 2. `<NotificationDrawer />` (right side, transient)
-
-Location: `ui/src/features/notifications/drawer.tsx`
-
-- Tabs: `未读` (default) / `全部`
-- List items grouped by source_type with section headers (`待审批` / `单据被驳回` / `运费逾期`)
-- Each item shows: title (bold), summary (muted), occurred_at (relative time), an unread dot
-- Click an item → mark read + navigate to `biz_ref` resolved URL (e.g. `OrderRequest` → `/supply-chain/order-requests/:id`)
-- Action bar at the top: 全部已读 button (calls `/mark-all-read`), filter by source_type chips
-- Empty state: friendly illustration + "暂无未处理事项"
-- Infinite scroll for "全部" tab (page_size 20)
-
-### 3. `<FreightPanel />` (embedded in document detail pages)
-
-Location: `ui/src/features/freight/document-panel.tsx`
-
-- Embedded in purchase / sales / store-transfer detail pages — but **only as a slot** consumed by those existing pages (don't modify them directly here; expose a clean React component that brief 01 / brief 03 / future briefs slot in)
-- Header shows freight_summary (count, total, unpaid) from the parent document response
-- Expand to show the list (table: 单号 / 承运 / 单号 / 金额 / 状态 / 操作)
-- Inline "录运费" button opens a form (carrier, tracking_no, amount, payment_status, optional attachment via brief 05's `<PhotoUploader>` if available — otherwise fall back to a plain `<input type="file">`)
-- Capabilities-gated: only roles with `manage_freight` (admin / supply_chain_lead) can add/edit; everyone else read-only
-
-### 4. `<FreightSummaryReport />` (standalone page under `/freight`)
-
-Location: `ui/src/features/freight/summary-page.tsx`
-
-- Filters: 时间范围 / 业务类型 / 承运商
-- Table of grouped rows from `/freight-records/summary`
-- Two key cards above: 总运费、未结运费
-- Export to CSV button (client-side; just dump the visible rows)
-
-## URL resolution
-
-Add a small `biz_ref_resolver.ts` map:
-
-```ts
-const resolvers: Record<string, (id: string) => string> = {
-  OrderRequest: id => `/supply-chain/order-requests/${id}`,
-  StoreTransfer: id => `/supply-chain/store-transfers/${id}`,
-  StockDamage: id => `/supply-chain/stock-damages/${id}`,
-  PurchaseInbound: id => `/documents/purchase-inbounds/${id}`,
-  SalesOutbound: id => `/documents/sales-outbounds/${id}`,
-  FreightRecord: id => `/freight?focus=${id}`,
-  AssetClaim: id => `/assets/claims/${id}`,
-  AssetRepair: id => `/assets/repairs/${id}`,
-  AssetScrap: id => `/assets/scraps/${id}`,
-}
-```
-
-Document any biz_type the frontend doesn't yet have a page for as a fallback toast: "尚未实现该单据的查看页面".
-
-## Hard constraints
-
-1. **No polling storm**: bell polls `unread-count`, never the full feed; drawer queries the feed only when open.
-2. **SSE-first**: when livesync is connected, the bell relies on push events; polling is a fallback for disconnected state. Show a subtle "实时连接中断" hint in the drawer when SSE is down.
-3. **Race safety**: marking-read updates the unread count optimistically; on server error, revert. Marking-all-read disables the bell badge briefly to prevent double-tap.
-4. **Bundle budget**: drawer + bell + freight panel combined ≤ 30 KB gzipped. Code-split the standalone freight summary page.
-5. **A11y**: bell has `aria-label="通知"` + `aria-live="polite"` for the badge count; drawer is dismissable with `Esc`; focus trap inside the drawer.
-6. **i18n**: all UI strings under `ui/src/locales/zh-CN.ts` (add a `notifications.*` namespace).
-
-## Out of scope
-
-- Backend changes (brief 06 owns those)
-- Push notifications via the OS / browser (no `Notification.requestPermission` integration in this brief)
-- Email/SMS forwarding
-- Per-user notification preferences (mute by source_type) — leave a TODO comment with a fallback "全部接收"
-
-## Don't touch
-
-- `ui/src-vue/**`
-- Other M2 features (briefs 01/03/05 own their pages; just expose `<FreightPanel>` as a clean component for them to consume)
-- Backend Go code
-
-## Acceptance checklist
-
-1. ✅ Bell renders in the topbar; badge correctly displays 0 (hidden), small counts, and "99+" for large.
-2. ✅ Submitting a workflow-bound document in another browser session causes the recipient's bell to increment within ≤ 2 s without manual refresh (SSE push verified).
-3. ✅ Clicking an unread notification both marks it read AND navigates to the linked document.
-4. ✅ "全部已读" empties the unread list and zeros the badge.
-5. ✅ Freight panel embedded into a purchase detail page lists existing records and supports inline "录运费" by an authorized user; non-authorized roles see read-only.
-6. ✅ Freight summary page renders correct totals; CSV export downloads a valid file.
-7. ✅ Disconnecting SSE (simulate by killing the connection) downgrades to polling; the drawer shows a "实时连接中断" hint.
-8. ✅ Reconnecting SSE clears the hint and resyncs the unread count.
-9. ✅ `cd ui && npm run typecheck && npm run build` pass; bundle analyzer confirms bell + drawer < 30 KB gzipped (excluding the standalone freight summary page).
-10. ✅ ≥3 Playwright specs: (a) bell increments on push, (b) click-through navigation works for each biz_type that has a page, (c) freight inline create + mark-paid.
-
-## Deliverable format
-
-`unified diff patch`. End with "Open Questions" listing any backend response shape mismatch with brief 06.
-
-## Reference docs
-
-- `tasks/delegations/06-backend-freight-notification.md` (API surface)
-- `docs/rewrite-frontend/03-architecture.md`
-- `docs/rewrite-frontend/06-state-management.md`
-- `docs/rewrite-frontend/08-ui-design-system.md`
-- Existing livesync subscription pattern in current `ui/src/lib/` (check for any `useLiveSync` hook from M0)
diff --git a/tasks/delegations/07a-frontend-notification-bell-drawer.md b/tasks/delegations/07a-frontend-notification-bell-drawer.md
new file mode 100644
index 0000000..2945761
--- /dev/null
+++ b/tasks/delegations/07a-frontend-notification-bell-drawer.md
@@ -0,0 +1,108 @@
+# Brief 07a — Frontend: Notification bell + drawer
+
+**Assignee:** Gemini
+**Type:** Frontend feature (topbar + drawer)
+**Estimated scope:** bell component + drawer + small liveSync invalidation helper
+**Prereqs:** Brief 06 merged
+
+## Why this split exists
+
+The old Brief 07 mixed two different scopes:
+- notification bell + drawer, which is dispatchable after Brief 06
+- freight-panel embedding, which is blocked on real React purchase/sales/store-transfer detail pages
+
+This brief owns the first piece only.
+
+## Background
+
+Brief 06 supplies `/api/v1/notifications`, `/api/v1/notifications/unread-count`, and possibly generic `/api/v1/sync/events` invalidation hints. Notification correctness is API-driven; the current backend does **not** already provide a user-targeted notification SSE payload contract.
+
+## Goal (1 sentence)
+
+Every authenticated user sees a topbar bell with an unread badge, can open a drawer to review unread/all notifications, mark them read, and jump to document pages that actually exist at dispatch time.
+
+## In-scope components
+
+### 1. `<NotificationBell />`
+Location: `ui/src/shell/topbar/notification-bell.tsx`
+
+- renders a bell icon with unread badge (`99+` cap)
+- polls `/api/v1/notifications/unread-count` every 60 s as fallback
+- optionally listens to `/api/v1/sync/events` and refetches on relevant scope hints
+- toggles `<NotificationDrawer />`
+- hides the badge when count is `0`
+
+### 2. `<NotificationDrawer />`
+Location: `ui/src/features/notifications/drawer.tsx`
+
+- tabs: `未读` / `全部`
+- grouped sections by `source_type`
+- item layout: title, summary, relative time, unread dot
+- click item => mark read, then navigate **only if** a real resolver exists
+- action bar: `全部已读`, source-type chips
+- empty state: friendly empty copy
+- paginated/infinite-scroll `全部` tab
+
+### 3. Small invalidation helper
+
+There is no existing `useLiveSync` / notification-stream helper in `ui/src`. If you use `/api/v1/sync/events`, create a small wrapper such as `useLiveSync()` or `useNotificationInvalidation()` over `EventSource('/api/v1/sync/events')`.
+
+Treat that stream as an invalidation hint only, not as a user-targeted notification payload channel.
+
+## URL resolution
+
+Only add resolvers for routes that are expected to exist after the briefs in this batch merge:
+
+```ts
+const resolvers = {
+  OrderRequest: (id: string) => `/supply-chain/order-requests/${id}`,
+  StoreTransfer: (id: string) => `/supply-chain/store-transfers/${id}`,
+  StockDamage: (id: string) => `/supply-chain/stock-damages/${id}`,
+}
+```
+
+For `biz_ref.type` values without a real page at dispatch time (for example `FreightRecord`, asset pages, workflow instance pages), keep a fallback toast such as `尚未实现该通知目标页面` and leave the drawer usable.
+
+## Hard constraints
+
+1. No polling storm: the bell polls unread-count only; the full feed is fetched when the drawer is open.
+2. If `/api/v1/sync/events` is used, treat it as cache invalidation only. The current bus sends generic scopes, not per-user notification payloads.
+3. Mark-read / mark-all-read may update UI optimistically, but must revert on server error.
+4. Add proper a11y: `aria-label`, dismissable drawer, focus trap, `Esc` close.
+5. Keep strings under the normal locale/i18n path.
+6. Do not assume a bundle-analyzer tool exists; verify bundle impact from normal Vite build output.
+
+## Out of scope
+
+- Freight panel / freight summary UI (`07b`)
+- Backend changes
+- Browser/OS push notifications
+- Workflow instance detail page (`01b`)
+- Resolver targets that still do not exist in the app
+
+## Don't touch
+
+- Backend Go code
+- `ui/src-vue/**`
+
+## Acceptance checklist
+
+1. ✅ Bell renders in the topbar; badge hides at `0` and caps at `99+`.
+2. ✅ Creating or advancing a workflow-bound document in another session updates the badge after one invalidation/refetch cycle without manual reload.
+3. ✅ Clicking a notification marks it read and navigates when a resolver exists.
+4. ✅ `全部已读` clears the unread tab and resets the badge.
+5. ✅ Notifications for unresolved `biz_ref.type` values show a fallback toast instead of navigating to a fake URL.
+6. ✅ Disconnecting the sync stream degrades gracefully to polling; reconnecting resyncs the badge.
+7. ✅ `cd ui && npm run typecheck && npm run build` pass, and Vite build output shows no unexpected heavyweight dependency introduced by the bell/drawer path.
+8. ✅ At least 3 Playwright specs cover unread-count refresh, click-through navigation for existing resolvers, and unresolved-biz fallback behavior.
+
+## Deliverable format
+
+`unified diff patch`. End with `Verification Notes` + `Open Questions`.
+
+## Reference docs
+
+- `tasks/delegations/06-backend-freight-notification.md`
+- `ui/src/app/router.tsx`
+- `backend/internal/interfaces/rest/controllers/live_sync.go`
+- `backend/internal/interfaces/rest/livesync/hub.go`
diff --git a/tasks/delegations/07b-frontend-freight-panel.md b/tasks/delegations/07b-frontend-freight-panel.md
new file mode 100644
index 0000000..726c081
--- /dev/null
+++ b/tasks/delegations/07b-frontend-freight-panel.md
@@ -0,0 +1,32 @@
+# Brief 07b — Frontend: Freight panel integration
+
+**Assignee:** Gemini
+**Type:** Frontend integration follow-up
+**Status:** **BLOCKED — DO NOT DISPATCH YET**
+**Prereqs:** Real React detail pages for purchase inbound / sales outbound / store transfer
+
+## Why this is blocked
+
+Codex re-verified that the current app still lacks the embedding targets this work needs:
+- `ui/src/app/router.tsx` still routes purchase and sales document modules to placeholders
+- there is no real React detail shell for purchase inbound / sales outbound / store transfer that a freight panel can mount into
+- there is no existing freight drill-down page to use as a fallback destination either
+
+Without those targets, a `FreightPanel` brief would force fake routes or placeholder integrations, which this task pack explicitly avoids.
+
+## Dependencies that must exist first
+
+Before dispatching a freight-panel brief, the app needs:
+1. a real React purchase-inbound detail page
+2. a real React sales-outbound detail page
+3. a real React store-transfer detail page
+4. the Brief 06 freight response contract stabilized in merged code
+
+## When this becomes dispatchable
+
+A future follow-up brief can then own:
+- `<FreightPanel />` embedded into the real detail pages
+- any standalone `/freight` drill-down / summary route if still desired
+- optional richer attachment UX using Brief 05 widgets
+
+Until those dependencies land, keep freight-panel integration out of the active dispatch queue.
```

# Verification Notes

Re-verified claims from the prior review against current code:
- `/api/v1/me` is the active current-user endpoint and the frontend client already calls `/me`, not `/auth/me`: [ui/src/lib/api/resources/auth.ts](/Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi/ui/src/lib/api/resources/auth.ts:40), [backend/internal/interfaces/rest/router/routes/user_admin.go](/Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi/backend/internal/interfaces/rest/router/routes/user_admin.go:12).
- `GetCurrentUser` returns the raw `User` object via `responses.Success(ctx, user)`; it does not attach memberships, actor scope, or a `{ user: ... }` wrapper: [backend/internal/interfaces/rest/controllers/user_admin.go](/Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi/backend/internal/interfaces/rest/controllers/user_admin.go:11).
- Workflow REST currently exposes only definitions + pending tasks + approve/reject; there are no workflow instance history/detail routes: [backend/internal/interfaces/rest/router/routes/supply_chain.go](/Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi/backend/internal/interfaces/rest/router/routes/supply_chain.go:27).
- The workflow service inbox path is pending-task-only (`ListPendingByCandidate`), and OR-sibling tasks become `superseded` internally rather than staying visible through a history API: [backend/internal/usecase/workflow/service.go](/Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi/backend/internal/usecase/workflow/service.go:101), [backend/internal/usecase/workflow/service.go](/Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi/backend/internal/usecase/workflow/service.go:207).
- Supply-chain document detail payloads currently only expose entity fields; there is no reject-comment field in the entities or controllers: [backend/internal/interfaces/rest/controllers/supply_chain.go](/Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi/backend/internal/interfaces/rest/controllers/supply_chain.go:83), [backend/internal/domain/entities/order_request.go](/Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi/backend/internal/domain/entities/order_request.go:5), [backend/internal/domain/entities/store_transfer.go](/Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi/backend/internal/domain/entities/store_transfer.go:5), [backend/internal/domain/entities/stock_damage.go](/Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi/backend/internal/domain/entities/stock_damage.go:5).
- Frontend permission keys still match the old admin-console matrix only; there are no asset-specific permission keys: [ui/src/lib/rbac/permissions.ts](/Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi/ui/src/lib/rbac/permissions.ts:3), [backend/internal/usecase/shared/admin_console.go](/Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi/backend/internal/usecase/shared/admin_console.go:14).
- Frontend role mirrors are still legacy-oriented: [ui/src/types/api.ts](/Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi/ui/src/types/api.ts:6), [ui/src/shell/topbar/user-menu.tsx](/Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi/ui/src/shell/topbar/user-menu.tsx:14), [ui/src/shell/sidebar/nav-items.ts](/Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi/ui/src/shell/sidebar/nav-items.ts:30).
- Backend scope resolution and workflow seeds already know the new supply-chain roles, so frontend mirrors are behind backend reality: [backend/internal/infrastructure/persistence/sqlite/scope_resolver.go](/Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi/backend/internal/infrastructure/persistence/sqlite/scope_resolver.go:51), [backend/wire.go](/Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi/backend/wire.go:683).
- Purchase / sales document routes in the React router are still placeholders, and there are no asset routes yet: [ui/src/app/router.tsx](/Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi/ui/src/app/router.tsx:31).
- Schema/bootstrap still runs through `sqlite.InitSchema` and is called from `backend/wire.go`; there is no current migration package pattern: [backend/internal/infrastructure/persistence/sqlite/schema.go](/Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi/backend/internal/infrastructure/persistence/sqlite/schema.go:11), [backend/wire.go](/Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi/backend/wire.go:252).
- Real product write surfaces are `CreateProduct`, `UpdateProduct`, `ImportProducts`, and `shared.GetOrCreateProduct(...)`: [backend/internal/interfaces/rest/controllers/master_data.go](/Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi/backend/internal/interfaces/rest/controllers/master_data.go:60), [backend/internal/interfaces/rest/controllers/master_data_import.go](/Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi/backend/internal/interfaces/rest/controllers/master_data_import.go:39), [backend/internal/usecase/shared/documents.go](/Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi/backend/internal/usecase/shared/documents.go:115).
- liveSync currently publishes only generic scope arrays and streams them as `sync` events; there is no topic / target_user_ids / payload contract today: [backend/internal/interfaces/rest/controllers/live_sync.go](/Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi/backend/internal/interfaces/rest/controllers/live_sync.go:27), [backend/internal/interfaces/rest/livesync/hub.go](/Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi/backend/internal/interfaces/rest/livesync/hub.go:13).
- The settlement attachment endpoint is generic file storage returning `{ url, name, size }`; there is no `biz_type` branch in the upload contract: [backend/internal/interfaces/rest/controllers/settlement_attachment.go](/Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi/backend/internal/interfaces/rest/controllers/settlement_attachment.go:32).
- There is no existing `useLiveSync` / `EventSource` helper in `ui/src`; repo search returned no frontend implementation, so 07a had to create that helper explicitly.

Deviations from verbatim prior snippets, with reasons:
- Brief 01a was adjusted beyond the original `/me` snippet because the current frontend admin-console role matrix and client-side `UserRole` mirrors still only enumerate legacy roles. The revised brief therefore makes supply-chain page visibility role-driven first and explicitly includes the role-mirror update as in-scope work.
- Brief 06 chose the polling/invalidation branch of the liveSync fix rather than inventing a new user-targeted bus contract, because the current backend only emits generic scope events.

Newly discovered (not called out in the original verdict, but patched or surfaced explicitly here):
- Frontend supply-chain role support is incomplete on the client side even though backend scope/workflow seeds already use those roles. This affected dispatch readiness for 01a/03/07a, so each relevant brief now mentions the necessary role-mirror updates.
- Brief 02 had a stale acceptance line referring to “active products” when inactivating asset categories; it was corrected to active assets.

