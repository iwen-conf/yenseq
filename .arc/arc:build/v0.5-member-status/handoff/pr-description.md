## What

- 新增成员账号启用 / 停用
- 登录流程新增停用账号拦截
- 补齐服务测试、页面测试和浏览器停用回归

## Why

- 继续补齐后台成员治理能力，让管理员可以控制账号是否继续使用系统

## Testing done

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`
