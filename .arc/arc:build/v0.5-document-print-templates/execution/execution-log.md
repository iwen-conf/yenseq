# Execution Log

- task_name: v0.5-document-print-templates
- created_at: 2026-03-23T18:55:00+08:00

## Step 1

- modification:
  - 新增 `ui/src/workspace/print.ts`
  - 使用统一 HTML 模板生成打印预览页
- reason: 用一套模板覆盖六类单据，降低维护成本。
- risk: `window.open` 的参数和浏览器行为需要真实回归。
- verification:
  - `cd ui && npm test`

## Step 2

- modification:
  - `DocumentDetail` 新增打印按钮能力
  - 采购、销售、退货、盘点、调整详情页全部接入打印预览
- reason: 兑现 `roadmap` 的打印模板条目。
- risk: 每种单据的汇总文案不同，打印内容需要保持和详情页展示一致。
- verification:
  - `cd ui && npm run build`

## Step 3

- modification:
  - 新增打印预览单测
  - Playwright 新增采购单打印预览弹窗回归
  - 提审材料和任务记录同步更新
- reason: 打印功能必须覆盖到浏览器弹窗这一层，单测不足以证明可用。
- risk: 如果预览页没真正写入 HTML，弹窗会打开但内容为空。
- verification:
  - `cd ui && npm run test:e2e`
  - `make verify`
