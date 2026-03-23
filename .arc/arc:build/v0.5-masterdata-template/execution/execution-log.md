# Execution Log

- task_name: v0.5-masterdata-template
- created_at: 2026-03-23T22:30:00+08:00

## Step 1

- modification:
  - 新增商品、供应商、客户三类导入模板 workbook
  - 模板附带示例行和导入说明
- reason: 让实施侧能直接拿模板回填数据。
- risk: 模板字段若和解析字段不一致，会直接影响导入成功率。
- verification:
  - `cd backend && go test ./...`

## Step 2

- modification:
  - 主数据页新增模板下载按钮
  - 浏览器回归新增商品模板下载落盘
- reason: 让模板下载能力在 UI 层可见、可用、可验证。
- risk: 若没有浏览器下载回归，按钮容易停留在界面层。
- verification:
  - `cd ui && npm test`
  - `cd ui && npm run build`
  - `cd ui && npm run test:e2e`
  - `make verify`
