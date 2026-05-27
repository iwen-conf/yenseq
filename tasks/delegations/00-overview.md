# cloudpsi 全量供应链版本委派总览（v3）

本目录是给 Codex / Gemini 的任务包。每份 brief 都自包含，不依赖对话历史，可直接通过 `aitask task delegate` 下发或人工粘贴使用。

**v3 是当前 dispatch baseline**：它落实了 Codex 的 review verdict，并执行了用户的明确裁剪：
- 删除共享树约定附录 `00b-shared-tree-convention.md`
- 保留 `01a` + `01b`，删除已被拆分替代的旧 `01-frontend-m2-supply-chain.md`
- 将旧 `07` 拆为 `07a`（bell + drawer，可派发）和 `07b`（freight panel，当前阻塞）

## 当前仓库真实状态（2026-05-28 已复核）

后端已落地：
- 多门店组织、`ActorScope`、repo-level scope resolver
- Workflow 引擎 + 订货/调货/报损 REST + pending-task inbox
- 供应链角色和 workflow seed（`store_clerk` / `store_manager` / `product_lead` / `operations_lead` / `supply_chain_lead`）
- `GET /api/v1/me` 只返回 **raw `User` object**，不会给前端暴露 `user_store_memberships` 或 browser-visible `actorScope`
- `/api/v1/sync/events` 只推送 **generic scope arrays**；当前 livesync 没有 per-user notification topic/payload
- `POST /api/v1/settlements/attachments` 是通用附件存储端点，返回 `{ url, name, size }`

前端已落地：
- React 19 + Vite 8 shell / auth / router / API client / admin-console profile
- M1 主数据 + 库存页面
- `ui/src/app/router.tsx` 中采购/销售文档仍是 placeholder route，尚无资产路由
- `ui/src/types/api.ts`、`ui/src/shell/topbar/user-menu.tsx`、`ui/src/shell/sidebar/nav-items.ts` 仍以旧角色集 `owner|admin|buyer|seller|warehouse_clerk|auditor` 为主；任何基于供应链角色的前端 brief 都必须把这些 client-side role mirrors 一并补齐

## 10 份 brief

| # | 文件 | 工种 | 模型 | 状态 | 前置依赖 |
|---|------|------|------|------|---------|
| 00 | `00-overview.md` | 总览 / 批次编排 | — | READY | 无 |
| 01a | `01a-frontend-supply-chain-documents.md` | 前端单据 + 待办（trimmed） | Gemini | READY | 无 |
| 01b | `01b-frontend-workflow-trace.md` | 前端 workflow trace / reject context | Gemini | **DEFERRED** | 后端先补 history/detail endpoints |
| 02 | `02-backend-fixed-asset.md` | 后端固定资产 | Codex | READY | 无 |
| 03 | `03-frontend-fixed-asset.md` | 前端固定资产 | Gemini | READY | 02 |
| 04 | `04-backend-category-coding.md` | 后端商品分类树 + SKU 编码 | Codex | READY | 无 |
| 05 | `05-frontend-scanner-camera.md` | 前端扫码 + 拍照 widgets | Gemini | READY | 无 |
| 06 | `06-backend-freight-notification.md` | 后端运费台账 + 通知 API | Codex | READY | 无 |
| 07a | `07a-frontend-notification-bell-drawer.md` | 前端通知铃铛 + 抽屉 | Gemini | READY | 06 |
| 07b | `07b-frontend-freight-panel.md` | 前端运费 panel 嵌入 | Gemini | **BLOCKED** | 真实 React purchase/sales/store-transfer 详情页 |

## 推荐推进顺序（对应 review verdict 的 A-F）

**Step A — 先用这批修正后的文本，不再沿用旧 brief**
- 01a 已移除不存在的 workflow history / `superseded` 列表 / creator-side reject comment contract，并改正 `/api/v1/me` 假设
- 06 已补上 freight soft-delete contract，并把 notification correctness 收敛到 API + polling / generic sync invalidation
- 02 与 04 现在各自内联自己的 tree/coding rules；**不要**再引入新的共享 appendix

**Step B — 后端基础（Codex 串行）**
1. 04 商品分类树 + SKU 编码
2. 02 固定资产
3. 06 运费台账 + 通知 API

**Step C — 前端基础 widgets（Gemini）**
4. 05 扫码 + 拍照 widgets

**Step D — 先派 trimmed 单据前端**
5. 01a 单据 + pending-task inbox（仅基于当前 backend APIs）

**Step E — 资产前端**
6. 03 固定资产前端（等 02 合并）

**Step F — 通知拆分执行**
7. 07a 通知 bell + drawer（等 06 合并）
8. 01b 保持 deferred，等后端补 workflow instance / task history read contract
9. 07b 保持 blocked，等真实 React purchase/sales/store-transfer detail pages 存在后再发

推荐并发：
- Codex：`04 -> 02 -> 06`
- Gemini：`05 -> 01a -> 03 -> 07a`

## 全局约束

1. **返回格式**：所有 agent 仍以 `unified diff patch` 交付，不直接改工作树。
2. **代码依据**：以当前 repo 代码为准，不引用对话推断。
3. **Postgres-ready DDL**：所有新增 DDL 保持 `TIMESTAMPTZ` / `JSONB` / `DECIMAL(18,4)` / named FK / named index 兼容。
4. **Scope discipline**：任何新增 repo read method 的 scope enforcement 放在 repo/usecase，不放 controller 拼 SQL。
5. **无共享树附录**：02 和 04 各自自洽；不要再偷偷引入 `00b` 的等价物。
6. **前端角色镜像**：凡是 brief 需要使用供应链角色，必须把 `ui/src/types/api.ts`、topbar role label、sidebar/nav role gating 一起更新。
7. **结果记录**：手工验证、工具不足、浏览器兼容 caveat 一律写入 `Verification Notes` / `Open Questions`。

## 项目内文档锚

- `docs/supply-chain-extension.md` —— 多门店 / scope / workflow 设计权威
- `docs/api.md` —— REST 命名约定
- `docs/rewrite-frontend/` —— 前端架构与状态规约
- `ui/src/lib/rbac/permissions.ts` —— 当前真实的 `PERMISSION_KEYS`
- `backend/internal/infrastructure/persistence/sqlite/schema.go::InitSchema` —— 当前 schema bootstrap 入口
- `backend/internal/interfaces/rest/livesync/hub.go` —— 当前 livesync 事件结构（generic scopes only）
