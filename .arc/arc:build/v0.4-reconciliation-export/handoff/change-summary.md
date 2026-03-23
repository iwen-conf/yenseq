# Change Summary

- task_name: v0.4-reconciliation-export
- generated_at: 2026-03-23T17:55:00+08:00

## What Changed

- 结算摘要补齐应收、应付、净未结等字段
- 新增客户 / 供应商对账单 Excel 导出接口
- 结算页新增两类导出按钮
- 增加控制器测试、前端单测、浏览器下载回归
- 发布说明同步标记导出能力已落地

## Why

- 这是 `roadmap` v0.4 里最直接的财务价值点，能把“能看台账”推进到“能交付报表”

## Validation

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`

## Next Steps

1. 继续补经营报表导出，例如采购汇总、销售汇总和毛利报表。
2. 为单据详情页增加打印模板，完成 `roadmap` 的打印条目。
3. 继续完善成员邀请 / 停用流程。
