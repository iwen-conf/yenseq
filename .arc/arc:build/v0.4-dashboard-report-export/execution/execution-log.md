# Execution Log

- task_name: v0.4-dashboard-report-export
- created_at: 2026-03-23T18:20:00+08:00

## Step 1

- modification:
  - 抽取 `loadDashboardTrends(days)` helper
  - `GetDashboardTrends` 改为复用 helper
- reason: 让 dashboard API 和经营报表导出复用同一套趋势口径。
- risk: 趋势 helper 改动会同时影响总览页接口和导出内容，需要测试覆盖。
- verification:
  - `cd backend && go test ./...`

## Step 2

- modification:
  - 新增经营报表导出接口，生成“经营概览 / 趋势明细 / 热销商品 / 最近单据 / 预警待办”五张工作表
  - 路由限制为 `owner/admin/auditor`
- reason: 经营报表属于老板和审计视角的高价值导出能力。
- risk: 角色控制如果放在前端不放在后端，会留下绕过空间。
- verification:
  - `cd backend && go test ./...`

## Step 3

- modification:
  - 总览页新增“导出经营报表”按钮
  - 前端增加报表下载 API
  - Playwright 新增 dashboard 报表下载回归
  - 发布说明与演示脚本同步更新
- reason: 让能力可见、可用、可验证、可讲给 reviewer。
- risk: 浏览器下载链路需要实际落盘验证，单测不足以兜底。
- verification:
  - `cd ui && npm test`
  - `cd ui && npm run build`
  - `cd ui && npm run test:e2e`
  - `make verify`
