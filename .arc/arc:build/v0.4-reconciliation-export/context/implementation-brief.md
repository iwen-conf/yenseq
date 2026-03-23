# Implementation Brief: v0.4-reconciliation-export

- generated_at: 2026-03-23T17:40:00+08:00
- project_path: /Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi
- input_source: 用户连续要求“继续”，当前阶段选中 `docs/roadmap.md` 里的 v0.4 关键条目“客户 / 供应商对账单导出”继续实现。
- notes:
  - 当前结算页已具备应收 / 应付台账、收款 / 付款登记、余额摘要和审计联动。
  - `roadmap` 和发布说明都把对账单导出列为高价值能力，但代码里尚未落地。
  - 这次交付目标是把导出能力做成可下载、可回归、可提审说明的正式能力。
- scope_hint:
  - 后端：`backend/internal/usecase/settlement/*`、`backend/internal/interfaces/rest/controllers/*`、`backend/internal/interfaces/rest/router/routes/settlement.go`
  - 前端：`ui/src/api.ts`、`ui/src/workspace/hooks/useSettlementWorkspace.ts`、`ui/src/workspace/pages.tsx`、`ui/src/workspace/components.tsx`
  - 验证：后端控制器测试、前端单测、Playwright 下载回归
