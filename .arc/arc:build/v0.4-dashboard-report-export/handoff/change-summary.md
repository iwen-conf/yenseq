# Change Summary

- task_name: v0.4-dashboard-report-export
- generated_at: 2026-03-23T18:30:00+08:00

## What Changed

- 总览页新增经营报表 Excel 导出
- dashboard 统计逻辑抽成 helper，接口和导出共享同一口径
- 报表包含概览、趋势、热销、最近单据和预警待办
- 新增控制器测试、页面单测和浏览器下载回归
- 提审材料同步更新

## Why

- 继续兑现 `roadmap` v0.4 的“基础经营报表”条目，让老板视角有实际可下载交付

## Validation

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`

## Next Steps

1. 继续补采购汇总、销售汇总等更细分的经营报表。
2. 落地单据打印模板，继续推进 v0.5。
3. 完成成员邀请 / 停用流程。
