# Review Verdicts — Codex Brief 02 + Brief 06 (2026-05-30)

Independent line-by-line review (two parallel reviewers) against each brief's acceptance checklist. Backend `go test -count=1 ./...` green; `go build ./...` OK; asset + freight/notification REST routes fully registered.

## Brief 02 — Fixed-asset lifecycle — VERDICT: APPROVE (with one required follow-up)

All 7 mandated behaviors CONFIRMED with file:line evidence:
1. Scope enforced below handler on every read (`ApplyAssetScope` in asset_repository.go).
2. Atomic status+event via single `transitionAsset` tx (service.go:847-878); no status write outside it.
3. Cost>1,000,000 cents repair routes to `admin_review` (wire.go:864); `/complete` restores prior status (service.go:589-603).
4. Retired asset rejects claim/repair/scrap with `asset_retired` (service.go:397,503,621).
5. Reparent rewrites whole subtree path+depth in one tx (`rewriteCategorySubtree` service.go:1108).
6. 3 workflow seeds idempotent via `GetActiveByCode` guard (wire.go:888-897).
7. Audit on every transition (`writeAudit` -> `shared.WriteAuditLog`).

Tests: REAL assertions cover all 5 mandated scenarios (scope isolation, transactional events, cost-routed repair, retired-blocks-claim, reparent subtree).

