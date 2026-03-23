# Change Summary

- task_name: v0.5-document-print-templates
- generated_at: 2026-03-23T19:05:00+08:00

## What Changed

- 新增统一打印预览模块
- 六类单据详情页新增打印按钮
- 浏览器会打开打印预览页，并可继续点“打印此单”
- 新增打印单测与弹窗回归
- 提审材料同步加入打印能力说明

## Why

- 继续兑现 `roadmap` v0.5 的打印模板条目，让单据从“能看”推进到“能打印”

## Validation

- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`

## Next Steps

1. 继续补库存流水和单据明细导出。
2. 如果需要更正式的交付形态，可继续扩展 PDF 导出。
3. 完成成员邀请 / 停用流程。
