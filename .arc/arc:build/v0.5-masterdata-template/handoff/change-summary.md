# Change Summary

- task_name: v0.5-masterdata-template
- generated_at: 2026-03-23T22:35:00+08:00

## What Changed

- 新增商品、供应商、客户导入模板下载
- 模板包含表头、示例行和导入说明
- 主数据页新增模板下载按钮

## Why

- 继续补齐主数据迁移链，降低业务侧落地门槛

## Validation

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`
