# Execution Report

- task_name: v0.5-document-cancel-rbac
- generated_at: 2026-03-23T15:55:00+08:00
- result: pass

## Summary

- CloudPSI 现在支持把“作废”从“审核”权限里独立控制。
- 关闭 admin 的 `cancel_documents` 后，前端不会展示作废按钮，后端取消接口也会返回 403。
- 旧控制台配置会自动补齐新增字段，避免升级后权限漂移。

## Verification

- `cd backend && go test ./internal/usecase/shared ./internal/usecase/purchaseinbound ./internal/interfaces/rest/controllers ./internal/interfaces/rest/router/...`
- `cd ui && npm test -- src/workspace/hooks/useAdminConsoleWorkspace.test.tsx src/workspace/pages.test.tsx`
- `cd ui && npm run test:e2e -- -g "admin console can disable admin document cancellation end to end|admin console can disable auditor report exports end to end"`
- `make verify`
