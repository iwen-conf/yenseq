## What

- 新增供应商 / 客户导入
- 复用现有 `.csv` / `.xlsx` 主数据导入能力
- 补齐测试和提审材料

## Why

- 让主数据迁移链覆盖商品、供应商、客户三类核心对象

## Testing done

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`
