# Execution Log

- task_name: v0.5-party-import
- created_at: 2026-03-23T21:25:00+08:00

## Step 1

- modification:
  - 扩展主数据导入控制器，新增供应商 / 客户导入
  - 复用 `.csv` / `.xlsx` 解析与表头映射
- reason: 避免供应商、客户重复写一套文件解析逻辑。
- risk: 表头兼容性如果不足，导入易失败。
- verification:
  - `cd backend && go test ./...`

## Step 2

- modification:
  - 前端供应商 / 客户页新增导入按钮
  - Hook 补充导入调度
- reason: 让三类主数据导入体验一致。
- risk: 受控 tab 页面测试需要考虑切换状态。
- verification:
  - `cd ui && npm test`
  - `cd ui && npm run build`

## Step 3

- modification:
  - 新增供应商导入浏览器上传回归
  - 提审材料同步更新为“三类主数据均可导入”
- reason: 确保导入能力在浏览器层可用。
- risk: 如果只测商品导入，供应商 / 客户入口容易被遗漏。
- verification:
  - `cd ui && npm run test:e2e`
  - `make verify`
