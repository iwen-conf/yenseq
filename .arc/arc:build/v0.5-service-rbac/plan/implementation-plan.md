# Implementation Plan

- task_name: v0.5-service-rbac
- generated_at: 2026-03-23T15:20:00+08:00

## Goal

- 把动态 RBAC 继续下沉到关键 service / usecase。
- 确保绕过路由直调关键 service 时也会被矩阵拦截。

## Scope

- 抽出共享授权校验函数。
- 成员管理 service 读写全部接动态权限。
- 结算收款 / 付款写入接动态权限。

## Steps

1. 在共享层新增授权校验函数。
2. 成员管理 service 接入 `manage_users` 动态权限。
3. 结算 service 写接口接入 `manage_settlement` 动态权限。
4. 补 usecase 测试和全量验证。

## Risks

- 只在路由层做授权，测试或内部调用路径仍可能绕过控制台矩阵。
- 如果 service 级别权限和路由层权限口径不一致，会出现前后不一致。

## Rollback

- 代码回滚：对本次提交执行 `git revert`。
- 功能回滚：移除 service 级动态校验，恢复到仅路由层授权。
- 文档回滚：从任务记录和 arc 交付物移除本轮描述。

## Verification Plan

- `cd backend && go test ./internal/usecase/useradmin ./internal/usecase/settlement ./internal/interfaces/rest/middlewares ./internal/interfaces/rest/controllers ./internal/interfaces/rest/router/...`
- `make verify`
