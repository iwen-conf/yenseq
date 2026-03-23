# Implementation Plan

- task_name: v0.5-product-import
- generated_at: 2026-03-23T20:40:00+08:00

## Goal

- 为主数据页新增商品批量导入能力。
- 支持 `.csv` 和 `.xlsx` 两种文件格式。

## Scope

- 新增商品导入端点。
- 商品仓库补 `GetBySKUCode`，导入按 `sku_code` 或 `name` upsert。
- 主数据页新增导入入口。
- 增加控制器测试、Hook 测试、页面测试和浏览器上传回归。

## Steps

1. 扩展商品仓库查询能力。
2. 新增商品导入控制器，支持 `.csv` / `.xlsx`。
3. 主数据页增加导入按钮和上传逻辑。
4. 补齐测试与提审材料。
5. 执行 `make verify`。

## Risks

- 若只按名称匹配，导入会对 SKU 明确的商品产生重复风险。
- 若上传只支持 `.xlsx`，浏览器回归构造样本文件会更麻烦。
- 导入失败若不返回行号，排查成本会很高。

## Rollback

- 代码回滚：对本次提交执行 `git revert`。
- 功能回滚：移除 `products/import` 接口和前端导入按钮。
- 文档回滚：从提审材料中移除商品导入描述。

## Verification Plan

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`
