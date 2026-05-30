# cloudpsi 全量供应链版本委派总览（v4）

本目录是给 Codex / Gemini 的任务包。每份 brief 都自包含，不依赖对话历史，可直接通过 `aitask task delegate` 下发或人工粘贴使用。

**v4 在 v3 基础上补齐了对照原始全量需求后发现的 6 个缺口**（08–17），每个缺口拆为后端（Codex）+ 前端（Gemini），并落实了两项已和用户确认的架构决策：
- **双端口（管理员端/门店端）= 单 Web app + 角色门户**，不做双构建（用户 2026-05-27 已定 Web 优先）。落地为 brief 16：补齐供应链 6 角色的前端镜像 + 门店/总部视图分组。
- **「完整数据存网盘」= 实时库留永久目录（`/lzcapp/var/backend.db` 已在永久存储）+ 全量导出备份到网盘**，反对把业务事务表存成网盘 JSON/CSV。落地为 brief 17：admin 全量备份导出，走标准 `Content-Disposition: attachment` 让 file-picker inject 接管。

**v3 baseline（继续有效）**：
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

## brief 清单

### v3 既有（10 份）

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

### v4 新增（10 份，对应原始全量需求 6 缺口）

| # | 文件 | 工种 | 模型 | 状态 | 前置依赖 |
|---|------|------|------|------|---------|
| 08 | `08-backend-adhoc-purchase.md` | 后端临时采购/物品登记单据 | Codex | READY | 无（复用 workflow 引擎） |
| 09 | `09-frontend-adhoc-purchase.md` | 前端临时采购/物品登记页面 | Gemini | READY | 08 + 16 |
| 10 | `10-backend-ai-query.md` | 后端 AI Text-to-SQL + 可插拔 LLM | Codex | READY | 无（复用 sqlguard） |
| 11 | `11-frontend-ai-query.md` | 前端 AI 数据问答/分析页 | Gemini | READY | 10 |
| 12 | `12-backend-allocation-shipment.md` | 后端配货/发货/收货状态机 | Codex | READY | 无（改 order_request/store_transfer hook，高回归风险） |
| 13 | `13-frontend-allocation-shipment.md` | 前端配货/发货/收货 + 时间线 | Gemini | READY | 12 + 01a + 16 |
| 14 | `14-backend-bi-dashboard.md` | 后端多维跨表 BI 聚合（scope-safe） | Codex | READY | 无（04/06 列已就绪更佳） |
| 15 | `15-frontend-bi-dashboard.md` | 前端多维 BI 看板（recharts 懒加载） | Gemini | READY | 14 |
| 16 | `16-frontend-role-portal.md` | 前端供应链 6 角色镜像 + 门店/总部门户（决策#2） | Gemini | READY | 无 |
| 17 | `17-backend-data-backup.md` | 后端全量导出/备份到网盘（决策#6） | Codex | READY | 无 |
| 18 | `18-backend-me-scope.md` | 后端当前用户可访问门店 scope 端点 | Codex | READY | 无（解锁 15 的 scoped selector） |

> **brief 15 scoped-selector 依赖已解决**：新增 brief 18 暴露 `GET /api/v1/me/scope`（返回 mode + 可访问门店 id/name），15 改为从该端点取门店选项，不再假设 `/api/v1/me` 提供 memberships。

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

## v4 推进顺序（08–17，依赖驱动）

后端（Codex）四项彼此独立，可任意串行；前端（Gemini）各自等对应后端合并。**16 是前端供应链角色镜像的唯一所有者，必须最先派**——09/13 都依赖它的角色 union，避免各自重做。

**Step G — 角色镜像先行（解锁所有供应链前端）**
1. 16 供应链 6 角色镜像 + 门店/总部门户（Gemini，无后端依赖）

**Step H — 后端缺口（Codex，互相独立，可与上并发）**
2. 08 临时采购/物品登记（复用 workflow 引擎，低风险）
3. 10 AI Text-to-SQL（复用 sqlguard，低风险）
4. 14 多维跨表 BI 聚合（scope-safe，低风险）
5. 17 全量导出/备份到网盘（独立，低风险）
6. 18 当前用户 scope 端点（独立，小，解锁 15）
7. 12 配货/发货状态机（**高回归风险**：改 order_request/store_transfer 的 approved hook + 改两个既有测试；建议放在 08/10/14/17/18 之后单独评审）

**Step I — 前端缺口（Gemini，各等对应后端合并 + 16）**
8. 09 临时采购前端（等 08 + 16）
9. 11 AI 数据问答前端（等 10）
10. 15 多维 BI 看板前端（等 14 + 18）
11. 13 配货/发货前端（等 12 + 01a + 16）

推荐并发：
- Codex：`08 -> 10 -> 14 -> 17 -> 18 -> 12`（12 殿后，独立评审）
- Gemini：`16 -> 09 -> 11 -> 15 -> 13`（13 殿后，等 12 + 01a）

> 高风险项 12：派发前确认其 Open Question（是否保留旧一步式行为）已按「不加 flag、改两个测试」定调；合并时重点 review 那两个被改的测试是否仍校验同样的最终不变量。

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
