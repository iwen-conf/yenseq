# Execution Log

- task_name: v0.5-member-invite
- created_at: 2026-03-23T22:00:00+08:00

## Step 1

- modification:
  - `useradmin` 新增创建成员接口
  - owner 才能直接创建 owner，admin 只能创建非 owner
- reason: 邀请能力必须建立在明确的权限边界上。
- risk: 如果角色边界处理不当，会放大成员治理风险。
- verification:
  - `cd backend && go test ./...`

## Step 2

- modification:
  - 成员页新增邀请成员表单
  - 支持邮箱、昵称、临时密码、角色输入
- reason: 让管理员不再依赖手工注册。
- risk: 表单字段如果不完整，邀请成功后的账号不可用。
- verification:
  - `cd ui && npm test`
  - `cd ui && npm run build`

## Step 3

- modification:
  - 新增浏览器回归：邀请成功后新账号可登录
  - 提审材料同步更新
- reason: 邀请能力必须在浏览器层验证真实登录闭环。
- risk: 如果只创建账号不验证登录，闭环仍然不完整。
- verification:
  - `cd ui && npm run test:e2e`
  - `make verify`
