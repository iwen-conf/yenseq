# Implementation Plan

- task_name: v0.5-type-rbac
- generated_at: 2026-03-23T17:05:00+08:00

## Goal

- 把录单 / 提交从业务域级继续细化到六类单据类型级。
- 让控制台矩阵更接近真正可售卖的企业级权限表。

## Scope

- 新增六类单据的 create / submit 权限字段。
- create / submit 路由和关键 service 改读类型级权限。
- 前端矩阵和聊天提交映射到类型级权限。

## Steps

1. 扩展共享权限模型与兼容回填逻辑。
2. 六类 create / submit 路由和 service 切到类型级权限。
3. 前端矩阵列和页面能力判断改为类型级。
4. 执行局部回归和 `make verify`。

## Risks

- 若没有业务域到类型级的兼容回填，旧配置升级后会丢权限。
- 若聊天提交仍按业务域映射，页面和后端口径会不一致。

## Rollback

- 代码回滚：对本次提交执行 `git revert`。
- 功能回滚：移除类型级字段，回到业务域级 create / submit。
- 文档回滚：从任务记录和 arc 交付物移除本轮描述。

## Verification Plan

- `cd backend && go test ./internal/usecase/shared ./internal/usecase/... ./internal/interfaces/rest/controllers ./internal/interfaces/rest/router/... ./internal/interfaces/rest/middlewares`
- `cd ui && npm test -- src/workspace/hooks/useAdminConsoleWorkspace.test.tsx src/workspace/pages.test.tsx src/workspace/hooks/useConversationWorkspace.test.tsx`
- `cd ui && npm run test:e2e -- -g "admin console can disable warehouse clerk document creation end to end|admin console can disable seller document submit end to end|admin console updates dashboard alert policies"`
- `make verify`
