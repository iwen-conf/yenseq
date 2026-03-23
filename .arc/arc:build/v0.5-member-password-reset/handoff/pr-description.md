## What

- 新增成员密码重置接口和页面入口
- 补齐 service 测试和浏览器登录回归
- 重置动作进入审计日志

## Why

- 补齐成员治理的账号恢复能力

## Testing done

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`
