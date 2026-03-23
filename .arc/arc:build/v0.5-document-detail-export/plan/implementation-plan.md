# Implementation Plan

- task_name: v0.5-document-detail-export
- generated_at: 2026-03-23T20:10:00+08:00

## Goal

- 为采购、销售、退货、盘点、调整详情页新增 Excel 明细导出。
- 保持导出口径和当前详情页展示一致。

## Scope

- 新增六类单据导出接口。
- 详情组件补导出按钮。
- App 层增加统一下载调度。
- 增加控制器测试和浏览器下载回归。

## Steps

1. 新增通用单据 workbook 生成器和六类导出接口。
2. 接入路由。
3. 前端详情页新增导出按钮。
4. 增加控制器测试和 Playwright 下载回归。
5. 更新提审材料并执行 `make verify`。

## Risks

- 六类单据字段差异较大，若不做统一模板，代码会快速重复。
- 导出文件名需要包含单据号，便于线下流转。
- 若导出口径和详情页展示不一致，业务方会直接怀疑数据可信度。

## Rollback

- 代码回滚：对本次提交执行 `git revert`。
- 功能回滚：移除详情页导出按钮和后端导出接口。
- 文档回滚：从提审材料中移除单据明细导出描述。

## Verification Plan

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`
