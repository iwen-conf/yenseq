# Change Summary

- task_name: v0.5-member-password-reset
- generated_at: 2026-03-23T22:45:00+08:00

## What Changed

- 成员页新增密码重置
- 旧密码会立即失效，新密码可登录
- 重置动作进入审计日志

## Why

- 补齐成员治理中的账号恢复能力

## Validation

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`
