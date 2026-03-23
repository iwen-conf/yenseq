## What

- 新增采购、销售、退货、盘点、调整单据的 Excel 明细导出
- 为详情组件接入导出按钮
- 补齐控制器测试和浏览器下载回归

## Why

- 兑现 `roadmap` 的单据导出条目，让详情页具备正式下载交付能力

## Testing done

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`
