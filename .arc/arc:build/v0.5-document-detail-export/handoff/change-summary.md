# Change Summary

- task_name: v0.5-document-detail-export
- generated_at: 2026-03-23T20:20:00+08:00

## What Changed

- 六类单据详情页新增 Excel 明细导出
- 导出文件统一包含单据概览和明细行两张结构
- 控制器测试和浏览器下载回归已补齐
- 提审材料同步加入单据导出路径

## Why

- 继续兑现 `roadmap` 的单据导出条目，让单据具备正式下载交付能力

## Validation

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`

## Next Steps

1. 继续补商品导入。
2. 完成成员邀请 / 停用流程。
3. 若需要更正式对外材料，可继续补 PDF 导出。
