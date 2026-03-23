# Change Summary

- task_name: v0.5-member-invite
- generated_at: 2026-03-23T22:10:00+08:00

## What Changed

- 成员页新增邀请成员表单
- owner / admin 可创建本地成员账号并设置临时密码
- 新账号登录闭环已覆盖到浏览器回归
- 提审材料同步加入成员邀请路径

## Why

- 继续补齐后台成员治理能力，让管理员可以直接创建成员账号

## Validation

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`

## Next Steps

1. 继续补成员状态变更审计日志。
2. 如果需要更完整交付，可补密码重置流程。
