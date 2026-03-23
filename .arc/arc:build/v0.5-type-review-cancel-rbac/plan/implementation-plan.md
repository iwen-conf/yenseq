# Implementation Plan

- task_name: v0.5-type-review-cancel-rbac
- generated_at: 2026-03-23T17:24:00+08:00

## Goal

- 把审核和作废从通用能力继续细化到六类单据类型级。
- 让控制台矩阵在单据生命周期上做到完整的类型级分离。

## Scope

- 新增六类单据的 review / cancel 权限字段。
- 六类 review / cancel 路由和 service 切到类型级权限。
- 前端控制台矩阵显示对应列。

## Steps

1. 扩展共享权限模型并兼容旧 review/cancel 配置。
2. 切换六类 review / cancel 路由与 service。
3. 同步控制台矩阵列和前端能力判断。
4. 执行局部回归和 `make verify`。

## Risks

- 如果 review/cancel 旧配置没有兼容回填，已有权限表会在升级后收缩。
- 如果前端列和后端常量不同步，控制台会出现配置了但不生效的错觉。

## Rollback

- 代码回滚：对本次提交执行 `git revert`。
- 功能回滚：移除类型级 review/cancel 字段，回到通用 review/cancel。
- 文档回滚：从任务记录和 arc 交付物移除本轮描述。

## Verification Plan

- `cd backend && go test ./internal/usecase/shared ./internal/usecase/... ./internal/interfaces/rest/controllers ./internal/interfaces/rest/router/... ./internal/interfaces/rest/middlewares`
- `cd ui && npm test -- src/workspace/hooks/useAdminConsoleWorkspace.test.tsx src/workspace/pages.test.tsx src/workspace/hooks/useConversationWorkspace.test.tsx`
- `make verify`
