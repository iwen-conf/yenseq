# Change Summary

- task_name: v0.5-inventory-export
- generated_at: 2026-03-23T19:35:00+08:00

## What Changed

- 库存页新增库存汇总 Excel 导出
- 库存页新增库存流水 Excel 导出
- 浏览器下载回归和控制器测试已补齐
- 提审材料同步加入库存导出能力

## Why

- 继续兑现 `roadmap` 的“流水导出”条目，让库存模块具备正式下载交付能力

## Validation

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`

## Next Steps

1. 继续补单据明细导出。
2. 继续完善成员邀请 / 停用流程。
3. 若需要更正式格式，可在后续补 PDF 或邮件发送链路。
