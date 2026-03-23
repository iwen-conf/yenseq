# Implementation Plan

- task_name: v0.5-member-invite
- generated_at: 2026-03-23T22:00:00+08:00

## Goal

- 为成员页新增邀请成员表单。
- 支持管理员创建本地成员账号并设置临时密码。

## Scope

- 新增创建成员接口与后端校验。
- 成员页新增邀请表单和创建逻辑。
- 增加 service 测试、页面测试和浏览器邀请回归。
- 更新提审材料并执行 `make verify`。

## Steps

1. 后端新增创建成员接口和校验规则。
2. 成员页新增邀请表单。
3. 补齐测试和浏览器回归。
4. 更新提审材料。
5. 执行 `make verify`。

## Risks

- 若允许普通 admin 创建 owner，权限边界会被拉宽。
- 若临时密码校验不足，安全性会偏弱。
- 若没有浏览器回归，邀请表单可能停留在页面层而无法真实登录。

## Rollback

- 代码回滚：对本次提交执行 `git revert`。
- 功能回滚：移除成员邀请接口和页面表单。
- 文档回滚：从提审材料中移除成员邀请描述。

## Verification Plan

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`
