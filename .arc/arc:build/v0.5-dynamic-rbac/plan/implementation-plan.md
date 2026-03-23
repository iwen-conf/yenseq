# Implementation Plan

- task_name: v0.5-dynamic-rbac
- generated_at: 2026-03-23T15:03:00+08:00

## Goal

- 把控制台权限矩阵继续下沉到后端授权层。
- 让高价值接口在后端也按矩阵拒绝未授权角色。

## Scope

- 抽出控制台共享配置与权限判断逻辑。
- 新增动态权限中间件。
- 把高价值路由改成“静态最小 guardrail + 控制台矩阵”。

## Steps

1. 抽出共享控制台配置与权限判断逻辑。
2. 新增 `RequireConsolePermission` 中间件。
3. 将导出、审计、结算、成员管理、主数据写入和审核动作接到动态授权。
4. 增加中间件测试和端到端 403 证据，再执行 `make verify`。

## Risks

- 如果直接替换掉静态 guardrail，可能把 owner / admin 的最后控制能力也交给矩阵，风险过高。
- 如果只改前端不改后端，用户仍可直接调用接口绕过矩阵。

## Rollback

- 代码回滚：对本次提交执行 `git revert`。
- 功能回滚：移除动态权限中间件和路由接线，恢复到静态角色判断。
- 文档回滚：从任务记录和 arc 交付物移除本轮描述。

## Verification Plan

- `cd backend && go test ./internal/interfaces/rest/middlewares ./internal/interfaces/rest/controllers ./internal/interfaces/rest/router/...`
- `cd ui && npm run test:e2e -- -g "admin console can disable auditor report exports end to end"`
- `make verify`