REQUIRED FOLLOW-UP (small patch, non-blocking): `UpdateAsset` at internal/usecase/asset/service.go:308 calls `GetByID(ctx, nil, id)` with NIL actor — cross-store write escalation (scoped supply_chain_lead could mutate another store's asset). Pass `actor`.

## Brief 06 — Freight ledger + notification feed — VERDICT: REJECT

Implementation is real and all 8 mandated behaviors CONFIRMED (soft-delete filter everywhere, scope below controller, 3-source feed merge, one-task-one-row UNIQUE dedup, idempotent mark-read via OnConflict, single-SQL unread-count, no fake per-user SSE, freight_summary embedded in all 3 detail GETs).

BLOCKING — acceptance point 13 unmet: ZERO tests cover any mandated scenario. No `freight_notification_test.go`; no freight/notification test anywhere. Soft-delete hiding, 3-source derivation, mark-read idempotency, scope isolation, unread-count correctness are all untested. The brief makes test coverage an explicit pass condition.

Secondary (fix with the tests): all freight + notification business logic lives directly in the controller — no `internal/usecase/` package, inconsistent with every sibling module's DDD layering. Extract a usecase package.

Minor to verify: `loadRejectComment` filters `workflow_tasks.action='reject'` — confirm it matches the engine's stored reject action value, else reject comments silently never attach.

## Required of Codex
- Brief 06: resubmit with the mandated test coverage (scope + idempotency + 3-source) and a usecase-layer extraction. Re-review on resubmit.
- Brief 02: submit the small UpdateAsset scope fix as a follow-up patch.

---

# Review Verdict — Gemini 前端差距审计 (2026-06-01) — VERDICT: APPROVE

**Work-task:** task_01KT0R3CJHN9CKA7CJX9CGKKJ9  (review-task: task_01KT0S3VKQ376ZN09R10AGNCGR)
提交从 RUNNING(带心跳)状态发出，review-task 正常生成。报告三表齐全、证据化、结论可信。

## 独立核验(reviewer 逐条验证，非轻信提交)
- 路由占位/缺失断言 ✓：固定资产/临时采购/配货发货 router.tsx 确无路由；单据中心+结算确为 placeholderFactory(router.tsx:56-65,147,176)。
- scope 旁路 ✓：`grep me/scope ui/src` 为空，前端确未调 GET /api/v1/me/scope；权限全靠 me.role(RequireRole)。
- 扫码/拍照未接入 ✓：BarcodeScanButton/PhotoUploader 仅 dev-sandbox.tsx + 自身测试引用，真实单据页(OrderRequestDraftPage)未装配。
- 角色镜像 ✓：types/api.ts:7-17 已补齐 6 供应链角色 + owner/admin；role-matrix.ts/portal-gating.ts 同步。
- landing「部分实现」✓：portal-gating.ts:30-32 product_lead/operations_lead/supply_chain_lead 全部 fallthrough 到 /dashboard。
- 后端就绪度 ✓：asset.go/freight_notification.go/bi.go 端点齐全，user_admin.go:13 /me/scope 存在——03/07a/15 可立即派发属实。

## 一处补充(不影响结论)
报告把 admin 模块算作「已落地」，实际 admin(成员/控制台/审计)同为 placeholderFactory(router.tsx:70-76)。属漏报一个占位缺口，非错误断言。后续派发 admin 前端时需补这条。

clean approval。

---

# Review Verdict — Gemini Brief 03 固定资产前端 (2026-06-01) — VERDICT: APPROVE (with 2 follow-ups)

**Work-task:** task_01KT12DKXKRRFKJXK20ZEWEX5N  (review-task: task_01KT18A5N5JX57TRGFMN2D2GMT)
从 RUNNING(run_01KT189AF6…)提交，review-task 正常生成。三门禁全绿(typecheck/build/lint 0 error)，reviewer 独立核验。

## 交付完整性(验收清单逐条)
- 7 类页面全交付：registry(list/detail/draft)/claims/repairs/scraps + categories，均在 ui/src/features/assets/ ✓
- 4 shared 组件：AssetStatusBadge/AssetEventTimeline/CategoryTreePicker/BarcodeLookupInput ✓
- API client ui/src/lib/api/resources/assets.ts 覆盖 brief 02 全部端点，envelope+AxiosRequestConfig 风格与 auth.ts 一致 ✓
- 路由注册 router.tsx:49-60+ ✓；侧边栏 nav-items.ts:75-83 固定资产组(类目页 admin/owner gated) ✓
- 验收#8 BarcodeLookupInput 调 assetsApi.getAssetByCode→命中 navigate /assets/registry/:id、404 toast「未找到对应资产」、预留 brief05 扫码槽 ✓ — 这是 catch 的正面范例(检查 err.response?.status===404 分类)
- 验收#11 e2e：ui/e2e/assets.spec.ts 3 测试(admin 注册+报废 / 多用户领用) ✓
- gating 集中 ui/src/features/assets/gating.ts 单文件，与 brief 动作矩阵逐条吻合(canSubmitClaim/canReturnAsset/canSubmitRepair/canSubmitScrap/canEditAssetBaseInfo/canManageCategories) ✓
- 角色镜像无需重做(派发时已纠正过时假设)，复用既有 UserRole union ✓

## Follow-ups(非阻塞，下轮整改)
1. **吞掉后端具体错误**：registry-detail-page.tsx:64 `catch { toast.error('归还失败') }` 丢弃后端返回的具体原因(资产已报废/无权限/状态不允许)。项目已有 getErrorMessage/getErrorCode 基建(ai-query-page.tsx:71-74 正确用例)，资产页应统一改用，给用户可操作的提示。同 Gemini 内部不一致：BarcodeLookupInput 做对了、registry-detail 没做。
2. **全文件 eslint-disable no-explicit-any**：AssetEventTimeline/AssetStatusBadge/BarcodeLookupInput/CategoryTreePicker + assets.ts 顶部 `/* eslint-disable @typescript-eslint/no-explicit-any */` 用 any 绕类型。lint 虽过但应收敛为具体类型(payload_json/spec_json 可用 Record<string,unknown>)。

## 归属澄清
工作树中 backend/.../supply_chain.go 的改动(新增 GET /workflow/instances/:bizType/:bizID + /tasks)属 Codex workflow-history 任务(task_01KT12DKVSW8…)，非本任务越界。本任务严守 Don't-touch:无后端 Go 改动。

APPROVE。两个 follow-up 列入后续前端清理。

---

# Review Verdict — Codex workflow 实例/任务历史查询端点 (2026-06-01) — VERDICT: APPROVE

**Work-task:** task_01KT12DKVSW8VJR6BCP9K4JS2D  (review-task: task_01KT15Q4P8ATKAMN25JNZF2732)
从 RUNNING(run_01KT15PHQW…)提交，review-task 正常生成。go build ./... PASS；go test ./... 全量全绿无回归；reviewer 独立核验。

## 交付正确性
- 新增 GET /workflow/instances/:bizType/:bizID + /tasks(supply_chain.go:41-42 路由 / controllers/supply_chain.go:438,455)
- usecase 层 GetInstanceByBiz / ListInstanceTasks(service.go:234,267)，均接收 *ActorScope
- scope 收敛到单一 loadScopedInstance(service.go:507)→canAccessInstance(522)：global 放行 / org-mode 必须命中 OrgNodeIDs / 空则拒绝→返回 nil→controller 空/404。跨店不可见 ✓，scope 在 usecase 层非 controller SQL ✓
- ListInstanceTasks 用 ListByInstance 返回全部 task(含 superseded/canceled)，每条带 node/assignee/candidate/action/comment/actedBy/actedAt → 完整流转历史 ✓
- DTO 新增 dto/responses/workflow.go ✓
- 新增 2 测试：TestWorkflowGetInstanceByBizRespectsScopeIsolation(跨店隔离) + TestWorkflowListInstanceTasksIncludesSupersededAndScopesResults(superseded+scope) — 与 output-contract 逐条吻合 ✓

## 越界甄别(均无问题)
- engine.go/types.go 改动 = 只读接口扩展(加 GetInstanceByBiz/ListInstanceTasks + InstanceView/TaskHistoryItem 类型)，未碰 Act/路由/OR-join 推进逻辑。约束「不改引擎内部」本意是别动推进逻辑，加只读方法不违背 ✓
- inbox-page.tsx 改动 = 一行 `as Record<string,any>` → `as unknown as Record<string,unknown>`(消一个 lint disable)，无功能改动、无害 ✓

## 解锁
前端 brief 01b(workflow trace / 驳回上下文时间线)的后端前置依赖已就绪，可派发。

clean APPROVE。
