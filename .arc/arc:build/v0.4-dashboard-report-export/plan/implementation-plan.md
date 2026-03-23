# Implementation Plan

- task_name: v0.4-dashboard-report-export
- generated_at: 2026-03-23T18:20:00+08:00

## Goal

- 为总览页新增经营报表 Excel 导出能力。
- 复用现有 dashboard 统计口径，避免维护两套数据逻辑。

## Scope

- 抽离 dashboard 趋势查询 helper，供接口和导出共用。
- 新增经营报表导出端点，生成 `.xlsx` 文件。
- 总览页增加导出按钮，并按角色控制可见性。
- 增加控制器测试、页面单测、浏览器下载回归。

## Steps

1. 抽取 `loadDashboardTrends(days)` helper。
2. 新增 dashboard 报表导出控制器和路由。
3. 前端接入导出 API 和按钮。
4. 补齐测试与发布说明。
5. 执行 `make verify`。

## Risks

- dashboard 现有趋势逻辑若不抽成 helper，接口和导出容易形成两套口径。
- 经营报表属于财务导出能力，角色权限需要和普通总览浏览区分。
- 浏览器下载若只测接口，不测页面按钮，提审时仍可能出问题。

## Rollback

- 代码回滚：对本次提交执行 `git revert`。
- 功能回滚：移除总览页导出按钮和 dashboard 报表导出接口。
- 文档回滚：从提审材料中删除经营报表导出描述。

## Verification Plan

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`
