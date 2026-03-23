# Implementation Brief: v0.5-inventory-export

- generated_at: 2026-03-23T19:25:00+08:00
- project_path: /Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi
- input_source: 用户连续要求“继续”，当前阶段继续兑现 `docs/roadmap.md` 里的“流水导出”条目。
- notes:
  - CloudPSI 已具备库存汇总和库存流水页面。
  - 结算、总览报表和打印预览已经落地，Excel 和浏览器回归链路已验证可用。
  - 这轮目标是让库存页也具备正式下载能力。
- scope_hint:
  - 后端：`backend/internal/interfaces/rest/controllers/inventory*.go`、`backend/internal/interfaces/rest/router/routes/inventory.go`
  - 前端：`ui/src/api.ts`、`ui/src/App.tsx`、`ui/src/workspace/pages.tsx`
  - 验证：控制器测试、页面单测、Playwright 下载回归
