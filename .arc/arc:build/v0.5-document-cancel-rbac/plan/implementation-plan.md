# Implementation Plan

- task_name: v0.5-document-cancel-rbac
- generated_at: 2026-03-23T15:54:00+08:00

## Goal

- 把单据作废权限从审核权限中独立出来。
- 让控制台矩阵能单独关闭 admin 的作废能力而不影响审核。

## Scope

- 权限矩阵新增 `cancel_documents`。
- 文档 cancel 路由和 service 改读 `cancel_documents`。
- 单据详情页按权限隐藏作废按钮。

## Steps

1. 扩展共享权限模型和默认配置。
2. 文档 cancel 路由和 service 改为读取 `cancel_documents`。
3. 前端控制台增加“作废”列，单据详情按权限隐藏按钮。
4. 增加 admin 作废权限关闭后的 E2E 证据并执行 `make verify`。

## Risks

- 如果不处理旧配置兼容，已有控制台设置会因为新增布尔字段而默认失效。
- 如果只改前端按钮不改后端 cancel 接口，仍能通过 API 绕过。

## Rollback

- 代码回滚：对本次提交执行 `git revert`。
- 功能回滚：移除 `cancel_documents`，恢复由 `review_documents` 控制作废。
- 文档回滚：从任务记录和 arc 交付物移除本轮描述。

## Verification Plan

- `cd backend && go test ./internal/usecase/shared ./internal/usecase/purchaseinbound ./internal/interfaces/rest/controllers ./internal/interfaces/rest/router/...`
- `cd ui && npm test -- src/workspace/hooks/useAdminConsoleWorkspace.test.tsx src/workspace/pages.test.tsx`
- `cd ui && npm run test:e2e -- -g "admin console can disable admin document cancellation end to end|admin console can disable auditor report exports end to end"`
- `make verify`
