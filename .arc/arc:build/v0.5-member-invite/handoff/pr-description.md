## What

- 新增成员邀请接口和成员页表单
- 支持创建本地成员账号并设置临时密码
- 补齐 service 测试、页面测试和浏览器登录回归

## Why

- 让管理员可以直接创建成员账号，补齐后台成员治理闭环

## Testing done

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`
