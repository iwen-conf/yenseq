# Implementation Brief: v0.5-document-print-templates

- generated_at: 2026-03-23T18:55:00+08:00
- project_path: /Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi
- input_source: 用户连续要求“继续”，当前阶段继续兑现 `docs/roadmap.md` 里的“打印模板”条目。
- notes:
  - 当前 CloudPSI 已具备采购、销售、退货、盘点、调整六类单据详情页。
  - 对账单和经营报表 Excel 导出已经落地，浏览器下载链路可复用。
  - 这轮目标是补齐基础浏览器打印预览模板，让单据交付形态更完整。
- scope_hint:
  - 前端：`ui/src/workspace/components.tsx`、`ui/src/workspace/pages.tsx`、`ui/src/workspace/print.ts`
  - 验证：Vitest 单测、Playwright 打印预览弹窗回归
  - 文档：`docs/release-prep/*`、`tasks/todo.md`
