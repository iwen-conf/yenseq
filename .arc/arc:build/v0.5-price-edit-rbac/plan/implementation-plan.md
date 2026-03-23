# Implementation Plan

- task_name: v0.5-price-edit-rbac
- generated_at: 2026-03-23T18:25:00+08:00

## Goal

- 为采购入库和销售出库补齐字段级改价权限。
- 让无改价权限的角色仍可按商品默认价录单，同时阻断越权改价。

## Scope

- 扩展后端共享权限模型与兼容回填。
- 在采购 / 销售 `CreateDraft` 中加入默认价兜底和越权校验。
- 同步前端控制台矩阵、录单页单价输入态和提示文案。
- 补齐 service test、页面测试和 Playwright E2E。

## Steps

1. 新增 `edit_purchase_price` 和 `edit_sales_price` 权限字段，并更新默认矩阵与兼容逻辑。
2. 在采购 / 销售建单 service 中按商品默认价解析单价，拒绝无权限的非默认价。
3. 在前端控制台矩阵展示改价列，并在采购 / 销售录单页锁定无权限角色的单价输入。
4. 增加采购 / 销售两条端到端证据，覆盖 UI 锁定、默认价生效和 API 403。
5. 执行局部回归与全量 `make verify`。

## Risks

- 如果默认价兜底逻辑和前端表现不一致，用户会看到锁定输入却无法录单。
- 如果旧权限配置没有正确回填，新字段会在升级后意外收缩。
- 如果 E2E 直接操作现有控制台配置，后续用例可能受共享状态影响。

## Rollback

- 代码回滚：对本次提交执行 `git revert`。
- 功能回滚：移除价格编辑权限字段，恢复采购 / 销售录单自由填写单价。
- 文档回滚：删除本轮 `.arc/arc:build/v0.5-price-edit-rbac/` 交付物并回退 `tasks/todo.md` 记录。

## Verification Plan

- `cd backend && go test ./internal/usecase/purchaseinbound ./internal/usecase/salesoutbound ./internal/usecase/shared`
- `cd ui && npm test -- src/workspace/hooks/useAdminConsoleWorkspace.test.tsx src/workspace/pages.test.tsx`
- `cd ui && npx playwright test e2e/smoke.spec.ts --grep "price"`
- `make verify`
