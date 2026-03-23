# Implementation Plan

- task_name: v0.5-member-status
- generated_at: 2026-03-23T21:05:00+08:00

## Goal

- 为成员页新增账号启用 / 停用流程。
- 停用账号后阻止继续登录。

## Scope

- 用户仓库新增状态更新方法。
- `useradmin` 服务新增状态切换规则。
- 登录流程增加停用账号拦截。
- 成员页增加状态徽标和停用 / 启用按钮。
- 增加服务测试、auth 测试、页面测试和浏览器停用回归。

## Steps

1. 扩展用户仓库和 `useradmin` 服务。
2. 新增状态控制接口并接入登录拦截。
3. 前端成员页增加状态按钮和徽标。
4. 增加测试与提审材料。
5. 执行 `make verify`。

## Risks

- 停用流程如果允许自我停用，会直接制造锁死账号的场景。
- 如果允许 admin 停用 owner，风险过高。
- 如果不在登录入口校验，停用只会影响已登录请求，闭环不完整。

## Rollback

- 代码回滚：对本次提交执行 `git revert`。
- 功能回滚：移除成员页停用按钮和状态更新接口。
- 文档回滚：从提审材料中移除成员停用描述。

## Verification Plan

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`
