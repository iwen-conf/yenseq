# Change Summary

- task_name: v0.5-product-import
- generated_at: 2026-03-23T20:50:00+08:00

## What Changed

- 主数据页新增 `.csv` / `.xlsx` 商品导入
- 导入按 `sku_code` 或 `name` 做 upsert
- 导入结果返回新增、更新、跳过统计
- 控制器测试、Hook 测试、页面测试和浏览器上传回归已补齐
- 提审材料同步加入商品导入能力

## Why

- 继续兑现 `roadmap` 的“商品导入”条目，让主数据从纯手工维护升级到可批量接管 Excel

## Validation

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`

## Next Steps

1. 继续补供应商 / 客户批量导入。
2. 完成成员邀请 / 停用流程。
3. 若需要更稳的实施链路，可补商品导入模板下载。
