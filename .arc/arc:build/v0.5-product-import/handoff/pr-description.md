## What

- 新增 `.csv` / `.xlsx` 商品导入
- 商品仓库补充 `sku_code` 查询并支持 upsert
- 主数据页接入导入按钮
- 补齐控制器测试、Hook 测试、页面测试和浏览器上传回归

## Why

- 兑现 `roadmap` 的商品导入条目，让主数据可以批量接管存量 Excel

## Testing done

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`
