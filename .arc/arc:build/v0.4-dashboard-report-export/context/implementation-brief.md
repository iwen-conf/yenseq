# Implementation Brief: v0.4-dashboard-report-export

- generated_at: 2026-03-23T18:20:00+08:00
- project_path: /Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi
- input_source: 用户连续要求“继续”，当前阶段继续兑现 `docs/roadmap.md` 里 v0.4 的“基础经营报表（采购/销售汇总）”条目。
- notes:
  - 当前 CloudPSI 已具备总览指标、趋势、热销商品、最近单据和预警待办。
  - 结算对账单 Excel 导出已经落地，导出链路和依赖已验证可用。
  - 这轮目标是把总览页数据收敛成正式经营报表下载能力，面向老板视角。
- scope_hint:
  - 后端：`backend/internal/interfaces/rest/controllers/dashboard*.go`、`backend/internal/interfaces/rest/router/routes/dashboard.go`
  - 前端：`ui/src/api.ts`、`ui/src/App.tsx`、`ui/src/workspace/pages.tsx`
  - 验证：控制器测试、页面单测、Playwright 下载回归
