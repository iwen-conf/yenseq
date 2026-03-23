# Implementation Plan

- task_name: v0.5-create-submit-rbac
- generated_at: 2026-03-23T16:10:00+08:00

## Goal

- 把录单和提交从审核 / 作废中继续拆分成独立矩阵能力。
- 让前端按钮、后端路由和关键 service 同时按新能力生效。

## Scope

- 权限矩阵新增 `create_documents / submit_documents`。
- create / submit 路由切换到动态授权。
- 文档页面和聊天提交按钮按新权限收敛。

## Steps

1. 扩展共享权限模型和默认配置。
2. create / submit 路由与关键 service 接入动态权限。
3. 控制器通过 context 透传 `user_role` 到 service。
4. 前端按钮和聊天提交按权限收敛。
5. 补验证并执行 `make verify`。

## Risks

- 如果只改路由不改 service，聊天或内部调用仍可能绕过。
- 如果只改后端不改按钮，用户会看到可点但最终 403 的差体验。

## Rollback

- 代码回滚：对本次提交执行 `git revert`。
- 功能回滚：移除 `create_documents / submit_documents`，恢复到静态角色判断。
- 文档回滚：从任务记录和 arc 交付物移除本轮描述。

## Verification Plan

- `cd backend && go test ./internal/usecase/... ./internal/interfaces/rest/controllers ./internal/interfaces/rest/router/... ./internal/interfaces/rest/middlewares`
- `cd ui && npm test -- src/workspace/pages.test.tsx src/workspace/hooks/useAdminConsoleWorkspace.test.tsx src/workspace/hooks/useConversationWorkspace.test.tsx`
- `make verify`
