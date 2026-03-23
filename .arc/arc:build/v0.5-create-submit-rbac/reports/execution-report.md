# Execution Report

- task_name: v0.5-create-submit-rbac
- generated_at: 2026-03-23T16:11:00+08:00
- result: pass

## Summary

- CloudPSI 现在已经支持“录单 / 提交 / 审核 / 作废 / 导出”分段权限收敛。
- create / submit 的前后端能力已经与控制台矩阵对齐。
- 聊天提交也通过上下文继承到新权限模型。

## Verification

- `cd backend && go test ./internal/usecase/... ./internal/interfaces/rest/controllers ./internal/interfaces/rest/router/... ./internal/interfaces/rest/middlewares`
- `cd ui && npm test -- src/workspace/pages.test.tsx src/workspace/hooks/useAdminConsoleWorkspace.test.tsx src/workspace/hooks/useConversationWorkspace.test.tsx`
- `make verify`
