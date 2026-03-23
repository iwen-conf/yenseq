# Execution Log

- task_name: v0.5-document-detail-export
- created_at: 2026-03-23T20:10:00+08:00

## Step 1

- modification:
  - 新增六类单据导出接口
  - 使用统一 workbook 模板输出“单据概览 + 明细行”
- reason: 统一模板可以覆盖采购、销售、退货、盘点、调整，降低重复代码。
- risk: 不同单据字段差异较大，说明字段需要按类型精确组织。
- verification:
  - `cd backend && go test ./...`

## Step 2

- modification:
  - 详情组件新增导出按钮能力
  - App 层新增统一导出调度
- reason: 保持页面结构不变，只补下载能力。
- risk: 下载按钮增多后，页面测试和 E2E 需要精确选择器。
- verification:
  - `cd ui && npm test`
  - `cd ui && npm run build`

## Step 3

- modification:
  - 新增控制器测试
  - Playwright 新增采购单明细导出下载回归
  - 提审材料与任务记录同步更新
- reason: 单据导出属于交付能力，必须覆盖到浏览器下载落盘层。
- risk: 如果文件名或响应头不稳定，现场提审会直接出问题。
- verification:
  - `cd ui && npm run test:e2e`
  - `make verify`
