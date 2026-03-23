# Execution Report

- task_name: v0.5-domain-rbac
- generated_at: 2026-03-23T16:50:00+08:00
- result: pass

## Summary

- CloudPSI 的权限矩阵已从通用录单 / 提交能力细化到采购、销售、库存三组。
- 前端按钮、聊天提交、后端路由和关键 service 已统一读取这组三分权限。
- 控制台配置的业务域粒度明显提升。

## Verification

- `cd backend && go test ./internal/usecase/shared ./internal/usecase/... ./internal/interfaces/rest/controllers ./internal/interfaces/rest/router/... ./internal/interfaces/rest/middlewares`
- `cd ui && npm test -- src/workspace/pages.test.tsx src/workspace/hooks/useAdminConsoleWorkspace.test.tsx src/workspace/hooks/useConversationWorkspace.test.tsx`
- `cd ui && npm run test:e2e -- -g "admin console can disable warehouse clerk document creation end to end|admin console can disable seller document submit end to end|admin console updates dashboard alert policies"`
- `make verify`
