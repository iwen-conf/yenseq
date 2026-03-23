# Implementation Plan

- task_name: v0.5-inventory-export
- generated_at: 2026-03-23T19:25:00+08:00

## Goal

- 为库存页新增库存汇总和库存流水的 Excel 导出。
- 保持库存页面查询口径和导出口径一致。

## Scope

- 新增 `inventory/export` 和 `stock-movements/export` 两个端点。
- 库存页增加两个导出按钮。
- 增加控制器测试、页面单测和浏览器下载回归。

## Steps

1. 新增库存导出控制器和 workbook 生成逻辑。
2. 接入库存页导出按钮。
3. 增加控制器测试和浏览器下载回归。
4. 更新提审材料并执行 `make verify`。

## Risks

- 库存流水下载如果不带商品名，交付价值会明显下降。
- 库存页有两个刷新按钮和两个导出按钮，测试选择器需要精确。
- 导出接口需要和现有库存列表保持同一筛选口径。

## Rollback

- 代码回滚：对本次提交执行 `git revert`。
- 功能回滚：移除库存页导出按钮和后端导出接口。
- 文档回滚：从提审材料中移除库存导出描述。

## Verification Plan

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`
