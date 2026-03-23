# Implementation Plan

- task_name: v0.5-member-password-reset
- generated_at: 2026-03-23T22:40:00+08:00

## Goal

- 为成员页新增密码重置流程。
- 重置后旧密码立即失效，新密码可登录。

## Scope

- 新增重置密码接口和审计记录。
- 成员页每行新增新密码输入和重置按钮。
- 增加 service 测试、页面测试和浏览器登录回归。

## Steps

1. 后端新增 `ResetUserPassword`。
2. 成员页接入新密码输入和按钮。
3. 增加浏览器回归，覆盖旧密码失效和新密码生效。
4. 更新提审材料并执行 `make verify`。

## Risks

- 若允许 admin 重置 owner 密码，权限风险较高。
- 若没有浏览器回归，重置后登录闭环不完整。

## Rollback

- 代码回滚：对本次提交执行 `git revert`。
- 功能回滚：移除密码重置接口和页面按钮。
- 文档回滚：从提审材料中移除密码重置描述。

## Verification Plan

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`
