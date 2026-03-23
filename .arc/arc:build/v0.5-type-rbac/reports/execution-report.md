# Execution Report

- task_name: v0.5-type-rbac
- generated_at: 2026-03-23T17:06:00+08:00
- result: pass

## Summary

- CloudPSI 的动态 RBAC 现在已经细化到六类单据类型级。
- 采购入库、采购退货、销售出库、销售退货、盘点、调整都可分别控制录单和提交。
- 旧的业务域级配置会自动映射到新字段，升级过程平滑。

## Verification

- `cd backend && go test ./internal/usecase/shared ./internal/usecase/... ./internal/interfaces/rest/controllers ./internal/interfaces/rest/router/... ./internal/interfaces/rest/middlewares`
- `cd ui && npm test -- src/workspace/hooks/useAdminConsoleWorkspace.test.tsx src/workspace/pages.test.tsx src/workspace/hooks/useConversationWorkspace.test.tsx`
- `cd ui && npm run test:e2e -- -g "admin console can disable warehouse clerk document creation end to end|admin console can disable seller document submit end to end|admin console updates dashboard alert policies"`
- `make verify`
