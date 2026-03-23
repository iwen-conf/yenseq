# Execution Log

- task_name: v0.5-product-import
- created_at: 2026-03-23T20:40:00+08:00

## Step 1

- modification:
  - 商品仓库接口新增 `GetBySKUCode`
  - 导入逻辑按 `sku_code` 优先、`name` 次级匹配
- reason: 商品导入必须先解决“已有商品怎么更新”的问题。
- risk: 若匹配口径不稳定，导入会产生重复商品或误更新。
- verification:
  - `cd backend && go test ./...`

## Step 2

- modification:
  - 新增商品导入接口，支持 `.csv` / `.xlsx`
  - 返回 created / updated / skipped / total 统计
- reason: 既满足真实批量导入，也方便回归验证。
- risk: 导入文件格式和表头容错需要兼顾，否则现场使用门槛过高。
- verification:
  - `cd backend && go test ./...`

## Step 3

- modification:
  - 主数据页新增导入按钮和文件上传入口
  - 增加 Hook 测试、页面测试和浏览器上传回归
  - 提审材料同步更新
- reason: 导入能力必须覆盖到浏览器上传这一层。
- risk: 隐藏文件输入和浏览器回归很容易因为选择器或事件处理出问题。
- verification:
  - `cd ui && npm test`
  - `cd ui && npm run build`
  - `cd ui && npm run test:e2e`
  - `make verify`
