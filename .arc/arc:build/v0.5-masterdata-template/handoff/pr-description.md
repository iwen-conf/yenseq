## What

- 新增商品、供应商、客户导入模板下载
- 主数据页接入模板下载按钮
- 补齐控制器测试和浏览器下载回归

## Why

- 让主数据迁移链更易落地

## Testing done

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`
