# Change Summary

- task_name: v0.5-party-import
- generated_at: 2026-03-23T21:35:00+08:00

## What Changed

- 主数据页新增供应商 / 客户导入
- 供应商、客户、商品三类导入口径统一
- 浏览器上传回归已覆盖供应商导入路径
- 提审材料同步更新

## Why

- 继续兑现主数据迁移链，让导入能力覆盖三类核心对象

## Validation

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`

## Next Steps

1. 继续补主数据导入模板下载。
2. 若需要更稳交付，可补导入结果明细报告。
